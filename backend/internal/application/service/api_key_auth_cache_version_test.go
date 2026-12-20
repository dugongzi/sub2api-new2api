package service

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyService_RejectsV10AuthSnapshotWithoutModelsListConfig(t *testing.T) {
	groupID := int64(9)
	svc := &APIKeyService{}

	apiKey, ok, err := svc.applyAuthCacheEntry("k-legacy-models-list", &APIKeyAuthCacheEntry{
		Snapshot: &APIKeyAuthSnapshot{
			Version:  10,
			APIKeyID: 1,
			UserID:   2,
			GroupID:  &groupID,
			Status:   StatusActive,
			User: APIKeyAuthUserSnapshot{
				ID:          2,
				Status:      StatusActive,
				Role:        RoleUser,
				Balance:     10,
				Concurrency: 3,
			},
			Group: &APIKeyAuthGroupSnapshot{
				ID:               groupID,
				Name:             "openai",
				Platform:         PlatformOpenAI,
				Status:           StatusActive,
				SubscriptionType: SubscriptionTypeStandard,
				RateMultiplier:   1,
			},
		},
	})

	if err != nil {
		t.Fatalf("expected stale snapshot to be ignored without error, got %v", err)
	}
	if ok {
		t.Fatalf("expected v10 auth snapshot to be rejected after models_list_config was added")
	}
	if apiKey != nil {
		t.Fatalf("expected no API key from stale snapshot, got %#v", apiKey)
	}
}

func TestAPIKeyService_RejectsV17AuthSnapshotWithoutReasoningEffortPolicy(t *testing.T) {
	svc := &APIKeyService{}

	apiKey, ok, err := svc.applyAuthCacheEntry("k-legacy-reasoning-mappings", &APIKeyAuthCacheEntry{
		Snapshot: &APIKeyAuthSnapshot{Version: 17},
	})

	if err != nil {
		t.Fatalf("expected stale snapshot to be ignored without error, got %v", err)
	}
	if ok {
		t.Fatal("expected v17 auth snapshot to be rejected after reasoning effort policy was added")
	}
	if apiKey != nil {
		t.Fatalf("expected no API key from stale snapshot, got %#v", apiKey)
	}
}

func TestAPIKeyService_RejectsV32AuthSnapshotWithoutPublicGroupRestriction(t *testing.T) {
	svc := &APIKeyService{}

	apiKey, ok, err := svc.applyAuthCacheEntry("k-legacy-public-groups", &APIKeyAuthCacheEntry{
		Snapshot: &APIKeyAuthSnapshot{Version: 32},
	})

	require.NoError(t, err)
	require.False(t, ok)
	require.Nil(t, apiKey)
}

func TestAPIKeyService_RoundTripsRestrictPublicGroupsInAuthSnapshot(t *testing.T) {
	const (
		allowedPublicGroupID int64 = 41
		deniedPublicGroupID  int64 = 42
	)
	schemeID := int64(7)
	user := &User{
		ID:                   20,
		Status:               StatusActive,
		RestrictPublicGroups: true,
		AllowedGroups:        []int64{allowedPublicGroupID},
	}
	key := &APIKey{
		ID: 10, UserID: user.ID, RoutingSchemeID: &schemeID, User: user,
		GroupBindings: []APIKeyGroupBinding{
			{
				APIKeyGroupBinding:      domain.APIKeyGroupBinding{GroupID: allowedPublicGroupID},
				EffectiveRateMultiplier: 1,
				Group:                   &Group{ID: allowedPublicGroupID, Status: StatusActive},
			},
			{
				APIKeyGroupBinding:      domain.APIKeyGroupBinding{GroupID: deniedPublicGroupID},
				EffectiveRateMultiplier: 1,
				Group:                   &Group{ID: deniedPublicGroupID, Status: StatusActive},
			},
		},
	}

	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	cacheEntry := &APIKeyAuthCacheEntry{Snapshot: snapshot}
	wire, err := json.Marshal(cacheEntry)
	require.NoError(t, err)
	var restoredEntry APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(wire, &restoredEntry))

	restored, hit, err := svc.applyAuthCacheEntry("sk-test", &restoredEntry)
	require.NoError(t, err)
	require.True(t, hit)
	require.Equal(t, apiKeyAuthSnapshotVersion, restoredEntry.Snapshot.Version)
	require.True(t, restored.User.RestrictPublicGroups)
	require.False(t, restored.User.CanBindGroup(deniedPublicGroupID, false))
	require.True(t, restored.User.CanBindGroup(allowedPublicGroupID, false))
	require.NotNil(t, restored.RoutingSchemeID)
	require.Equal(t, schemeID, *restored.RoutingSchemeID)

	candidates := EligibleAPIKeyGroupBindings(restored)
	require.Len(t, candidates, 1)
	require.Equal(t, allowedPublicGroupID, candidates[0].GroupID)
}

func TestAPIKeyService_RejectsV33AuthSnapshotWithoutGroupMediaPricing(t *testing.T) {
	svc := &APIKeyService{}

	apiKey, ok, err := svc.applyAuthCacheEntry("k-legacy-group-media-pricing", &APIKeyAuthCacheEntry{
		Snapshot: &APIKeyAuthSnapshot{Version: 33},
	})

	require.NoError(t, err)
	require.False(t, ok)
	require.Nil(t, apiKey)
}

func TestAPIKeyService_RejectsV18AuthSnapshotWithoutRequestSchedulingTier(t *testing.T) {
	svc := &APIKeyService{}

	apiKey, ok, err := svc.applyAuthCacheEntry("k-legacy-scheduling-tier", &APIKeyAuthCacheEntry{
		Snapshot: &APIKeyAuthSnapshot{Version: 18},
	})

	if err != nil {
		t.Fatalf("expected stale snapshot to be ignored without error, got %v", err)
	}
	if ok {
		t.Fatal("expected v18 auth snapshot to be rejected after request scheduling tier was added")
	}
	if apiKey != nil {
		t.Fatalf("expected no API key from stale snapshot, got %#v", apiKey)
	}
}

func TestAPIKeyService_RoundTripsRequestSchedulingTierInAuthSnapshot(t *testing.T) {
	svc := &APIKeyService{}
	key := &APIKey{
		ID:     10,
		UserID: 20,
		User: &User{
			ID:             20,
			Status:         StatusActive,
			SchedulingTier: RequestSchedulingTierLow,
		},
	}

	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	if snapshot == nil || snapshot.User.SchedulingTier != RequestSchedulingTierLow {
		t.Fatalf("expected low tier in snapshot, got %#v", snapshot)
	}
	roundTripped := svc.snapshotToAPIKey("sk-test", snapshot)
	if roundTripped == nil || roundTripped.User == nil || roundTripped.User.SchedulingTier != RequestSchedulingTierLow {
		t.Fatalf("expected low tier after snapshot materialization, got %#v", roundTripped)
	}
}

func TestAPIKeyService_RoundTripsOrderedGroupBindingsInAuthSnapshot(t *testing.T) {
	groupID := int64(41)
	ceiling := 1.2
	first := &Group{ID: groupID, Name: "first", Platform: PlatformOpenAI, Status: StatusActive, RateMultiplier: 1, RequirePrivacySet: true}
	second := &Group{ID: 42, Name: "second", Platform: PlatformOpenAI, Status: StatusActive, RateMultiplier: 0.8, RequirePrivacySet: true}
	key := &APIKey{
		ID:      10,
		UserID:  20,
		GroupID: &groupID,
		Group:   first,
		User:    &User{ID: 20, Status: StatusActive},
		GroupBindings: []APIKeyGroupBinding{
			{
				APIKeyGroupBinding:      domain.APIKeyGroupBinding{GroupID: groupID, MaxRateMultiplier: &ceiling},
				Group:                   first,
				EffectiveRateMultiplier: 1.1,
			},
			{
				APIKeyGroupBinding:      domain.APIKeyGroupBinding{GroupID: second.ID},
				Group:                   second,
				EffectiveRateMultiplier: 0.7,
			},
		},
	}

	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	require.Len(t, snapshot.GroupBindings, 2)
	require.Equal(t, []int64{41, 42}, []int64{snapshot.GroupBindings[0].GroupID, snapshot.GroupBindings[1].GroupID})

	roundTripped := svc.snapshotToAPIKey("sk-test", snapshot)
	require.Len(t, roundTripped.GroupBindings, 2)
	require.Equal(t, 1.2, *roundTripped.GroupBindings[0].MaxRateMultiplier)
	require.Equal(t, 1.1, roundTripped.GroupBindings[0].EffectiveRateMultiplier)
	require.Equal(t, "second", roundTripped.GroupBindings[1].Group.Name)
	require.Equal(t, 0.7, roundTripped.GroupBindings[1].EffectiveRateMultiplier)
	require.True(t, roundTripped.GroupBindings[0].Group.RequirePrivacySet)
	require.True(t, roundTripped.GroupBindings[1].Group.RequirePrivacySet)
}

func TestAPIKeyService_RoundTripsGroupPricingInAuthSnapshot(t *testing.T) {
	groupID := int64(30)
	inputPrice := 9.99
	outputPrice := 19.99
	svc := &APIKeyService{}
	key := &APIKey{
		ID:      10,
		UserID:  20,
		GroupID: &groupID,
		User: &User{
			ID:     20,
			Status: StatusActive,
		},
		Group: &Group{
			ID:                        groupID,
			LongContextPricingEnabled: true,
			ModelPricing: []ChannelModelPricing{{
				Models:      []string{"some-model"},
				BillingMode: BillingModeToken,
				InputPrice:  &inputPrice,
				OutputPrice: &outputPrice,
			}},
		},
	}

	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	if snapshot == nil || snapshot.Group == nil || !snapshot.Group.LongContextPricingEnabled || len(snapshot.Group.ModelPricing) != 1 {
		t.Fatalf("expected group pricing fields in auth snapshot, got %#v", snapshot)
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal auth snapshot: %v", err)
	}
	var cached APIKeyAuthSnapshot
	if err := json.Unmarshal(raw, &cached); err != nil {
		t.Fatalf("unmarshal auth snapshot: %v", err)
	}
	roundTripped := svc.snapshotToAPIKey("sk-test", &cached)
	if roundTripped == nil || roundTripped.Group == nil || !roundTripped.Group.LongContextPricingEnabled {
		t.Fatalf("expected long-context pricing gate after snapshot materialization, got %#v", roundTripped)
	}
	if len(roundTripped.Group.ModelPricing) != 1 || roundTripped.Group.ModelPricing[0].InputPrice == nil ||
		*roundTripped.Group.ModelPricing[0].InputPrice != inputPrice || roundTripped.Group.ModelPricing[0].OutputPrice == nil ||
		*roundTripped.Group.ModelPricing[0].OutputPrice != outputPrice {
		t.Fatalf("expected group model pricing after snapshot materialization, got %#v", roundTripped.Group.ModelPricing)
	}
}

func TestAPIKeyService_RoundTripsGroupModelAllowlistInAuthSnapshot(t *testing.T) {
	groupID := int64(31)
	key := &APIKey{
		ID: 10, UserID: 20, GroupID: &groupID,
		User:  &User{ID: 20, Status: StatusActive},
		Group: &Group{ID: groupID, Platform: PlatformOpenAI, Status: StatusActive, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gpt-5.4", "gpt-5-mini"}}},
	}
	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	require.True(t, snapshot.Group.ModelAllowlist.Enabled)
	require.Equal(t, []string{"gpt-5.4", "gpt-5-mini"}, snapshot.Group.ModelAllowlist.Models)
	roundTripped := svc.snapshotToAPIKey("sk-test", snapshot)
	require.Equal(t, key.Group.ModelAllowlist, roundTripped.Group.ModelAllowlist)
}

func TestAPIKeyService_RoundTripsGroupMediaPricingAndUltrafastInAuthSnapshot(t *testing.T) {
	mainGroupID := int64(41)
	const boundGroupID int64 = 42
	zero := 0.0
	expectedVideoPrices := map[string]map[string]float64{
		VideoPriceFamilyGrokImagineVideo: {"480p": 0, "720p": 0.025},
	}
	newGroup := func(id int64) *Group {
		videoPrices := map[string]map[string]float64{
			VideoPriceFamilyGrokImagineVideo: {"480p": 0, "720p": 0.025},
		}
		return &Group{
			ID:                           id,
			Name:                         "group",
			Platform:                     PlatformOpenAI,
			Status:                       StatusActive,
			RateMultiplier:               1,
			VideoModelPrices:             videoPrices,
			SearchPricePer1k:             &zero,
			AudioRealtimePricePerMin:     &zero,
			AudioTTSPricePerMillionChars: &zero,
			AudioSTTPricePerHour:         &zero,
			ForceOpenAIUltrafast:         true,
		}
	}

	mainGroup := newGroup(mainGroupID)
	boundGroup := newGroup(boundGroupID)
	key := &APIKey{
		ID:      10,
		UserID:  20,
		GroupID: &mainGroupID,
		User:    &User{ID: 20, Status: StatusActive},
		Group:   mainGroup,
		GroupBindings: []APIKeyGroupBinding{{
			APIKeyGroupBinding:      domain.APIKeyGroupBinding{GroupID: boundGroupID},
			EffectiveRateMultiplier: 1,
			Group:                   boundGroup,
		}},
	}

	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(t.Context(), key)
	require.NotNil(t, snapshot.Group)
	require.Len(t, snapshot.GroupBindings, 1)
	require.NotNil(t, snapshot.GroupBindings[0].Group)
	require.Equal(t, expectedVideoPrices, snapshot.Group.VideoModelPrices)
	require.Equal(t, expectedVideoPrices, snapshot.GroupBindings[0].Group.VideoModelPrices)
	for _, groupSnapshot := range []*APIKeyAuthGroupSnapshot{snapshot.Group, snapshot.GroupBindings[0].Group} {
		require.NotNil(t, groupSnapshot.SearchPricePer1k)
		require.Zero(t, *groupSnapshot.SearchPricePer1k)
		require.NotNil(t, groupSnapshot.AudioRealtimePricePerMin)
		require.Zero(t, *groupSnapshot.AudioRealtimePricePerMin)
		require.NotNil(t, groupSnapshot.AudioTTSPricePerMillionChars)
		require.Zero(t, *groupSnapshot.AudioTTSPricePerMillionChars)
		require.NotNil(t, groupSnapshot.AudioSTTPricePerHour)
		require.Zero(t, *groupSnapshot.AudioSTTPricePerHour)
		require.True(t, groupSnapshot.ForceOpenAIUltrafast)
	}

	wire, err := json.Marshal(snapshot)
	require.NoError(t, err)
	var cached APIKeyAuthSnapshot
	require.NoError(t, json.Unmarshal(wire, &cached))

	roundTripped := svc.snapshotToAPIKey("sk-test", &cached)
	require.NotNil(t, roundTripped.Group)
	require.True(t, roundTripped.Group.Hydrated)
	require.Len(t, roundTripped.GroupBindings, 1)
	require.NotNil(t, roundTripped.GroupBindings[0].Group)
	require.True(t, roundTripped.GroupBindings[0].Group.Hydrated)
	for _, group := range []*Group{roundTripped.Group, roundTripped.GroupBindings[0].Group} {
		require.Equal(t, expectedVideoPrices, group.VideoModelPrices)
		require.NotNil(t, group.SearchPricePer1k)
		require.Zero(t, *group.SearchPricePer1k)
		require.NotNil(t, group.AudioRealtimePricePerMin)
		require.Zero(t, *group.AudioRealtimePricePerMin)
		require.NotNil(t, group.AudioTTSPricePerMillionChars)
		require.Zero(t, *group.AudioTTSPricePerMillionChars)
		require.NotNil(t, group.AudioSTTPricePerHour)
		require.Zero(t, *group.AudioSTTPricePerHour)
		require.True(t, group.ForceOpenAIUltrafast)
	}
}
