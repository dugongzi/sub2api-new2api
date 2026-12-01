//go:build unit

package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/usagestats"
	"github.com/stretchr/testify/require"
)

type waitQuotaUsage struct {
	service.UsageLogRepository
	publish chan struct{}
}

func (u waitQuotaUsage) GetAccountWindowStats(context.Context, int64, time.Time) (*usagestats.AccountStats, error) {
	<-u.publish
	return &usagestats.AccountStats{Tokens: 95}, nil
}

type waitQuotaSlots struct {
	*concurrencyCacheMock
	released []int64
}

func (s *waitQuotaSlots) ReleaseAccountSlot(_ context.Context, id int64, _ string) error {
	s.released = append(s.released, id)
	return nil
}

var waitQuotaTestID atomic.Int64

func TestGrokResponsesWaitQuotaReleasesAndReselects(t *testing.T) {
	h, repo, upstream, router, cleanup := newGrokCredentialFailoverHandler(t, "healthy")
	defer cleanup()
	a := int64(8820000) + 2*waitQuotaTestID.Add(1)
	b := a + 1
	repo.accounts[0].ID, repo.accounts[1].ID = a, b
	repo.accounts[0].Credentials["plan_type"] = "free"
	repo.accounts[0].Credentials["expires_at"] = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	cfg := h.cfg
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	usage := waitQuotaUsage{publish: make(chan struct{})}
	publish := sync.OnceFunc(func() { close(usage.publish) })
	defer publish()
	// All scheduler probes see busy slots and must return a WaitPlan.
	schedulerSlots := service.NewConcurrencyService(&concurrencyCacheMock{})
	gw := service.NewOpenAIGatewayService(repo, usage, nil, nil, nil, nil, nil, cfg, nil, schedulerSlots,
		service.NewBillingService(cfg, nil), nil, h.billingCacheService, upstream, &service.DeferredService{}, nil, service.NewGrokTokenProvider(repo, &grokCredentialHandlerTokenCache{}), nil, nil, nil, nil, nil)
	h.gatewayService = gw
	var acquired []int64
	slots := &waitQuotaSlots{concurrencyCacheMock: &concurrencyCacheMock{acquireUserSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil }}}
	slots.acquireAccountSlotFn = func(ctx context.Context, id int64, _ int, _ string) (bool, error) {
		if id == a && len(acquired) == 0 {
			publish()
			// Wait for the shared observation to become visible to the production selector.
			require.Eventually(t, func() bool {
				_, _, err := gw.SelectAccountWithSchedulerForCapability(ctx, nil, "", "", "grok", map[int64]struct{}{b: {}}, service.OpenAIUpstreamTransportAny, service.OpenAIEndpointCapabilityResponses, false, false, false, service.PlatformGrok)
				return errors.Is(err, service.ErrNoAvailableAccounts)
			}, time.Second*3, time.Millisecond*5)
		}
		acquired = append(acquired, id)
		return true, nil
	}
	h.concurrencyHelper = NewConcurrencyHelper(service.NewConcurrencyService(slots), SSEPingFormatNone, time.Second)
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(`{"model":"grok","input":"hello","stream":false}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, []int64{a, b}, acquired)
	require.Equal(t, []int64{a, b}, slots.released)
	require.Equal(t, []int64{b}, upstream.accountHits())
}
