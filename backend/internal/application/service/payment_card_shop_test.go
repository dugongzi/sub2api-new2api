//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/ent/paymentproviderinstance"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/payment"
	"github.com/stretchr/testify/require"
)

func TestValidateCardShop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		config  map[string]string
		types   string
		wantErr bool
	}{
		{name: "recharge default only", config: map[string]string{"recharge": "https://shop.example/recharge"}, types: "alipay,wxpay"},
		{name: "scene defaults and method overrides", config: map[string]string{"recharge": "https://shop.example/recharge", "recharge_alipay": "https://shop.example/alipay", "subscription": "https://shop.example/subscription", "subscription_wxpay": "https://shop.example/wechat"}, types: "alipay,wxpay"},
		{name: "subscription only", config: map[string]string{"subscription": "https://shop.example/subscription"}, types: "wxpay"},
		{name: "no payment methods", config: map[string]string{"recharge": "https://shop.example"}, wantErr: true},
		{name: "no scene default", config: map[string]string{}, types: "alipay", wantErr: true},
		{name: "non HTTPS default", config: map[string]string{"recharge": "http://shop.example"}, types: "alipay", wantErr: true},
		{name: "userinfo is rejected", config: map[string]string{"recharge": "https://user:pass@shop.example"}, types: "alipay", wantErr: true},
		{name: "override requires matching default", config: map[string]string{"recharge_alipay": "https://shop.example/alipay"}, types: "alipay", wantErr: true},
		{name: "only alipay and wechat are supported", config: map[string]string{"recharge": "https://shop.example"}, types: "stripe", wantErr: true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateCardShop(tt.config, tt.types)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCardShopLinksUsesSceneAndMethodOverrides(t *testing.T) {
	t.Parallel()
	client := newPaymentConfigServiceTestClient(t)
	svc := NewPaymentConfigService(client, nil, []byte("0123456789abcdef0123456789abcdef"))
	_, err := svc.CreateProviderInstance(context.Background(), CreateProviderInstanceRequest{
		ProviderKey: payment.TypeCardShop, Name: "Card Shop", Enabled: true,
		SupportedTypes: []string{payment.TypeAlipay, payment.TypeWxpay},
		Config: map[string]string{
			"recharge": "https://shop.example/recharge", "recharge_alipay": "https://shop.example/recharge-alipay",
			"subscription": "https://shop.example/subscription",
		},
		RefundEnabled: true, AllowUserRefund: true,
	})
	require.NoError(t, err)
	shop, err := client.PaymentProviderInstance.Query().Where(paymentproviderinstance.NameEQ("Card Shop")).Only(context.Background())
	require.NoError(t, err)
	unsafeRefund := true
	_, err = svc.UpdateProviderInstance(context.Background(), shop.ID, UpdateProviderInstanceRequest{
		RefundEnabled: &unsafeRefund, AllowUserRefund: &unsafeRefund,
	})
	require.NoError(t, err)
	shop, err = client.PaymentProviderInstance.Get(context.Background(), shop.ID)
	require.NoError(t, err)
	require.False(t, shop.RefundEnabled)
	require.False(t, shop.AllowUserRefund)

	_, err = svc.CreateProviderInstance(context.Background(), CreateProviderInstanceRequest{
		ProviderKey: payment.TypeCardShop, Name: "Disabled Shop", Enabled: false,
		SupportedTypes: []string{}, Config: map[string]string{},
	})
	require.NoError(t, err, "disabled instances can remain incomplete drafts")

	links, err := svc.CardShopLinks(context.Background())
	require.NoError(t, err)
	require.Len(t, links, 4)
	require.Equal(t, "recharge", links[0].Scene)
	require.Equal(t, "alipay", links[0].Method)
	require.Equal(t, "https://shop.example/recharge-alipay", links[0].URL)
	require.Equal(t, "https://shop.example/recharge", links[1].URL)
	require.Equal(t, "subscription", links[2].Scene)
	require.Equal(t, "https://shop.example/subscription", links[2].URL)

	eligible, err := svc.GetUserRefundEligibleInstanceIDs(context.Background())
	require.NoError(t, err)
	require.Empty(t, eligible, "card shop providers cannot be eligible for refunds")
}
