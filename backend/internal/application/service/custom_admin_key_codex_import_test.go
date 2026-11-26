//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

// 受限导入的授权判定发生在任何仓储/事务访问之前，因此可用空服务实例验证边界。
func scopedCodexTestContext(permissions []string, groupIDs []int64) context.Context {
	return adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{Policy: adminaccess.Policy{
		Rules: []adminaccess.Rule{{
			Permissions: permissions, GroupIDs: groupIDs,
			AccountTypes: []string{AccountTypeOAuth}, Platforms: []string{PlatformOpenAI},
		}},
	}})
}

func scopedCodexTestInput() *CreateAccountInput {
	rate := 1.0
	return &CreateAccountInput{
		Name: "导入创建", Platform: PlatformOpenAI, Type: AccountTypeOAuth, GroupIDs: []int64{1},
		Credentials: map[string]any{"access_token": "new", "refresh_token": "refresh", "email": "test@example.com", "chatgpt_account_id": "acct"},
		Extra:       map[string]any{"import_source": "codex_session", "codex_fingerprint_mode": "off"},
		Concurrency: 40, RateMultiplier: &rate,
	}
}

var scopedCodexAllPermissions = []string{"accounts.create", "accounts.credentials", "accounts.schedule", "accounts.network", "accounts.groups"}

func TestScopedCodexCreateRequiresEveryScopePermission(t *testing.T) {
	svc := &adminServiceImpl{}
	for _, missing := range []string{"accounts.create", "accounts.credentials", "accounts.schedule", "accounts.network"} {
		t.Run("缺少"+missing, func(t *testing.T) {
			permissions := make([]string, 0, len(scopedCodexAllPermissions))
			for _, p := range scopedCodexAllPermissions {
				if p != missing {
					permissions = append(permissions, p)
				}
			}
			_, err := svc.ScopedAdminCreateCodex(scopedCodexTestContext(permissions, []int64{1}), scopedCodexTestInput())
			require.Equal(t, 403, infraerrors.Code(err), "缺少 %s 必须被拒", missing)
		})
	}
}

// 目标分组必须在授权范围内；未授权分组与空分组都要显式拒绝，不能靠默认组兜底。
func TestScopedCodexCreateRejectsUnauthorizedOrMissingGroups(t *testing.T) {
	svc := &adminServiceImpl{}
	ctx := scopedCodexTestContext(scopedCodexAllPermissions, []int64{1})
	for _, groups := range [][]int64{{1, 2}, {2}, {}, {0}} {
		input := scopedCodexTestInput()
		input.GroupIDs = groups
		_, err := svc.ScopedAdminCreateCodex(ctx, input)
		require.Equal(t, 403, infraerrors.Code(err), "分组 %v 必须被拒", groups)
	}
}

func TestScopedCodexCreateRejectsUnsupportedShape(t *testing.T) {
	svc := &adminServiceImpl{}
	ctx := scopedCodexTestContext(scopedCodexAllPermissions, []int64{1})

	apiKey := scopedCodexTestInput()
	apiKey.Type = AccountTypeAPIKey
	_, err := svc.ScopedAdminCreateCodex(ctx, apiKey)
	require.Equal(t, 400, infraerrors.Code(err))

	zeroRate := scopedCodexTestInput()
	rate := 0.0
	zeroRate.RateMultiplier = &rate
	_, err = svc.ScopedAdminCreateCodex(ctx, zeroRate)
	require.Equal(t, 403, infraerrors.Code(err), "受限导入不能改计费倍率")

	skipCheck := scopedCodexTestInput()
	skipCheck.SkipMixedChannelCheck = true
	_, err = svc.ScopedAdminCreateCodex(ctx, skipCheck)
	require.Equal(t, 400, infraerrors.Code(err), "不能跳过分组风险检查")

	badExtra := scopedCodexTestInput()
	badExtra.Extra["quota_used"] = 0
	_, err = svc.ScopedAdminCreateCodex(ctx, badExtra)
	require.Equal(t, 400, infraerrors.Code(err), "extra 只允许解析器产出的字段")

	modelMapping := scopedCodexTestInput()
	modelMapping.Credentials["model_mapping"] = map[string]any{"a": "b"}
	_, err = svc.ScopedAdminCreateCodex(ctx, modelMapping)
	require.Equal(t, 403, infraerrors.Code(err), "model_mapping 需独立授权")

	badCredential := scopedCodexTestInput()
	badCredential.Credentials["unknown"] = "x"
	_, err = svc.ScopedAdminCreateCodex(ctx, badCredential)
	require.Equal(t, 400, infraerrors.Code(err), "未开放凭证字段必须拒绝")
}

// 授权全部满足后会继续进入事务；此处无 ent 客户端，用错误类型确认没有在验权前放行或误判。
func TestScopedCodexCreatePassesAuthorizationThenNeedsTransaction(t *testing.T) {
	svc := &adminServiceImpl{}
	ctx := scopedCodexTestContext(scopedCodexAllPermissions, []int64{1})
	_, err := svc.ScopedAdminCreateCodex(ctx, scopedCodexTestInput())
	require.Error(t, err)
	require.NotEqual(t, 403, infraerrors.Code(err), "授权通过后不应再报权限错误")
}
