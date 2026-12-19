//go:build linux

package repository

import (
	"log/slog"
	"syscall"
	"time"
)

// tcpUserTimeout is TCP_USER_TIMEOUT from Linux include/uapi/linux/tcp.h; the
// standard library's syscall package does not define it on linux/amd64.
const tcpUserTimeout = 0x12

// upstreamDialControl sets TCP_USER_TIMEOUT on each upstream socket
// before it connects. A failure is logged and the dial goes on without the
// option, like the standard library does for the keep-alive options.
func upstreamDialControl(timeout time.Duration) func(string, string, syscall.RawConn) error {
	return func(network, _ string, raw syscall.RawConn) error {
		if network != "tcp" && network != "tcp4" && network != "tcp6" {
			return nil
		}
		var sockErr error
		if err := raw.Control(func(fd uintptr) {
			sockErr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, tcpUserTimeout, int(timeout.Milliseconds()))
		}); err != nil {
			sockErr = err
		}
		if sockErr != nil {
			slog.Warn("upstream_tcp_user_timeout_not_set", "network", network, "error", sockErr)
		}
		return nil
	}
}
