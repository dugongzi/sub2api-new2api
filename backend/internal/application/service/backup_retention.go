package service

import (
	"context"
	"fmt"
	"time"
)

// 移植自 W backend/internal/service/backup_retention.go:16-69（仅 lockBackupRecordUpdates）。
// 偏差：W 该文件其余内容（月度归档 BackupMonthlyArchive*/assignMonthlyArchive 等）属于月度归档功能，L 未引入，未移植。

// Records and the archive checkpoint share a read/modify/write boundary across
// instances, including manual backups and restore status updates. Use the same
// backend consistently; a Redis error must not silently switch to a DB lock
// while another instance still owns the Redis lock.
func (s *BackupService) lockBackupRecordUpdates(ctx context.Context) (context.Context, func(), error) {
	s.recordsMu.Lock()
	writeCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	waitCtx, stopWaiting := context.WithTimeout(writeCtx, 10*time.Second)
	defer stopWaiting()
	const key = "backup:records:writer"
	for {
		var release func()
		var ok bool
		if s.lockCache != nil {
			var err error
			// 偏差：W 使用 backupScheduledLeaderLockTTL（W backup_service.go:48，35 分钟）。L 的
			// backupScheduledLockTTL 为 6h5m（绑定 L 的备份作业时长），不适用于短临界区写锁，
			// 因此这里直接写入 W 的取值 35 分钟。
			ok, err = s.lockCache.TryAcquireLeaderLock(waitCtx, key, s.instanceID, 35*time.Minute)
			if err != nil {
				cancel()
				s.recordsMu.Unlock()
				return nil, nil, fmt.Errorf("lock backup records: %w", err)
			}
			release = func() {
				ctx, done := context.WithTimeout(context.Background(), 2*time.Second)
				defer done()
				_ = s.lockCache.ReleaseLeaderLock(ctx, key, s.instanceID)
			}
		} else if s.db != nil {
			// A session advisory lock holds a connection while the repository
			// needs another. Redis avoids this requirement in production.
			if s.db.Stats().MaxOpenConnections == 1 {
				cancel()
				s.recordsMu.Unlock()
				return nil, nil, fmt.Errorf("backup record locking requires Redis or at least two database connections")
			}
			var err error
			release, ok, err = tryAcquireDBAdvisoryLockWithError(waitCtx, s.db, hashAdvisoryLockID(key))
			if err != nil {
				cancel()
				s.recordsMu.Unlock()
				return nil, nil, fmt.Errorf("lock backup records: %w", err)
			}
		} else {
			release, ok = func() {}, true
		}
		if ok {
			return writeCtx, func() { release(); cancel(); s.recordsMu.Unlock() }, nil
		}
		select {
		case <-waitCtx.Done():
			cancel()
			s.recordsMu.Unlock()
			return nil, nil, fmt.Errorf("lock backup records: %w", waitCtx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
}
