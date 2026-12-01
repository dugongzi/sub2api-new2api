//go:build unit

package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// W backend/internal/handler/admin/backup_handler.go:143-151 的 HTTP 确认语义。
func TestBackupDeleteArchiveRequiresExplicitConfirmation(t *testing.T) {
	repo := newTestSettingRepo()
	repo.values["backup_records"] = `[{"id":"a","status":"completed","monthly_archive":{"dates":["2026-11-30"],"retain_count":0}}]`
	svc := service.NewBackupService(repo, &config.Config{}, nil, nil, nil)
	t.Cleanup(svc.Stop)
	router := gin.New()
	router.DELETE("/backups/:id", NewBackupHandler(svc, nil, nil).DeleteBackup)
	for _, query := range []string{"", "?delete_archived=false", "?delete_archived=1", "?delete_archived=true"} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodDelete, "/backups/a"+query, nil))
		if query == "?delete_archived=true" {
			require.Equal(t, http.StatusOK, res.Code)
			_, err := svc.GetBackupRecord(t.Context(), "a")
			require.ErrorIs(t, err, service.ErrBackupNotFound)
		} else {
			require.Equal(t, http.StatusConflict, res.Code)
			require.Contains(t, res.Body.String(), "BACKUP_ARCHIVE_PROTECTED")
		}
	}
}
