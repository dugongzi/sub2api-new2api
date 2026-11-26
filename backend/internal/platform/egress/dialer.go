package egress

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	DefaultDialTimeout   = 10 * time.Second
	DefaultDialKeepAlive = 30 * time.Second
)

type IPResolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

type DialerOptions struct {
	Timeout   time.Duration
	KeepAlive time.Duration
	// KeepAliveConfig, when set, replaces KeepAlive with an explicit idle
	// timeout, probe interval and probe count so a silent peer is detected in
	// bounded time instead of the kernel defaults.
	KeepAliveConfig *net.KeepAliveConfig
	// Control, when set, runs on each socket before connect in addition to the
	// free-bind control applied for non-direct routes (e.g. TCP_USER_TIMEOUT).
	Control  func(network, address string, c syscall.RawConn) error
	Resolver IPResolver
}

func NewDialContext(route Route, policy Policy, opts DialerOptions) (func(context.Context, string, string) (net.Conn, error), error) {
	effective, err := ApplyPolicy(route, policy)
	if err != nil {
		return nil, err
	}
	if effective.Mode == ModeExternalProxy {
		return nil, fmt.Errorf("%w: proxy routes must be configured by the proxy transport", ErrInvalidRoute)
	}

	base := newBaseDialer(opts)
	controls := make([]func(network, address string, c syscall.RawConn) error, 0, 2)
	if opts.Control != nil {
		controls = append(controls, opts.Control)
	}
	if effective.Mode == ModeDirect {
		applyDialControls(base, controls)
		return base.DialContext, nil
	}
	if runtime.GOOS != "linux" {
		return nil, ErrIPv6Unsupported
	}

	source, err := netip.ParseAddr(effective.SourceIPv6)
	if err != nil || !source.Is6() || source.Is4In6() {
		return nil, fmt.Errorf("%w: %q", ErrIPv6SourceRequired, effective.SourceIPv6)
	}
	base.LocalAddr = &net.TCPAddr{IP: net.IP(source.AsSlice())}
	if policy.FreeBind {
		controls = append(controls, func(_, _ string, raw syscall.RawConn) error {
			return enableIPv6FreeBind(raw)
		})
	}
	applyDialControls(base, controls)
	resolver := opts.Resolver
	if resolver == nil {
		resolver = net.DefaultResolver
	}

	return func(ctx context.Context, _ string, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("split upstream address: %w", err)
		}
		addresses, err := resolveIPv6(ctx, resolver, host)
		if err != nil {
			return nil, err
		}
		var dialErrors []error
		for _, addr := range addresses {
			conn, dialErr := base.DialContext(ctx, "tcp6", net.JoinHostPort(addr.String(), port))
			if dialErr == nil {
				return conn, nil
			}
			dialErrors = append(dialErrors, dialErr)
		}
		return nil, fmt.Errorf("%w for %s: %v", ErrIPv6Destination, host, errors.Join(dialErrors...))
	}, nil
}

// newBaseDialer builds the TCP dialer. KeepAliveConfig, when given, wins over
// KeepAlive so callers can bound the idle probe window instead of relying on
// the kernel/libc defaults.
func newBaseDialer(opts DialerOptions) *net.Dialer {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultDialTimeout
	}
	keepAlive := opts.KeepAlive
	if keepAlive <= 0 {
		keepAlive = DefaultDialKeepAlive
	}
	base := &net.Dialer{Timeout: timeout}
	if opts.KeepAliveConfig != nil {
		base.KeepAliveConfig = *opts.KeepAliveConfig
	} else {
		base.KeepAlive = keepAlive
	}
	return base
}

// applyDialControls installs the socket controls on the dialer. Multiple
// controls are chained so the free-bind option and extra options such as
// TCP_USER_TIMEOUT can coexist on the same socket.
func applyDialControls(dialer *net.Dialer, controls []func(network, address string, c syscall.RawConn) error) {
	switch len(controls) {
	case 0:
	case 1:
		dialer.Control = controls[0]
	default:
		dialer.Control = func(network, address string, raw syscall.RawConn) error {
			for _, control := range controls {
				if err := control(network, address, raw); err != nil {
					return err
				}
			}
			return nil
		}
	}
}

func resolveIPv6(ctx context.Context, resolver IPResolver, host string) ([]netip.Addr, error) {
	host = strings.TrimSpace(strings.Trim(host, "[]"))
	if host == "" {
		return nil, fmt.Errorf("%w: empty host", ErrIPv6Destination)
	}
	if literal, err := netip.ParseAddr(host); err == nil {
		if literal.Is6() && !literal.Is4In6() {
			return []netip.Addr{literal}, nil
		}
		return nil, fmt.Errorf("%w: %s is not IPv6", ErrIPv6Destination, host)
	}
	addresses, err := resolver.LookupNetIP(ctx, "ip6", host)
	if err != nil {
		return nil, fmt.Errorf("%w for %s: %v", ErrIPv6Destination, host, err)
	}
	out := make([]netip.Addr, 0, len(addresses))
	for _, addr := range addresses {
		if addr.Is6() && !addr.Is4In6() {
			out = append(out, addr.Unmap())
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w for %s", ErrIPv6Destination, host)
	}
	return out, nil
}
