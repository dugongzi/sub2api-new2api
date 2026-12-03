package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type usageDetailRepoStub struct {
	service.UsageLogRepository
	record *service.UsageLog
	calls  int
}

func (s *usageDetailRepoStub) GetByID(context.Context, int64) (*service.UsageLog, error) {
	s.calls++
	return s.record, nil
}

type usageDetailSettingRepoStub struct {
	service.SettingRepository
	value string
	err   error
}

func (s *usageDetailSettingRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return map[string]string{service.SettingKeyAllowUserViewUsageDetails: s.value}, nil
}

func newUsageDetailTestRouter(usageRepo *usageDetailRepoStub, settingService *service.SettingService, channels *service.ChannelService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewUsageHandler(service.NewUsageService(usageRepo, nil, nil, nil), nil, nil, settingService, channels)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 42})
		c.Next()
	})
	router.GET("/usage/:id", h.GetByID)
	return router
}

func TestUsageDetailAccessDefaultsToDisabledAndFailsClosed(t *testing.T) {
	tests := []struct {
		name           string
		settingService *service.SettingService
	}{
		{name: "setting service unavailable"},
		{
			name: "setting missing",
			settingService: service.NewSettingService(
				&usageDetailSettingRepoStub{},
				&config.Config{},
			),
		},
		{
			name: "setting read failure",
			settingService: service.NewSettingService(
				&usageDetailSettingRepoStub{err: errors.New("database unavailable")},
				&config.Config{},
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usageRepo := &usageDetailRepoStub{record: &service.UsageLog{ID: 7, UserID: 42}}
			router := newUsageDetailTestRouter(usageRepo, tt.settingService, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/7", nil))

			require.Equal(t, http.StatusForbidden, rec.Code)
			require.Zero(t, usageRepo.calls, "disabled detail access must not query the usage record")
		})
	}
}

func TestUsageDetailAccessAllowsOwnerWhenExplicitlyEnabled(t *testing.T) {
	usageRepo := &usageDetailRepoStub{record: &service.UsageLog{ID: 7, UserID: 42, RequestID: "req_detail"}}
	settingService := service.NewSettingService(
		&usageDetailSettingRepoStub{value: "true"},
		&config.Config{},
	)
	router := newUsageDetailTestRouter(usageRepo, settingService, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/7", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 1, usageRepo.calls)
	require.Contains(t, rec.Body.String(), `"request_id":"req_detail"`)
}

func TestUsageDetailAccessStillRejectsAnotherUsersRecordWhenEnabled(t *testing.T) {
	usageRepo := &usageDetailRepoStub{record: &service.UsageLog{ID: 7, UserID: 99}}
	settingService := service.NewSettingService(
		&usageDetailSettingRepoStub{value: "true"},
		&config.Config{},
	)
	router := newUsageDetailTestRouter(usageRepo, settingService, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/7", nil))

	require.Equal(t, http.StatusForbidden, rec.Code)
	require.Equal(t, 1, usageRepo.calls)
}

type usageDisclosureChannelRepo struct {
	service.ChannelRepository
}

func (usageDisclosureChannelRepo) ListAll(context.Context) ([]service.Channel, error) {
	return []service.Channel{{ID: 11, FeaturesConfig: map[string]any{"expose_response_model": true}}}, nil
}

func TestUsageDetailAccessResponseModelScopedByOwnerAndChannel(t *testing.T) {
	channels := service.NewChannelService(usageDisclosureChannelRepo{}, nil, nil, nil)
	settings := service.NewSettingService(&usageDetailSettingRepoStub{value: "true"}, &config.Config{})
	for _, tc := range []struct {
		name          string
		user, channel int64
		status        int
		exposed       bool
	}{
		{"owner opted in", 42, 11, http.StatusOK, true},
		{"owner unknown channel", 42, 12, http.StatusOK, false},
		{"other owner opted in", 99, 11, http.StatusForbidden, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			final, intermediate := "visible-final-model", "private-intermediate-model"
			repo := &usageDetailRepoStub{record: &service.UsageLog{
				ID: 7, UserID: tc.user, ChannelID: &tc.channel, Model: "requested",
				UpstreamResponseModel: &final, UpstreamModel: &intermediate,
			}}
			router := newUsageDetailTestRouter(repo, settings, channels)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/7", nil))
			require.Equal(t, tc.status, rec.Code)
			if tc.exposed {
				require.Contains(t, rec.Body.String(), `"response_model":"visible-final-model"`)
			} else {
				require.NotContains(t, rec.Body.String(), "response_model")
			}
			require.NotContains(t, rec.Body.String(), intermediate)
		})
	}
}
