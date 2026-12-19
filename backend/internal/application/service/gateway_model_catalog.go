package service

import (
	"context"
	"sort"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

const modelsListCacheMaxEntries = 4096

func (s *GatewayService) storeModelsListCache(key string, value any) {
	s.catalogAdmission.Set(s.modelsListCache, modelsListCacheMaxEntries, key, value, s.modelsListCacheTTL)
}

// GroupModelCatalog derives every platform from the same schedulable accounts.
// Absent platforms have no accounts. A nil list allows defaults, while an
// explicitly empty OpenAI list must stay empty.
func (s *GatewayService) GroupModelCatalog(ctx context.Context, groupID *int64) (map[string][]string, error) {
	if s == nil || s.accountRepo == nil {
		return nil, nil
	}
	accounts, err := s.listModelCatalogAccounts(ctx, groupID)
	if err != nil {
		return nil, err
	}
	buckets := make(map[string][]Account)
	for i := range accounts {
		if platform := strings.TrimSpace(accounts[i].Platform); platform != "" {
			buckets[platform] = append(buckets[platform], accounts[i])
		}
	}
	catalog := make(map[string][]string, len(buckets))
	for platform, bucket := range buckets {
		catalog[platform] = deriveAvailableModels(bucket, groupID, platform)
	}
	return catalog, nil
}

func deriveAvailableModels(accounts []Account, groupID *int64, platform string) []string {
	// Collect unique models from all accounts
	modelSet := make(map[string]struct{})
	hasExplicitMapping := false
	hasSnapshot := false
	hasUnobservedOAuth := false

	for _, acc := range accounts {
		// A membership model list narrows what this account offers inside the group.
		var membership GroupModelAllowlist
		if groupID != nil {
			membership = acc.MembershipModelAllowlist(*groupID)
		}
		if acc.IsOAuth() && !acc.HasExplicitModelMapping() {
			if supportedModels, ok := acc.OAuthSupportedModels(); ok {
				hasSnapshot = true
				for _, model := range supportedModels {
					if membership.Allows(model) {
						modelSet[model] = struct{}{}
					}
				}
				continue
			}
			if !membership.Enabled {
				hasUnobservedOAuth = true
			}
		}
		if acc.IsOllamaCloud() && !acc.HasExplicitModelMapping() {
			for _, model := range acc.GetOllamaCloudOutboundModels() {
				hasExplicitMapping = true
				if membership.Allows(model) {
					modelSet[model] = struct{}{}
				}
			}
			continue
		}
		mapping := acc.GetModelMapping()
		if len(mapping) > 0 {
			hasExplicitMapping = true
			for model := range mapping {
				if membership.Allows(model) {
					modelSet[model] = struct{}{}
				}
			}
			// Wildcard mapping keys never match a concrete membership entry; list the
			// concrete entries the mapping does serve instead.
			for _, model := range membership.Models {
				if model = strings.TrimSpace(model); model != "" && !strings.Contains(model, "*") && acc.IsModelSupported(model) {
					modelSet[model] = struct{}{}
				}
			}
			continue
		}
		// Without its own list the account serves anything; the membership list is then
		// the whole offer, minus wildcard patterns that name no concrete model.
		if membership.Enabled {
			hasExplicitMapping = true
			for _, model := range membership.Models {
				if model = strings.TrimSpace(model); model != "" && !strings.Contains(model, "*") {
					modelSet[model] = struct{}{}
				}
			}
		}
	}

	// If no account has a mapping/snapshot, return nil (use the historical
	// default catalog). When a snapshot exists alongside an unobserved OAuth
	// account, only trust it if every unrestricted OAuth account was observed;
	// an explicit administrator mapping remains authoritative and is safe to
	// expose even while another unrestricted account is waiting for its first
	// probe.
	if !hasExplicitMapping && (!hasSnapshot || hasUnobservedOAuth) {
		if platform == PlatformOpenAI {
			defaults := openai.DefaultModelIDs()
			filtered := filterRetiredOpenAIModelIDs(accounts, defaults)
			if len(filtered) != len(defaults) {
				return filtered
			}
		}
		return nil
	}

	// Convert to slice
	models := make([]string, 0, len(modelSet))
	for model := range modelSet {
		models = append(models, model)
	}
	sort.Strings(models)
	if platform == PlatformOpenAI {
		models = filterRetiredOpenAIModelIDs(accounts, models)
	}
	return models
}
