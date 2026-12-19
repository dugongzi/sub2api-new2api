//go:build !linux

package repository

import (
	"syscall"
	"time"
)

// upstreamDialControl is nil off Linux: TCP_USER_TIMEOUT is a Linux socket
// option, and the keep-alive configuration alone bounds idle connections.
func upstreamDialControl(time.Duration) func(string, string, syscall.RawConn) error { return nil }
