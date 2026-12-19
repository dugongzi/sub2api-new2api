package repository

import (
	"net"
	"time"

	platformegress "github.com/DR-lin-eng/sub2api-no2api/internal/platform/egress"
)

// Upstream connections default to 15 s idle, then 3 probes 5 s apart.
// With the previous
// KeepAlive of 30 s and Go's default interval 15 s and count 9, the same case
// took 165 s.
//
// TCP_USER_TIMEOUT (Linux only, see upstreamDialControl) is set to
// idle + interval * count, as Cloudflare's "When TCP sockets refuse to die"
// (2019) recommends when both are used: once it is set the kernel aborts on it
// rather than on the probe count, so a larger value would add probes and a
// smaller one would cut them. It also bounds request data the peer never
// acknowledges, where keep-alive does not run. gRPC proposal A18 likewise sets
// it only on Linux.
const (
	upstreamKeepAliveIdle     = 15 * time.Second
	upstreamKeepAliveInterval = 5 * time.Second
	upstreamKeepAliveCount    = 3
)

func newUpstreamDialer() *net.Dialer {
	return poolSettings{}.upstreamDialer()
}

func (settings poolSettings) upstreamDialer() *net.Dialer {
	dialer := &net.Dialer{Timeout: defaultUpstreamDialTimeout}
	ka := net.KeepAliveConfig{Enable: true, Idle: upstreamKeepAliveIdle, Interval: upstreamKeepAliveInterval, Count: upstreamKeepAliveCount}
	if dp := settings.deadPeer; dp.Enabled != nil {
		if !*dp.Enabled || dp.IdleSeconds < 1 || dp.IntervalSeconds < 1 || dp.Count < 1 {
			dialer.KeepAlive = platformegress.DefaultDialKeepAlive
			return dialer
		}
		ka.Idle = time.Duration(dp.IdleSeconds) * time.Second
		ka.Interval = time.Duration(dp.IntervalSeconds) * time.Second
		ka.Count = dp.Count
	}
	dialer.KeepAliveConfig = ka
	dialer.Control = upstreamDialControl(ka.Idle + ka.Interval*time.Duration(ka.Count))
	return dialer
}

func (settings poolSettings) egressDialerOptions() platformegress.DialerOptions {
	dialer := settings.upstreamDialer()
	opts := platformegress.DialerOptions{Timeout: dialer.Timeout, KeepAlive: dialer.KeepAlive, Control: dialer.Control}
	if dialer.KeepAliveConfig.Enable {
		opts.KeepAliveConfig = &dialer.KeepAliveConfig
	}
	return opts
}
