package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// SessionLimitLeaseCache 是 SessionLimitCache 的可选扩展：为“本请求新建的会话注册”
// 发放租约 token，释放时只在 token 仍匹配（期间没有其他请求注册/刷新同一会话）时
// 才删除会话，避免按 session hash 无条件删除误清并行成功请求的会话槽。
type SessionLimitLeaseCache interface {
	// RegisterSessionLease 与 RegisterSession 语义相同；created=true 表示本次新建了会话
	// 并以 leaseToken 记录释放权。会话已存在时会撤销旧租约（另一个请求开始依赖它）。
	RegisterSessionLease(ctx context.Context, accountID int64, sessionUUID string, maxSessions int, idleTimeout time.Duration, leaseToken string) (allowed bool, created bool, err error)
	// ReleaseSessionLease 仅在租约 token 仍匹配时删除会话注册（compare-and-delete，幂等）。
	ReleaseSessionLease(ctx context.Context, accountID int64, sessionUUID string, leaseToken string) (released bool, err error)
}

const sessionSlotLeaseReleaseTimeout = 2 * time.Second

// SessionSlotLeases 记录一次网关请求在各账号上新建的会话注册租约。
// 只在 gateway.session_limit_release_on_failure 开启时由调度路径填充。
type SessionSlotLeases struct {
	mu     sync.Mutex
	token  string
	leases map[int64]string
}

type sessionSlotLeasesCtxKey struct{}

// NewSessionSlotLeases 为一次请求创建租约集合；每个请求一个唯一 token。
func NewSessionSlotLeases() *SessionSlotLeases {
	return &SessionSlotLeases{token: uuid.NewString(), leases: make(map[int64]string)}
}

// WithSessionSlotLeases 把租约集合挂到 context，供 checkAndRegisterSession 使用。
func WithSessionSlotLeases(ctx context.Context, leases *SessionSlotLeases) context.Context {
	if leases == nil {
		return ctx
	}
	return context.WithValue(ctx, sessionSlotLeasesCtxKey{}, leases)
}

func sessionSlotLeasesFromContext(ctx context.Context) *SessionSlotLeases {
	if ctx == nil {
		return nil
	}
	leases, _ := ctx.Value(sessionSlotLeasesCtxKey{}).(*SessionSlotLeases)
	return leases
}

func (l *SessionSlotLeases) record(accountID int64, sessionID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.leases[accountID] = sessionID
}

func (l *SessionSlotLeases) takeAll() map[int64]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.leases) == 0 {
		return nil
	}
	current := l.leases
	l.leases = make(map[int64]string)
	return current
}

// Forget 放弃全部释放权（请求已被上游服务，会话保持空闲超时语义）。
func (l *SessionSlotLeases) Forget() {
	if l == nil {
		return
	}
	l.mu.Lock()
	clear(l.leases)
	l.mu.Unlock()
}

// SessionLimitReleaseOnFailureEnabled 返回是否启用失败请求的会话槽租约释放。
func (s *GatewayService) SessionLimitReleaseOnFailureEnabled() bool {
	if s == nil || s.cfg == nil {
		return false
	}
	if _, ok := s.sessionLimitCache.(SessionLimitLeaseCache); !ok {
		return false
	}
	return s.cfg.Gateway.SessionLimitReleaseOnFailure
}

// ReleaseSessionSlotLease 释放本请求在 accountID 上新建的会话注册（转发失败、换号时调用）。
// 只有租约仍匹配时才删除；其他请求已经注册/刷新同一会话时保持不变。
func (s *GatewayService) ReleaseSessionSlotLease(leases *SessionSlotLeases, accountID int64) {
	if leases == nil {
		return
	}
	leases.mu.Lock()
	session, ok := leases.leases[accountID]
	delete(leases.leases, accountID)
	leases.mu.Unlock()
	if ok {
		s.releaseSessionSlotLease(leases.token, session, accountID)
	}
}

// ReleaseAllSessionSlotLeases 释放本请求持有的全部会话注册租约（请求最终失败时调用）。
func (s *GatewayService) ReleaseAllSessionSlotLeases(leases *SessionSlotLeases) {
	if leases == nil {
		return
	}
	for id, session := range leases.takeAll() {
		s.releaseSessionSlotLease(leases.token, session, id)
	}
}

func (s *GatewayService) releaseSessionSlotLease(token, session string, accountID int64) {
	cache, ok := s.sessionLimitCache.(SessionLimitLeaseCache)
	if !ok || session == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), sessionSlotLeaseReleaseTimeout)
	defer cancel()
	if _, err := cache.ReleaseSessionLease(ctx, accountID, session, token); err != nil {
		slog.Debug("session_limit.lease_release_failed", "account_id", accountID, "error", err)
	}
}

// StartSessionSlotLeases keeps the default path allocation-free. Attach the
// returned leases only to selection contexts, never to detached billing work.
func (s *GatewayService) StartSessionSlotLeases(sessionID string) *SessionSlotLeases {
	if sessionID == "" || !s.SessionLimitReleaseOnFailureEnabled() {
		return nil
	}
	return NewSessionSlotLeases()
}

// SessionSelectionContext runs at the start of every selection attempt. This
// also covers retries caused by group fallback, admission or a wait recheck.
func (s *GatewayService) SessionSelectionContext(ctx context.Context, leases *SessionSlotLeases) context.Context {
	s.ReleaseAllSessionSlotLeases(leases)
	return WithSessionSlotLeases(ctx, leases)
}

// KeepServed preserves only the slot used by the successful upstream, leaving
// any abandoned candidate registrations for the deferred cleanup.
func (l *SessionSlotLeases) KeepServed(accountID int64) {
	if l == nil {
		return
	}
	l.mu.Lock()
	delete(l.leases, accountID)
	l.mu.Unlock()
}
