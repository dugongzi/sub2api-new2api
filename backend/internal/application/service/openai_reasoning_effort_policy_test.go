package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestNormalizeMaxReasoningEffort(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "separator", in: "x-high", want: "xhigh"},
		{name: "max is distinct", in: "max", want: "max"},
		{name: "none is unsupported", in: "none", want: ""},
		{name: "invalid", in: "banana", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, NormalizeMaxReasoningEffort(tt.in))
		})
	}
}

func TestNormalizeReasoningEffortMappings(t *testing.T) {
	t.Run("canonicalizes fixed OpenAI values", func(t *testing.T) {
		for _, platform := range []string{PlatformOpenAI, PlatformComposite} {
			got, err := NormalizeReasoningEffortMappings(platform, []ReasoningEffortMapping{
				{From: " MAX ", To: " x-high "},
				{From: "minimal", To: "high"},
			})
			require.NoError(t, err)
			require.Equal(t, []ReasoningEffortMapping{
				{From: "max", To: "xhigh"},
				{From: "minimal", To: "high"},
			}, got)
		}
	})

	t.Run("rejects empty values", func(t *testing.T) {
		_, err := NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{From: "max"}})
		require.ErrorContains(t, err, "empty or unknown")
	})

	t.Run("rejects duplicate sources case insensitively", func(t *testing.T) {
		_, err := NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{
			{From: "max", To: "xhigh"},
			{From: " MAX ", To: "high"},
		})
		require.ErrorContains(t, err, "duplicate")
	})

	t.Run("rejects mappings for unsupported platforms", func(t *testing.T) {
		for _, platform := range []string{PlatformGemini, PlatformAntigravity, PlatformGrok} {
			_, err := NormalizeReasoningEffortMappings(platform, []ReasoningEffortMapping{{From: "low", To: "high"}})
			require.ErrorContains(t, err, "only supported for platforms")
		}
		got, err := NormalizeReasoningEffortMappings(PlatformAnthropic, []ReasoningEffortMapping{{From: "low", To: "high"}})
		require.NoError(t, err)
		require.Equal(t, []ReasoningEffortMapping{{From: "low", To: "high"}}, got)

		got, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{From: "none", To: "low"}})
		require.NoError(t, err)
		require.Equal(t, []ReasoningEffortMapping{{From: "none", To: "low"}}, got)

		_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{From: "ultra", To: "high"}})
		require.ErrorContains(t, err, "empty or unknown")
	})
}

func TestReasoningEffortMappingNoneSourceApplies(t *testing.T) {
	body, changed, err := ApplyReasoningEffortPolicy(
		[]byte(`{"reasoning_effort":"none"}`),
		"",
		[]ReasoningEffortMapping{{From: "none", To: "low"}},
		"",
	)
	require.NoError(t, err)
	require.True(t, changed)
	require.JSONEq(t, `{"reasoning_effort":"low"}`, string(body))
}

// W backend/internal/service/openai_reasoning_effort_policy_test.go:142-202.
func TestNormalizeReasoningEffortModelScopes(t *testing.T) {
	got, err := NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{
		{From: " MAX ", To: " low ", MatchType: " PREFIX ", Model: " gpt-5 "},
		{From: "max", To: "medium", MatchType: "exact", Model: "GPT-5.4"},
		{From: "max", To: "high", MatchType: "suffix", Model: "mini"},
		{From: "high", To: "low", MatchType: "prefix"},
	})
	require.NoError(t, err)
	require.Equal(t, []ReasoningEffortMapping{
		{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt-5"},
		{From: "max", To: "medium", MatchType: domain.ReasoningEffortMatchExact, Model: "GPT-5.4"},
		{From: "max", To: "high", MatchType: domain.ReasoningEffortMatchSuffix, Model: "mini"},
		{From: "high", To: "low"},
	}, got)

	_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{
		{From: "max", To: "low", MatchType: "prefix", Model: "gpt"},
		{From: "MAX", To: "high", MatchType: "PREFIX", Model: " GPT "},
	})
	require.ErrorContains(t, err, "duplicate")
	_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{
		From: "max", To: "low", MatchType: "wildcard", Model: "gpt",
	}})
	require.ErrorContains(t, err, "invalid match_type")
	_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{
		From: "max", To: "low", MatchType: "exact", Model: strings.Repeat("x", maxReasoningEffortModelLen+1),
	}})
	require.ErrorContains(t, err, "model cannot exceed")
}

// W backend/internal/service/openai_reasoning_effort_policy_test.go:360-493.
func TestApplyReasoningEffortPolicyModelScopes(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		mappings []ReasoningEffortMapping
		want     string
		changed  bool
	}{
		{
			name:     "exact model match is case insensitive",
			body:     `{"model":"GPT-5.4","reasoning_effort":"MAX"}`,
			mappings: []ReasoningEffortMapping{{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchExact, Model: "gpt-5.4"}},
			want:     "low", changed: true,
		},
		{
			name:     "exact scope does not match another model",
			body:     `{"model":"gpt-5.5","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchExact, Model: "gpt-5.4"}},
			want:     "max",
		},
		{
			name:     "prefix scope applies",
			body:     `{"model":"gpt-5.4-codex","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt-5"}},
			want:     "low", changed: true,
		},
		{
			name:     "suffix scope applies",
			body:     `{"model":"gpt-5.4-mini","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchSuffix, Model: "mini"}},
			want:     "low", changed: true,
		},
		{
			name: "exact wins over prefix and suffix",
			body: `{"model":"gpt-5.4-mini","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{
				{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchSuffix, Model: "mini"},
				{From: "max", To: "high", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt-5"},
				{From: "max", To: "medium", MatchType: domain.ReasoningEffortMatchExact, Model: "gpt-5.4-mini"},
			},
			want: "medium", changed: true,
		},
		{
			name: "longer prefix wins",
			body: `{"model":"gpt-5.4","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{
				{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt"},
				{From: "max", To: "high", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt-5"},
			},
			want: "high", changed: true,
		},
		{
			name: "global scope is fallback when scoped models miss",
			body: `{"model":"o3","reasoning_effort":"max"}`,
			mappings: []ReasoningEffortMapping{
				{From: "max", To: "low", MatchType: domain.ReasoningEffortMatchPrefix, Model: "gpt"},
				{From: "max", To: "medium"},
			},
			want: "medium", changed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed, err := ApplyReasoningEffortPolicy([]byte(tt.body), "", tt.mappings, "")
			require.NoError(t, err)
			require.Equal(t, tt.changed, changed)
			require.Equal(t, tt.want, gjson.GetBytes(got, "reasoning_effort").String())
		})
	}
}

func TestNormalizeMaxReasoningEffortForPlatform(t *testing.T) {
	value, err := normalizeMaxReasoningEffortForPlatform(PlatformOpenAI, "max")
	require.NoError(t, err)
	require.Equal(t, "max", value)
	value, err = normalizeMaxReasoningEffortForPlatform(PlatformComposite, "max")
	require.NoError(t, err)
	require.Equal(t, "max", value)

	for _, platform := range []string{PlatformGemini, PlatformAntigravity, PlatformGrok} {
		_, err = normalizeMaxReasoningEffortForPlatform(platform, "low")
		require.ErrorContains(t, err, "only supported for platforms")
	}
	value, err = normalizeMaxReasoningEffortForPlatform(PlatformAnthropic, "xhigh")
	require.NoError(t, err)
	require.Equal(t, "xhigh", value)

	_, err = normalizeMaxReasoningEffortForPlatform(PlatformOpenAI, "none")
	require.ErrorContains(t, err, "not supported")
}

func TestOpenAIReasoningEffortPolicyContext(t *testing.T) {
	body := []byte(`{"reasoning":{"effort":"max"}}`)

	unbound, changed, err := ApplyOpenAIReasoningEffortPolicyFromContext(context.Background(), body)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, body, unbound)

	mappings := []ReasoningEffortMapping{{From: "max", To: "xhigh"}}
	ctx := WithOpenAIReasoningEffortPolicy(context.Background(), "medium", mappings, "")
	mappings[0].To = "low"
	got, changed, err := ApplyOpenAIReasoningEffortPolicyFromContext(ctx, body)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "medium", gjson.GetBytes(got, "reasoning.effort").String())

	denyCtx := WithOpenAIReasoningEffortPolicy(context.Background(), "medium", nil, ReasoningEffortOverLimitDeny)
	_, _, err = ApplyOpenAIReasoningEffortPolicyFromContext(denyCtx, body)
	require.Error(t, err)
	var overLimit *ReasoningEffortOverLimitError
	require.ErrorAs(t, err, &overLimit)
	require.Equal(t, "max", overLimit.Requested)
	require.Equal(t, "medium", overLimit.Max)
}

func TestNormalizeMaxReasoningEffortOverLimit(t *testing.T) {
	require.Equal(t, ReasoningEffortOverLimitDowngrade, NormalizeMaxReasoningEffortOverLimit(""))
	require.Equal(t, ReasoningEffortOverLimitDowngrade, NormalizeMaxReasoningEffortOverLimit(" downgrade "))
	require.Equal(t, ReasoningEffortOverLimitDeny, NormalizeMaxReasoningEffortOverLimit("DENY"))
	require.Empty(t, NormalizeMaxReasoningEffortOverLimit("block"))
}

func TestNormalizeMaxReasoningEffortOverLimitForPlatform(t *testing.T) {
	value, err := normalizeMaxReasoningEffortOverLimitForPlatform(PlatformOpenAI, "")
	require.NoError(t, err)
	require.Equal(t, ReasoningEffortOverLimitDowngrade, value)

	value, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformComposite, "deny")
	require.NoError(t, err)
	require.Equal(t, ReasoningEffortOverLimitDeny, value)

	value, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformAnthropic, "deny")
	require.NoError(t, err)
	require.Equal(t, ReasoningEffortOverLimitDeny, value)

	value, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformGemini, "")
	require.NoError(t, err)
	require.Equal(t, ReasoningEffortOverLimitDowngrade, value)

	_, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformGemini, "deny")
	require.ErrorContains(t, err, "only supported for platforms")

	_, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformOpenAI, "block")
	require.ErrorContains(t, err, "not supported")
}

func TestNormalizeReasoningEffortMappingsAllowsDenyTarget(t *testing.T) {
	for _, platform := range []string{PlatformOpenAI, PlatformComposite, PlatformAnthropic} {
		got, err := NormalizeReasoningEffortMappings(platform, []ReasoningEffortMapping{{From: " XHIGH ", To: " DENY "}})
		require.NoError(t, err)
		require.Equal(t, []ReasoningEffortMapping{{From: "xhigh", To: ReasoningEffortMappingDeny}}, got)
	}
	_, err := NormalizeReasoningEffortMappings(PlatformGemini, []ReasoningEffortMapping{{From: "high", To: "deny"}})
	require.Error(t, err)
	_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{From: "deny", To: "low"}})
	require.Error(t, err)
}

func TestSanitizeGroupReasoningEffortPolicyOverLimit(t *testing.T) {
	group := &Group{Platform: PlatformOpenAI, MaxReasoningEffort: "medium", MaxReasoningEffortOverLimit: "DENY"}
	sanitizeGroupReasoningEffortPolicy(group)
	require.Equal(t, ReasoningEffortOverLimitDeny, group.MaxReasoningEffortOverLimit)

	group = &Group{Platform: PlatformOpenAI, MaxReasoningEffortOverLimit: "block"}
	sanitizeGroupReasoningEffortPolicy(group)
	require.Equal(t, ReasoningEffortOverLimitDowngrade, group.MaxReasoningEffortOverLimit)

	group = &Group{Platform: PlatformGemini, MaxReasoningEffortOverLimit: "deny"}
	sanitizeGroupReasoningEffortPolicy(group)
	require.Equal(t, ReasoningEffortOverLimitDowngrade, group.MaxReasoningEffortOverLimit)
}

func TestWithOpenAIReasoningEffortPolicyForMessages(t *testing.T) {
	explicit := []byte(`{"output_config":{"effort":"max"}}`)
	ctx := WithOpenAIReasoningEffortPolicyForMessages(context.Background(), explicit, "medium", nil, ReasoningEffortOverLimitDeny)
	_, _, err := ApplyOpenAIReasoningEffortPolicyFromContext(ctx, []byte(`{"reasoning":{"effort":"max"}}`))
	require.True(t, IsReasoningEffortPolicyDenied(err))

	omitted := []byte(`{"model":"claude"}`)
	ctx = WithOpenAIReasoningEffortPolicyForMessages(context.Background(), omitted, "medium", []ReasoningEffortMapping{{From: "high", To: "low"}}, ReasoningEffortOverLimitDeny)
	got, changed, err := ApplyOpenAIReasoningEffortPolicyFromContext(ctx, []byte(`{"reasoning":{"effort":"high"}}`))
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, "high", gjson.GetBytes(got, "reasoning.effort").String())
}

func TestReasoningEffortMappingDeniedError(t *testing.T) {
	t.Parallel()

	err := &ReasoningEffortMappingDeniedError{Requested: "xhigh"}
	require.Equal(t, `reasoning effort "xhigh" is denied by this group's mapping policy`, err.Error())
	require.True(t, IsReasoningEffortPolicyDenied(err))
	require.True(t, IsReasoningEffortPolicyDenied(&ReasoningEffortOverLimitError{Requested: "max", Max: "low"}))
	require.Equal(t, `reasoning effort "max" exceeds this group's limit of "low"`, (&ReasoningEffortOverLimitError{Requested: "max", Max: "low"}).Error())
	require.False(t, IsReasoningEffortPolicyDenied(nil))
	require.False(t, IsReasoningEffortPolicyDenied(context.Canceled))
}

func TestApplyOpenAIReasoningEffortPolicy(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		max      string
		mappings []ReasoningEffortMapping
		path     string
		want     string
		changed  bool

		overLimit   string
		deny        bool
		mappingDeny bool
	}{
		{name: "nested caps high", body: `{"reasoning":{"effort":"xhigh"}}`, max: "medium", path: "reasoning.effort", want: "medium", changed: true},
		{name: "flat caps high", body: `{"reasoning_effort":"high"}`, max: "low", path: "reasoning_effort", want: "low", changed: true},
		{name: "does not raise omitted", body: `{"model":"gpt-5"}`, max: "low", path: "reasoning_effort", want: "", changed: false},
		{name: "keeps lower value", body: `{"reasoning_effort":"low"}`, max: "high", path: "reasoning_effort", want: "low", changed: false},
		{name: "normalizes request alias", body: `{"reasoning_effort":"x-high"}`, max: "xhigh", path: "reasoning_effort", want: "xhigh", changed: true},
		{name: "caps max below its distinct rank", body: `{"reasoning_effort":"max"}`, max: "xhigh", path: "reasoning_effort", want: "xhigh", changed: true},
		{name: "keeps xhigh below max", body: `{"reasoning_effort":"xhigh"}`, max: "max", path: "reasoning_effort", want: "xhigh", changed: false},
		{name: "ignores stale none ceiling", body: `{"reasoning_effort":"high"}`, max: "none", path: "reasoning_effort", want: "high", changed: false},
		{name: "caps both shapes", body: `{"reasoning":{"effort":"high"},"reasoning_effort":"xhigh"}`, max: "low", path: "reasoning.effort", want: "low", changed: true},
		{name: "maps before cap", body: `{"reasoning":{"effort":"MAX"}}`, max: "medium", mappings: []ReasoningEffortMapping{{From: "max", To: "xhigh"}}, path: "reasoning.effort", want: "medium", changed: true},
		{name: "does not chain mappings", body: `{"reasoning_effort":"max"}`, mappings: []ReasoningEffortMapping{{From: "max", To: "xhigh"}, {From: "xhigh", To: "low"}}, path: "reasoning_effort", want: "xhigh", changed: true},
		{name: "keeps unknown without mapping", body: `{"reasoning_effort":"future"}`, max: "low", path: "reasoning_effort", want: "future", changed: false},
		{name: "keeps non string value", body: `{"reasoning_effort":{"level":"high"}}`, max: "low", path: "reasoning_effort.level", want: "high", changed: false},
		{name: "deny rejects over ceiling", body: `{"reasoning_effort":"high"}`, max: "low", overLimit: ReasoningEffortOverLimitDeny, path: "reasoning_effort", want: "high", deny: true},
		{name: "deny keeps value at ceiling", body: `{"reasoning_effort":"low"}`, max: "low", overLimit: ReasoningEffortOverLimitDeny, path: "reasoning_effort", want: "low"},
		{name: "deny after mapping still over ceiling", body: `{"reasoning":{"effort":"max"}}`, max: "medium", overLimit: ReasoningEffortOverLimitDeny, mappings: []ReasoningEffortMapping{{From: "max", To: "xhigh"}}, path: "reasoning.effort", want: "max", deny: true},
		{name: "deny allows mapping under ceiling", body: `{"reasoning":{"effort":"max"}}`, max: "medium", overLimit: ReasoningEffortOverLimitDeny, mappings: []ReasoningEffortMapping{{From: "max", To: "low"}}, path: "reasoning.effort", want: "low", changed: true},
		{name: "deny ignored without ceiling", body: `{"reasoning_effort":"high"}`, overLimit: ReasoningEffortOverLimitDeny, path: "reasoning_effort", want: "high"},
		{name: "mapping deny rejects matching nested effort", body: `{"reasoning":{"effort":"xhigh"}}`, mappings: []ReasoningEffortMapping{{From: "xhigh", To: ReasoningEffortMappingDeny}}, path: "reasoning.effort", want: "xhigh", mappingDeny: true},
		{name: "mapping deny rejects matching flat effort", body: `{"reasoning_effort":"X-HIGH"}`, mappings: []ReasoningEffortMapping{{From: "xhigh", To: " DENY "}}, path: "reasoning_effort", want: "X-HIGH", mappingDeny: true},
		{name: "mapping deny rejects output config", body: `{"output_config":{"effort":"max"}}`, mappings: []ReasoningEffortMapping{{From: "max", To: ReasoningEffortMappingDeny}}, path: "output_config.effort", want: "max", mappingDeny: true},
		{name: "mapping deny leaves other efforts unchanged", body: `{"reasoning_effort":"high"}`, mappings: []ReasoningEffortMapping{{From: "xhigh", To: ReasoningEffortMappingDeny}}, path: "reasoning_effort", want: "high"},
		{name: "mapping deny takes precedence over ceiling rewrite", body: `{"reasoning":{"effort":"xhigh"}}`, max: "medium", mappings: []ReasoningEffortMapping{{From: "xhigh", To: ReasoningEffortMappingDeny}}, path: "reasoning.effort", want: "xhigh", mappingDeny: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed, err := ApplyOpenAIReasoningEffortPolicy([]byte(tt.body), tt.max, tt.mappings, tt.overLimit)
			if tt.deny {
				var overLimit *ReasoningEffortOverLimitError
				require.ErrorAs(t, err, &overLimit)
				require.True(t, IsReasoningEffortPolicyDenied(err))
				require.False(t, changed)
				require.Equal(t, tt.body, string(got))
				return
			}
			if tt.mappingDeny {
				var mappingDenied *ReasoningEffortMappingDeniedError
				require.ErrorAs(t, err, &mappingDenied)
				require.True(t, IsReasoningEffortPolicyDenied(err))
				require.Equal(t, NormalizeMaxReasoningEffort(tt.want), mappingDenied.Requested)
				require.False(t, changed)
				require.Equal(t, tt.body, string(got))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.changed, changed)
			if tt.path != "" {
				require.Equal(t, tt.want, gjson.GetBytes(got, tt.path).String())
			}
		})
	}
}

var (
	reasoningEffortPolicyBenchmarkBody    []byte
	reasoningEffortPolicyBenchmarkChanged bool
)

func BenchmarkApplyOpenAIReasoningEffortPolicy(b *testing.B) {
	body := []byte(`{"model":"gpt-5.6","input":"hello"}`)
	b.Run("disabled", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			reasoningEffortPolicyBenchmarkBody, reasoningEffortPolicyBenchmarkChanged, _ = ApplyOpenAIReasoningEffortPolicy(body, "", nil, "")
		}
	})
	b.Run("enabled_without_request_field", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			reasoningEffortPolicyBenchmarkBody, reasoningEffortPolicyBenchmarkChanged, _ = ApplyOpenAIReasoningEffortPolicy(body, "medium", nil, "")
		}
	})
	b.Run("enabled_with_cap", func(b *testing.B) {
		bodyWithEffort := []byte(`{"model":"gpt-5.6","reasoning":{"effort":"xhigh"}}`)
		b.ReportAllocs()
		for range b.N {
			reasoningEffortPolicyBenchmarkBody, reasoningEffortPolicyBenchmarkChanged, _ = ApplyOpenAIReasoningEffortPolicy(bodyWithEffort, "medium", nil, "")
		}
	})
}

func TestForwardedReasoningEffortFromConfigurationUpdates(t *testing.T) {
	const astra = "gpt-6.3-astra"
	for _, tc := range []struct{ name, model, input, want string }{
		{"latest known effort", astra, `[{"type":"configuration_update","reasoning":{"effort":"high"}},{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration_update","reasoning":{"effort":"unknown"}}]`, "max"},
		{"back to xhigh", astra, `[{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration\u005fupdate","reasoning":{"effort":"xhigh"}},{"type":"configuration_update","text":{"verbosity":"low"}}]`, "xhigh"},
		{"legacy max", "gpt-5.5", `[{"type":"configuration_update","reasoning":{"effort":"max"}}]`, "xhigh"},
		{"persistent has no fixed effort", astra, `[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]`, ""},
		{"ignore nested update", astra, `[{"role":"user","content":[{"type":"configuration_update","reasoning":{"effort":"max"}}]}]`, "low"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":%q,"reasoning":{"effort":"low"},"input":%s}`, tc.model, tc.input))
			var parsed map[string]any
			require.NoError(t, json.Unmarshal(body, &parsed))
			for _, got := range []*string{
				extractOpenAIReasoningEffortFromView(newOpenAIRequestView(body), tc.model),
				extractOpenAIReasoningEffortFromBody(body, tc.model),
				extractOpenAIReasoningEffort(parsed, tc.model),
			} {
				if tc.want == "" {
					require.Nil(t, got)
				} else {
					require.NotNil(t, got)
					require.Equal(t, tc.want, *got)
				}
			}
		})
	}
}

func TestReasoningEffortPolicyCapsAnthropicOutputConfigEffort(t *testing.T) {
	body := []byte(`{"model":"claude-fable-5-1","output_config":{"effort":"max"}}`)
	got, changed, err := ApplyOpenAIReasoningEffortPolicy(body, "high", nil, "")
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "high", gjson.GetBytes(got, "output_config.effort").String())

	_, _, err = ApplyOpenAIReasoningEffortPolicy(body, "high", nil, ReasoningEffortOverLimitDeny)
	require.Error(t, err)

	untouched := []byte(`{"model":"claude-fable-5-1","thinking":{"type":"enabled","budget_tokens":2048}}`)
	got, changed, err = ApplyOpenAIReasoningEffortPolicy(untouched, "low", nil, "")
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, untouched, got)
}
