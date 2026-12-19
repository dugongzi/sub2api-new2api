package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

// BuildLocalCodexModelsFallbackManifest builds a Codex models manifest from
// the group's schedulable OpenAI accounts when no upstream can serve /models.
// Candidates follow the /v1/models catalog: explicit model_mapping keys, OAuth
// capability snapshots, and the default catalog for unrestricted accounts. An
// enabled group allowlist then narrows the list with the same listing filter.
//
// configured=false with a nil error means the local list is empty; callers must
// keep the original upstream error instead of returning an empty manifest.
func (s *OpenAIGatewayService) BuildLocalCodexModelsFallbackManifest(
	ctx context.Context,
	group *Group,
	ifNoneMatch string,
) (*OpenAIModelsResponse, bool, error) {
	if group == nil || group.Platform != PlatformOpenAI {
		return nil, false, nil
	}
	var visible, catalog []Account
	if s != nil && s.accountRepo != nil {
		var err error
		visible, catalog, err = loadCodexGroupCatalogAccounts(ctx, s.accountRepo, group.ID)
		if err != nil {
			return nil, false, fmt.Errorf("load local Codex models accounts: %w", err)
		}
	}
	modelIDs := localCodexFallbackModelIDs(group, visible)
	if len(modelIDs) == 0 {
		return nil, false, nil
	}
	body, err := buildCodexModelsManifestForAccounts(
		PlatformOpenAI,
		modelIDs,
		catalog,
		group,
		nil,
		true,
	)
	if err != nil {
		return nil, false, fmt.Errorf("build local Codex models manifest: %w", err)
	}
	// The builder drops models that a Codex manifest cannot advertise (for
	// example dedicated image-generation models). An empty result must not
	// replace the upstream error with an empty 200 response.
	if CodexModelsManifestIsEmpty(body) {
		return nil, false, nil
	}
	manifest := &OpenAIModelsResponse{
		Body: body,
		ETag: codexModelsManifestBodyETag(body),
	}
	if codexModelsManifestETagMatches(ifNoneMatch, manifest.ETag) {
		manifest.Body = nil
		manifest.NotModified = true
	}
	return manifest, true, nil
}

func localCodexFallbackModelIDs(group *Group, accounts []Account) []string {
	seen := make(map[string]struct{})
	candidates := make([]string, 0)
	// Wildcard mapping keys stay candidates only under an enabled allowlist:
	// FilterForListing expands them to the concrete allowlist entries they cover.
	keepWildcards := group != nil && group.ModelAllowlistEnabled()
	add := func(model string) {
		model = strings.TrimSpace(model)
		if model == "" || (!keepWildcards && strings.Contains(model, "*")) {
			return
		}
		key := strings.ToLower(model)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		candidates = append(candidates, model)
	}
	unrestricted := false
	for i := range accounts {
		account := &accounts[i]
		if account.Platform != PlatformOpenAI {
			continue
		}
		if account.IsOpenAIPassthroughEnabled() && !account.IsOpenAIPassthroughModelFilterEnabled() {
			unrestricted = true
			continue
		}
		if mapping := account.GetModelMapping(); len(mapping) > 0 {
			keys := make([]string, 0, len(mapping))
			for model := range mapping {
				keys = append(keys, model)
			}
			sort.Strings(keys)
			for _, model := range keys {
				add(model)
			}
			continue
		}
		if account.IsOAuth() {
			if supported, ok := account.OAuthSupportedModels(); ok {
				for _, model := range supported {
					add(model)
				}
				continue
			}
		}
		unrestricted = true
	}
	if unrestricted {
		for _, model := range openai.DefaultModelIDs() {
			add(model)
		}
	}
	if group != nil && group.ModelAllowlistEnabled() {
		candidates = group.ModelAllowlist.FilterForListing(candidates)
	}
	filtered := make([]string, 0, len(candidates))
	for _, model := range filterRetiredOpenAIModelIDs(accounts, candidates) {
		if strings.Contains(model, "*") || IsGPTImageGenerationModel(model) {
			continue
		}
		filtered = append(filtered, model)
	}
	return filtered
}

// CodexModelsManifestIsEmpty reports whether a validated Codex manifest
// advertises no models. A body that cannot be decoded is never treated as
// empty so an unexpected upstream shape keeps its existing response path.
func CodexModelsManifestIsEmpty(body []byte) bool {
	var envelope struct {
		Models []json.RawMessage `json:"models"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return false
	}
	return len(envelope.Models) == 0
}
