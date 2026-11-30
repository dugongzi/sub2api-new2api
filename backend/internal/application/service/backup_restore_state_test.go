//go:build unit

package service

// 移植自 W backend/internal/service/backup_recovery_test.go 中与 restore 状态相关的用例
// （W 第 168-222 行），以及 W backup_retention_test.go:23-25 的 archiveRecord 测试辅助。

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// W backup_retention_test.go:23-25
func archiveRecord(id, started string) *BackupRecord {
	return &BackupRecord{ID: id, Status: "completed", TriggeredBy: "scheduled", StartedAt: started, ExpiresAt: "2099-01-01T00:00:00Z"}
}

// W backup_recovery_test.go:168-191
// 偏差：W 第 188-189 行断言 peer.cleanupOldBackups(ctx, archiveSchedule(1)) 不删除正在恢复的对象，
// 依赖 L 未移植的月度归档保留逻辑，未移植该断言。
func TestBackupRecovery_RestoreReservationProtectsFromPeerCleanup(t *testing.T) {
	ctx := context.Background()
	repo := newMockSettingRepo()
	seedS3Config(t, repo)
	store := newMockObjectStore()
	svc := newTestBackupService(repo, &mockDumper{}, store)
	peer := newTestBackupService(repo, &mockDumper{}, store)
	cache := &fakeLeaderLockCache{}
	svc.SetLeaderLock(cache, nil)
	peer.SetLeaderLock(cache, nil)
	record := archiveRecord("old", time.Now().AddDate(-1, 0, 0).Format(time.RFC3339))
	record.S3Key = record.ID
	store.objects[record.ID] = []byte("payload")
	require.NoError(t, svc.saveRecord(ctx, record))
	restoring, err := svc.beginBackupRestore(ctx, record.ID)
	require.NoError(t, err)
	require.Equal(t, "running", restoring.RestoreStatus)
	_, err = peer.beginBackupRestore(ctx, record.ID)
	require.ErrorIs(t, err, ErrRestoreInProgress)
	require.Contains(t, store.objects, record.ID)
	require.ErrorIs(t, peer.DeleteBackup(ctx, record.ID), ErrRestoreInProgress)
}

// W backup_recovery_test.go:193-201
func TestBackupRecovery_FailedRestoreCannotRecreateMissingRecord(t *testing.T) {
	ctx := context.Background()
	svc := newTestBackupService(newMockSettingRepo(), &mockDumper{}, newMockObjectStore())
	record := archiveRecord("removed", time.Now().Format(time.RFC3339))
	record.RestoreStatus = "failed"
	require.ErrorIs(t, svc.saveRestoreRecord(ctx, record), ErrBackupNotFound)
	_, err := svc.GetBackupRecord(ctx, record.ID)
	require.ErrorIs(t, err, ErrBackupNotFound)
}

// W backup_recovery_test.go:203-222
func TestBackupRecovery_LateRestoreResultCannotReleaseNewProtection(t *testing.T) {
	ctx := context.Background()
	svc := newTestBackupService(newMockSettingRepo(), &mockDumper{}, newMockObjectStore())
	record := archiveRecord("restoring", time.Now().AddDate(-1, 0, 0).Format(time.RFC3339))
	record.RestoreStatus = "running"
	record.RestoreStartedAt = time.Now().Add(-time.Hour).Format(time.RFC3339)
	require.NoError(t, svc.saveRecord(ctx, record))
	svc.recoverStaleRecords()
	current, err := svc.beginBackupRestore(ctx, record.ID)
	require.NoError(t, err)
	for _, status := range []string{"failed", "completed"} {
		record.RestoreStatus = status
		require.Error(t, svc.saveRestoreRecord(ctx, record))
		saved, err := svc.GetBackupRecord(ctx, record.ID)
		require.NoError(t, err)
		require.Equal(t, "running", saved.RestoreStatus)
		require.Equal(t, current.RestoreStartedAt, saved.RestoreStartedAt)
		require.ErrorIs(t, svc.DeleteBackup(ctx, record.ID), ErrRestoreInProgress)
	}
}
