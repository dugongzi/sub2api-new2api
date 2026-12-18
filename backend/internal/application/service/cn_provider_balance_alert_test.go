//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type notificationBalanceAccountRepo struct {
	AccountRepository
	err error
}

func (r notificationBalanceAccountRepo) UpdateExtra(context.Context, int64, map[string]any) error {
	return r.err
}

func TestAdminNotificationBalanceProbeRequiresCompletePersistedWallet(t *testing.T) {
	for _, tt := range []struct {
		name, platform, body string
		persistError         error
		want                 bool
	}{
		{"kimi zero", PlatformKimi, `{"code":0,"data":{"available_balance":0}}`, nil, true},
		{"kimi absent", PlatformKimi, `{"code":0,"data":{}}`, nil, false},
		{"kimi rejected", PlatformKimi, `{"code":1,"data":{"available_balance":0}}`, nil, false},
		{"positive currency", PlatformDeepseek, `{"balance_infos":[{"total_balance":0},{"total_balance":"1"}]}`, nil, false},
		{"incomplete currency", PlatformDeepseek, `{"balance_infos":[{"total_balance":0},{"currency":"USD"}]}`, nil, false},
		{"all exhausted", PlatformDeepseek, `{"balance_infos":[{"total_balance":"-0.50"},{"total_balance":0}]}`, nil, true},
		{"failed persistence", PlatformKimi, `{"code":0,"data":{"available_balance":0}}`, errors.New("write failed"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			alerts := &fakeAlertSink{enabled: true}
			account := &Account{ID: 42, Platform: tt.platform, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture", "account_mode": AccountModePayG}}
			upstream := &cnProbeRoutedUpstream{body: tt.body}
			svc := NewCNProviderBalanceService(notificationBalanceAccountRepo{err: tt.persistError}, nil, upstream, nil)
			svc.balanceAlerts = alerts
			_, err := svc.QueryBalanceForAccount(t.Context(), account)
			require.NoError(t, err)
			require.Equal(t, tt.want, len(alerts.ids) == 1)
			require.Equal(t, 1, upstream.routedCalls)
		})
	}
}
