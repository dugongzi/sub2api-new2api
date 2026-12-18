//go:build unit

// 偏差：W 原文件无构建标签；L service 包的测试辅助位于 unit 标签文件，故同标签。

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAstraCodexToolCapabilitiesFollowAPIKeyAlias(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"my-astra": "gpt-6-astra"},
	}}
	account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{
			"supports_search_tool": json.RawMessage("true"), "apply_patch_tool_type": json.RawMessage(`"freeform"`),
			"use_responses_lite": json.RawMessage("false"),
		}},
	}})
	for _, source := range []string{`{"data":[{"id":"my-astra"}]}`, `{"models":[{"slug":"my-astra"}]}`} {
		converted := convertOpenAIModelListToCodexManifestForAccount([]byte(source), account)
		body, err := completeAPIKeyCodexModelsManifestMetadata(converted, true, account)
		require.NoError(t, err)
		models := decodeCodexManifestModels(t, body)
		require.Len(t, models, 1)
		model := models[0]
		require.Equal(t, "my-astra", model["slug"])
		require.Equal(t, "my-astra", model["display_name"])
		require.Equal(t, true, model["supports_search_tool"])
		require.Equal(t, "freeform", model["apply_patch_tool_type"])
		require.Equal(t, false, model["use_responses_lite"])
	}
}

func TestAstraCodexToolCapabilitiesKeepAPIKeyResponsesLiteGuard(t *testing.T) {
	account := Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"my-astra": "gpt-6-astra"},
	}}
	account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{"use_responses_lite": json.RawMessage("true")}},
	}})
	body, err := buildCodexModelsManifestForAccounts(PlatformOpenAI, []string{"my-astra"}, []Account{account}, nil, nil, true)
	require.NoError(t, err)
	require.Equal(t, false, decodeCodexManifestModels(t, body)[0]["use_responses_lite"])
	body, err = adjustAPIKeyCodexModelsManifest([]byte(`{"models":[{"slug":"my-astra","use_responses_lite":true}]}`), &account)
	require.NoError(t, err)
	require.Equal(t, false, decodeCodexManifestModels(t, body)[0]["use_responses_lite"])
}

// Scenario: an OpenAI group keeps a failover account whose mapping points the
// shared public alias at a different upstream model. Without an explicit routing
// rule the alias target is ambiguous and capabilities must fail closed; with one,
// the operator has declared who serves the alias, so the reasoning slider and
// image input must survive.
func TestCodexAliasFailoverMappingHonorsModelRouting(t *testing.T) {
	newAccount := func(id int64, target string, priority int) Account {
		return Account{
			ID:       id,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Priority: priority,
			Credentials: map[string]any{
				"base_url":      "https://relay.example/v1",
				"model_mapping": map[string]any{"gpt-6-astra": target},
			},
		}
	}
	// Account 16-alike serves the alias natively; account 1-alike is the failover
	// and can only reach a different upstream model.
	primary := newAccount(16, "gpt-6-astra", 0)
	failover := newAccount(1, "gpt-5.6-sol", 10)
	accounts := []Account{primary, failover}

	// supported_reasoning_levels entries are {effort, description} objects; the
	// slider only cares about the effort names.
	manifestFieldsOf := func(t *testing.T, group *Group) ([]string, any, any) {
		t.Helper()
		body, err := buildCodexModelsManifestForAccounts(
			PlatformOpenAI, []string{"gpt-6-astra"}, accounts, group, nil, true,
		)
		require.NoError(t, err)
		models := decodeCodexManifestModels(t, body)
		require.Len(t, models, 1)
		model := models[0]
		require.Equal(t, "gpt-6-astra", model["slug"])
		var efforts []string
		levels, _ := model["supported_reasoning_levels"].([]any)
		for _, level := range levels {
			entry, ok := level.(map[string]any)
			require.True(t, ok, "reasoning level entry must be an object")
			effort, ok := entry["effort"].(string)
			require.True(t, ok, "reasoning level entry must carry an effort name")
			efforts = append(efforts, effort)
		}
		return efforts, model["default_reasoning_level"], model["input_modalities"]
	}

	t.Run("no routing rule still fails closed", func(t *testing.T) {
		levels, def, modalities := manifestFieldsOf(t, nil)
		require.Empty(t, levels, "ambiguous alias target must not advertise reasoning levels")
		require.Nil(t, def)
		require.Equal(t, []any{"text", "image"}, modalities,
			"image input is resolved per-account independently of routing rules")
	})

	t.Run("routing rule resolves the alias", func(t *testing.T) {
		group := &Group{
			ID:                  2,
			Platform:            PlatformOpenAI,
			ModelRoutingEnabled: true,
			ModelRouting:        map[string][]int64{"gpt-6-astra": {16, 1}},
		}
		levels, def, modalities := manifestFieldsOf(t, group)
		require.Equal(t,
			[]string{"low", "medium", "high", "xhigh", "max", "ultra"},
			levels,
			"routed alias must keep a movable reasoning slider",
		)
		require.Equal(t, "medium", def)
		require.Contains(t, modalities, "image")
	})

	t.Run("routing disabled falls back to failing closed", func(t *testing.T) {
		group := &Group{
			ID:                  2,
			Platform:            PlatformOpenAI,
			ModelRoutingEnabled: false,
			ModelRouting:        map[string][]int64{"gpt-6-astra": {16, 1}},
		}
		levels, _, _ := manifestFieldsOf(t, group)
		require.Empty(t, levels, "a disabled routing rule must not resolve the alias")
	})

	t.Run("routing rule for another alias does not leak", func(t *testing.T) {
		group := &Group{
			ID:                  2,
			Platform:            PlatformOpenAI,
			ModelRoutingEnabled: true,
			ModelRouting:        map[string][]int64{"gpt-5.6-sol": {1}},
		}
		levels, _, _ := manifestFieldsOf(t, group)
		require.Empty(t, levels, "unrelated routing rules must not resolve this alias")
	})
}

// Scenario: mixed groups prefer capability metadata synced for the routed account.

func TestBuildCodexModelsManifestForGroupUsesDeepSeekVisionCapabilities(t *testing.T) {
	t.Parallel()

	const visionModel = "deepseek-v4-flash-vision-exp"
	newAccount := func(id int64, platform, model string, modalities []string) Account {
		account := Account{
			ID: id, Platform: platform, Type: AccountTypeAPIKey,
			Credentials: map[string]any{"model_mapping": map[string]any{"vision-alias": model}},
		}
		if modalities != nil {
			account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{
				model: {ID: model, InputModalities: modalities},
			}})
		}
		return account
	}

	customResponses := newAccount(1, PlatformCommandCode, "deepseek-v4.1-flash", nil)
	customResponses.Credentials["api_base_urls"] = map[string]any{APIProtocolResponses: "https://example.test/v1"}

	tests := []struct {
		name       string
		platform   string
		accounts   []Account
		modalities []any
	}{
		{
			name: "native DeepSeek", platform: PlatformDeepseek,
			accounts:   []Account{newAccount(1, PlatformDeepseek, visionModel, nil)},
			modalities: []any{"text", "image"},
		},
		{
			name: "OpenAI-compatible DeepSeek", platform: PlatformOpenAI,
			accounts:   []Account{newAccount(1, PlatformOpenAI, visionModel, nil)},
			modalities: []any{"text", "image"},
		},
		{
			name: "Composite DeepSeek alias", platform: PlatformComposite,
			accounts:   []Account{newAccount(1, PlatformDeepseek, visionModel, nil)},
			modalities: []any{"text", "image"},
		},
		{
			name: "Command Code bare ID", platform: PlatformCommandCode,
			accounts:   []Account{newAccount(1, PlatformCommandCode, "deepseek-v4.1-flash", nil)},
			modalities: []any{"text", "image"},
		},
		{
			name: "Composite Command Code mapping", platform: PlatformComposite,
			accounts:   []Account{newAccount(1, PlatformCommandCode, "deepseek/deepseek-v4.1-flash", nil)},
			modalities: []any{"text", "image"},
		},
		{
			name: "Command Code with a custom Responses endpoint", platform: PlatformCommandCode,
			accounts:   []Account{customResponses},
			modalities: []any{"text"},
		},
		{
			name: "Command Code text-only override", platform: PlatformCommandCode,
			accounts:   []Account{newAccount(1, PlatformCommandCode, "deepseek/deepseek-v4.1-flash", []string{"text"})},
			modalities: []any{"text"},
		},
		{
			name: "Command Code unknown model", platform: PlatformCommandCode,
			accounts:   []Account{newAccount(1, PlatformCommandCode, "unknown-model", nil)},
			modalities: []any{"text"},
		},
		{
			name: "Command Code explicit vision metadata", platform: PlatformCommandCode,
			accounts:   []Account{newAccount(1, PlatformCommandCode, "other-model", []string{"text", "image"})},
			modalities: []any{"text", "image"},
		},
		{
			name: "text-only DeepSeek Flash", platform: PlatformDeepseek,
			accounts:   []Account{newAccount(1, PlatformDeepseek, "deepseek-v4-flash", nil)},
			modalities: []any{"text"},
		},
		{
			name: "explicit text-only metadata", platform: PlatformDeepseek,
			accounts:   []Account{newAccount(1, PlatformDeepseek, visionModel, []string{"text"})},
			modalities: []any{"text"},
		},
		{
			name: "mixed vision and text-only alias", platform: PlatformDeepseek,
			accounts: []Account{
				newAccount(1, PlatformDeepseek, visionModel, nil),
				newAccount(2, PlatformDeepseek, "deepseek-v4-flash", nil),
			},
			modalities: []any{"text"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			const groupID int64 = 790
			svc := &GatewayService{accountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]Account{
				groupID: tt.accounts,
			}}}
			body, err := svc.BuildCodexModelsManifestForGroup(context.Background(),
				&Group{ID: groupID, Platform: tt.platform}, "", []string{"vision-alias"})
			require.NoError(t, err)
			models := decodeCodexManifestModels(t, body)
			require.Len(t, models, 1)
			require.Equal(t, tt.modalities, models[0]["input_modalities"])
		})
	}
}

func TestBuildCodexModelsManifestForGroupUsesDeclaredImageInputModels(t *testing.T) {
	t.Parallel()

	const model = "deepseek-v4.1-flash"
	newAccount := func(id int64, declared []any, syncedModalities []string) Account {
		account := Account{
			ID: id, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
			Credentials: map[string]any{
				"base_url":      "http://vllm.internal:8000",
				"model_mapping": map[string]any{model: model},
			},
		}
		if declared != nil {
			account.Extra = map[string]any{ImageInputModelsExtraKey: declared}
		}
		if syncedModalities != nil {
			account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{
				model: {ID: model, InputModalities: syncedModalities},
			}})
		}
		return account
	}

	tests := []struct {
		name       string
		accounts   []Account
		modalities []any
	}{
		{
			name:       "undeclared self-hosted model",
			accounts:   []Account{newAccount(1, nil, nil)},
			modalities: []any{"text"},
		},
		{
			name:       "declared self-hosted model",
			accounts:   []Account{newAccount(1, []any{model}, nil)},
			modalities: []any{"text", "image"},
		},
		{
			name:       "declaration ignores case",
			accounts:   []Account{newAccount(1, []any{"DeepSeek-V4.1-Flash"}, nil)},
			modalities: []any{"text", "image"},
		},
		{
			name:       "declaration overrides synced text-only metadata",
			accounts:   []Account{newAccount(1, []any{model}, []string{"text"})},
			modalities: []any{"text", "image"},
		},
		{
			name:       "another model declared",
			accounts:   []Account{newAccount(1, []any{"qwen3-vl"}, nil)},
			modalities: []any{"text"},
		},
		{
			name:       "an undeclared account in the pool keeps text only",
			accounts:   []Account{newAccount(1, []any{model}, nil), newAccount(2, nil, nil)},
			modalities: []any{"text"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			const groupID int64 = 791
			svc := &GatewayService{accountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]Account{
				groupID: tt.accounts,
			}}}
			body, err := svc.BuildCodexModelsManifestForGroup(context.Background(),
				&Group{ID: groupID, Platform: PlatformOpenAI}, "", []string{model})
			require.NoError(t, err)
			models := decodeCodexManifestModels(t, body)
			require.Len(t, models, 1)
			require.Equal(t, tt.modalities, models[0]["input_modalities"])
		})
	}
}
