package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
)

func openAIFastTestGroup(platform string, force, free bool) *Group {
	return &Group{
		ID:              7,
		Platform:        platform,
		Status:          StatusActive,
		Hydrated:        true,
		ForceOpenAIFast: force,
		FreeOpenAIFast:  free,
	}
}

func TestSanitizeGroupOpenAIFastClearsUnsupportedPlatform(t *testing.T) {
	anthropic := &Group{Platform: PlatformAnthropic, ForceOpenAIFast: true, FreeOpenAIFast: true}
	sanitizeGroupOpenAIFast(anthropic)
	require.False(t, anthropic.ForceOpenAIFast)
	require.False(t, anthropic.FreeOpenAIFast)

	for _, platform := range []string{PlatformOpenAI, PlatformComposite} {
		group := &Group{Platform: platform, ForceOpenAIFast: true, FreeOpenAIFast: true}
		sanitizeGroupOpenAIFast(group)
		require.True(t, group.ForceOpenAIFast, "platform %s must keep force flag", platform)
		require.True(t, group.FreeOpenAIFast, "platform %s must keep free flag", platform)
	}
}

func TestOpenAIGroupForcesFastRequiresTrustedOpenAIGroup(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	require.False(t, openAIGroupForcesFast(context.Background(), account), "missing group must not force")

	ctxWithGroup := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, true, false))
	require.True(t, openAIGroupForcesFast(ctxWithGroup, account))

	ctxDisabled := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, false, false))
	require.False(t, openAIGroupForcesFast(ctxDisabled, account))

	ctxComposite := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformComposite, true, false))
	require.True(t, openAIGroupForcesFast(ctxComposite, account))

	// 非 OpenAI 账号（如 Grok）不参与 OpenAI 分组 Fast 策略。
	require.False(t, openAIGroupForcesFast(ctxWithGroup, &Account{Platform: PlatformGrok, Type: AccountTypeAPIKey}))

	// 未水合的分组不生效。
	unhydrated := openAIFastTestGroup(PlatformOpenAI, true, false)
	unhydrated.Hydrated = false
	ctxUnhydrated := context.WithValue(context.Background(), ctxkey.Group, unhydrated)
	require.False(t, openAIGroupForcesFast(ctxUnhydrated, account))
}

func TestApplyOpenAIFastPolicyToBodyForcesGroupPriority(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	ctx := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, true, false))

	updated, err := svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-5.5", []byte(`{"model":"gpt-5.5","service_tier":"flex"}`))
	require.NoError(t, err)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	// 客户端未声明档位时，分组强制也应写入 priority。
	updated, err = svc.applyOpenAIFastPolicyToBody(ctx, account, "gpt-5.5", []byte(`{"model":"gpt-5.5"}`))
	require.NoError(t, err)
	require.Equal(t, OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	// 未开启分组强制时保持原样。
	ctxOff := context.WithValue(context.Background(), ctxkey.Group, openAIFastTestGroup(PlatformOpenAI, false, false))
	updated, err = svc.applyOpenAIFastPolicyToBody(ctxOff, account, "gpt-5.5", []byte(`{"model":"gpt-5.5"}`))
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(updated, "service_tier").Exists())
}

func TestGroupBillsOpenAIFastAtStandardMatrix(t *testing.T) {
	openAIAccount := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	require.True(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, true)}, openAIAccount, "priority"))
	require.True(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformComposite, false, true)}, openAIAccount, "fast"))

	// 分组未开启 free fast。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, false)}, openAIAccount, "priority"))
	// 非 Standard 之外的档位不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformOpenAI, false, true)}, openAIAccount, "flex"))
	// 非 OpenAI 账号不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformComposite, false, true)}, &Account{Platform: PlatformGrok, Type: AccountTypeAPIKey}, "priority"))
	// 平台不支持时不触发。
	require.False(t, groupBillsOpenAIFastAtStandard(
		&APIKey{Group: openAIFastTestGroup(PlatformAnthropic, false, true)}, openAIAccount, "priority"))
}
