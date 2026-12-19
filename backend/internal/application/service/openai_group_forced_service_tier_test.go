package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIGroupForcedServiceTier(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	group := openAIFastTestGroup(PlatformOpenAI, false, false)
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)

	group.ForceOpenAIUltrafast = true
	require.Equal(t, OpenAIFastTierUltrafast, openAIGroupForcedServiceTier(ctx, account, "gpt-6.1-sol"))
	require.Empty(t, openAIGroupForcedServiceTier(ctx, account, "gpt-5.5"), "unsupported model must keep client tier")

	group.ForceOpenAIFast = true
	require.Equal(t, OpenAIFastTierPriority, openAIGroupForcedServiceTier(ctx, account, "gpt-5.5"), "Fast is the fallback for unsupported Ultrafast models")
	require.Equal(t, OpenAIFastTierUltrafast, openAIGroupForcedServiceTier(ctx, account, "gpt-6.1-sol"), "Ultrafast takes precedence when supported")

	group.Platform = PlatformAnthropic
	require.Empty(t, openAIGroupForcedServiceTier(ctx, account, "gpt-6.1-sol"), "unsupported group platforms must not force a tier")
	group.Platform = PlatformOpenAI
	account.Platform = PlatformGrok
	require.Empty(t, openAIGroupForcedServiceTier(ctx, account, "gpt-6.1-sol"), "non-OpenAI accounts must not be forced")
}

func TestOpenAIGroupForcedGPT62OAuthRequiresEntitlement(t *testing.T) {
	group := openAIFastTestGroup(PlatformOpenAI, false, true)
	group.ForceOpenAIUltrafast = true
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	require.Empty(t, openAIGroupForcedServiceTier(ctx, account, "gpt-6.2-sol"), "OAuth requires a plan entitlement or upstream capability")
	account.Credentials = map[string]any{"plan_type": "pro"}
	require.Equal(t, OpenAIFastTierUltrafast, openAIGroupForcedServiceTier(ctx, account, "gpt-6.2-sol"))
	require.Empty(t, openAIGroupForcedServiceTier(ctx, account, "gpt-6.2-astra"), "Pro plan does not grant Astra Ultrafast")
	group.ForceOpenAIFast = true
	require.Equal(t, OpenAIFastTierPriority, openAIGroupForcedServiceTier(ctx, account, "gpt-6.2-astra"), "unsupported entitlement falls back to Fast")
}

func TestApplyOpenAIFastPolicyToBodyForcesGroupUltrafast(t *testing.T) {
	group := openAIFastTestGroup(PlatformOpenAI, false, false)
	group.ForceOpenAIUltrafast = true
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	svc := &OpenAIGatewayService{}

	updated, err := svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-6.1-sol", []byte(`{"model":"gpt-6.1-sol","service_tier":"flex"}`))
	require.NoError(t, err)
	require.Equal(t, OpenAIFastTierUltrafast, gjson.GetBytes(updated, "service_tier").String())

	updated, err = svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-5.5", []byte(`{"model":"gpt-5.5","service_tier":"flex"}`))
	require.NoError(t, err)
	require.Equal(t, "flex", gjson.GetBytes(updated, "service_tier").String(), "unsupported models retain the client tier")
}

func TestApplyOpenAIFastPolicyToWSResponseCreateForcesGroupUltrafast(t *testing.T) {
	group := openAIFastTestGroup(PlatformOpenAI, false, false)
	group.ForceOpenAIUltrafast = true
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	svc := &OpenAIGatewayService{}

	frame, blocked, err := svc.applyOpenAIFastPolicyToWSResponseCreate(
		ctx, account, "gpt-6.1-sol", []byte(`{"type":"response.create","model":"gpt-6.1-sol","service_tier":"flex"}`),
	)
	require.NoError(t, err)
	require.Nil(t, blocked)
	require.Equal(t, OpenAIFastTierUltrafast, gjson.GetBytes(frame, "service_tier").String())
}

func TestForwardGroupForcedUltrafastSendsUltrafastUpstream(t *testing.T) {
	upstream := openAIFastForwardUpstream()
	svc := newOpenAIFastForwardServiceForTest(upstream)
	group := openAIFastTestGroup(PlatformOpenAI, false, false)
	group.ForceOpenAIUltrafast = true
	ctx, c := openAIFastForwardContext(group)

	result, err := svc.Forward(ctx, c, openAIFastForwardAccount(), []byte(
		`{"model":"gpt-6.1-sol","stream":false,"input":"hello"}`,
	))

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, OpenAIFastTierUltrafast, gjson.GetBytes(upstream.lastBody, "service_tier").String())
	require.NotNil(t, result.ServiceTier)
	require.Equal(t, OpenAIFastTierUltrafast, *result.ServiceTier)
}

func TestUltrafastOAuthRoutingHintTracksGroupAndEntitlement(t *testing.T) {
	group := openAIFastTestGroup(PlatformOpenAI, false, true)
	group.ForceOpenAIUltrafast = true
	group.ForceOpenAIFast = true
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"plan_type": "pro"}}
	svc := &OpenAIGatewayService{}
	for model, tier := range map[string]string{"gpt-6.2-sol": "ultrafast", "gpt-6.2-astra": "priority"} {
		body, err := svc.applyOpenAIFastPolicyToBody(ctx, account, model, []byte(`{"model":"`+model+`","service_tier":"flex"}`))
		require.NoError(t, err)
		require.Equal(t, tier, gjson.GetBytes(body, "service_tier").String())
		headers := make(http.Header)
		setOpenAICodexRoutingHint(headers, account, model, gjson.GetBytes(body, "service_tier").String())
		require.Equal(t, "model="+model+";tier="+tier, headers.Get(openAICodexRoutingHintHeader))
	}
}
