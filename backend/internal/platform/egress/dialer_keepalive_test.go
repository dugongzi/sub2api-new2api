package egress

import (
	"errors"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestNewBaseDialerPrefersKeepAliveConfig(t *testing.T) {
	config := net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}
	dialer := newBaseDialer(DialerOptions{Timeout: 10 * time.Second, KeepAliveConfig: &config})
	if dialer.KeepAliveConfig != config {
		t.Fatalf("KeepAliveConfig = %+v, want %+v", dialer.KeepAliveConfig, config)
	}
	if dialer.KeepAlive != 0 {
		t.Fatalf("KeepAlive = %v, want 0 so KeepAliveConfig is authoritative", dialer.KeepAlive)
	}
}

func TestNewBaseDialerFallsBackToLegacyKeepAlive(t *testing.T) {
	dialer := newBaseDialer(DialerOptions{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second})
	if dialer.KeepAlive != 30*time.Second {
		t.Fatalf("KeepAlive = %v, want 30s", dialer.KeepAlive)
	}
	if dialer.KeepAliveConfig != (net.KeepAliveConfig{}) {
		t.Fatalf("KeepAliveConfig = %+v, want zero", dialer.KeepAliveConfig)
	}
}

func TestApplyDialControlsChainsInOrderAndPropagatesError(t *testing.T) {
	var order []string
	first := func(_, _ string, _ syscall.RawConn) error {
		order = append(order, "first")
		return nil
	}
	failing := func(_, _ string, _ syscall.RawConn) error {
		order = append(order, "second")
		return errors.New("boom")
	}
	never := func(_, _ string, _ syscall.RawConn) error {
		order = append(order, "third")
		return nil
	}

	dialer := &net.Dialer{}
	applyDialControls(dialer, []func(string, string, syscall.RawConn) error{first, failing, never})
	err := dialer.Control("tcp", "example.test:443", nil)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("Control() error = %v, want boom", err)
	}
	if got := strings.Join(order, ","); got != "first,second" {
		t.Fatalf("control order = %q, want first,second", got)
	}
}

func TestApplyDialControlsSingleAndEmpty(t *testing.T) {
	called := false
	control := func(_, _ string, _ syscall.RawConn) error {
		called = true
		return nil
	}

	single := &net.Dialer{}
	applyDialControls(single, []func(string, string, syscall.RawConn) error{control})
	if err := single.Control("tcp", "example.test:443", nil); err != nil {
		t.Fatalf("Control() error = %v", err)
	}
	if !called {
		t.Fatal("single control was not installed")
	}

	empty := &net.Dialer{}
	applyDialControls(empty, nil)
	if empty.Control != nil {
		t.Fatal("Control must stay nil without controls")
	}
}
