package handler

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

type catalogCountingRepo struct {
	service.AccountRepository
	calls map[int64]int
}

func (r *catalogCountingRepo) ListSchedulableByGroupID(_ context.Context, id int64) ([]service.Account, error) {
	r.calls[id]++
	if id == 1 {
		return []service.Account{
			{ID: 1, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
				Credentials:   map[string]any{"model_mapping": map[string]any{"gpt-4.1": "gpt-4.1"}},
				AccountGroups: []service.AccountGroup{{GroupID: id, Models: []string{"o3"}}}},
			{ID: 2, Platform: service.PlatformGrok},
			{ID: 3, Platform: service.PlatformOllamaCloud, Credentials: map[string]any{"model_mapping": map[string]any{"custom-model": "custom-model"}}},
		}, nil
	}
	if id == 2 {
		return []service.Account{{ID: 4, Platform: service.PlatformGemini}}, nil
	}
	return nil, nil
}

func TestGroupModelCatalogOneReadPerGroupPerRequest(t *testing.T) {
	repo := &catalogCountingRepo{calls: make(map[int64]int)}
	h := newGatewayModelsHandlerForTest(repo)
	composite := &service.Group{ID: 1, Platform: service.PlatformComposite}
	gemini := &service.Group{ID: 2, Platform: service.PlatformGemini}
	empty := &service.Group{ID: 3, Platform: service.PlatformAnthropic}
	bindings := []service.APIKeyGroupBinding{{Group: composite}, {Group: gemini}, {Group: empty}, {Group: composite}, {Group: gemini}, {Group: empty}}
	for i := 1; i <= 2; i++ {
		models, _ := h.apiKeyBindingsAvailableModels(t.Context(), bindings)
		require.Equal(t, map[int64]int{1: i, 2: i, 3: i}, repo.calls)
		require.Contains(t, models, "custom-model")
		require.Contains(t, models, defaultModelIDsForPlatform(service.PlatformGrok)[0])
		require.Contains(t, models, defaultModelIDsForPlatform(service.PlatformGemini)[0])
		require.NotContains(t, models, defaultModelIDsForPlatform(service.PlatformAnthropic)[0])
		require.NotContains(t, models, "gpt-4.1")
		require.NotContains(t, models, "gpt-5.5")
	}
}
