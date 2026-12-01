//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminGroupMediaFieldsCreateAndUpdate(t *testing.T) {
	zero := 0.0
	search := 0.125
	realtime := 0.25
	tts := 1.5
	stt := 2.5
	modelPrices := map[string]map[string]float64{"grok-imagine-video": {"480p": 0, "720p": 0.03}}
	forceUltrafast := true

	createRepo := &groupRepoStubForAdmin{}
	createSvc := &adminServiceImpl{groupRepo: createRepo}
	created, err := createSvc.CreateGroup(context.Background(), &CreateGroupInput{
		Name: "media", Platform: PlatformOpenAI, RateMultiplier: 1,
		VideoModelPrices: modelPrices, SearchPricePer1k: &zero,
		AudioRealtimePricePerMin: &realtime, AudioTTSPricePerMillionChars: &tts,
		AudioSTTPricePerHour: &stt, ForceOpenAIUltrafast: true,
	})
	require.NoError(t, err)
	require.NotNil(t, created.SearchPricePer1k)
	require.Zero(t, *created.SearchPricePer1k, "explicit zero is a configured free price")
	require.Equal(t, modelPrices, created.VideoModelPrices)
	require.Equal(t, realtime, *created.AudioRealtimePricePerMin)
	require.Equal(t, tts, *created.AudioTTSPricePerMillionChars)
	require.Equal(t, stt, *created.AudioSTTPricePerHour)
	require.True(t, created.ForceOpenAIUltrafast)

	original := &Group{
		ID: 41, Name: "media", Platform: PlatformOpenAI, Status: StatusActive,
		SearchPricePer1k: &search, AudioRealtimePricePerMin: &realtime,
		AudioTTSPricePerMillionChars: &tts, AudioSTTPricePerHour: &stt,
		VideoModelPrices: modelPrices, ForceOpenAIUltrafast: true,
	}
	updateRepo := &groupRepoStubForAdmin{getByID: original}
	updateSvc := &adminServiceImpl{groupRepo: updateRepo}
	updated, err := updateSvc.UpdateGroup(context.Background(), original.ID, &UpdateGroupInput{
		SearchPricePer1k: &zero, AudioRealtimePricePerMin: &zero,
		AudioTTSPricePerMillionChars: &zero, AudioSTTPricePerHour: &zero,
		ForceOpenAIUltrafast: &forceUltrafast,
	})
	require.NoError(t, err)
	require.NotNil(t, updated.SearchPricePer1k)
	require.Zero(t, *updated.SearchPricePer1k)
	require.Zero(t, *updated.AudioRealtimePricePerMin)
	require.Zero(t, *updated.AudioTTSPricePerMillionChars)
	require.Zero(t, *updated.AudioSTTPricePerHour)
	require.True(t, updated.ForceOpenAIUltrafast)
	require.Equal(t, modelPrices, updated.VideoModelPrices, "omitted video map must remain unchanged")
}

func TestDuplicateGroupCopiesGroupMediaPricingAndUltrafast(t *testing.T) {
	zero := 0.0
	prices := map[string]map[string]float64{"grok-imagine-video": {"480p": 0.03}}
	source := &Group{
		Platform: PlatformOpenAI, VideoModelPrices: prices, SearchPricePer1k: &zero,
		AudioRealtimePricePerMin: &zero, AudioTTSPricePerMillionChars: &zero,
		AudioSTTPricePerHour: &zero, ForceOpenAIUltrafast: true,
	}
	copy := cloneGroupForDuplicate(source, "op")

	require.Equal(t, prices, copy.VideoModelPrices)
	require.NotNil(t, copy.SearchPricePer1k)
	require.Zero(t, *copy.SearchPricePer1k)
	require.Zero(t, *copy.AudioRealtimePricePerMin)
	require.Zero(t, *copy.AudioTTSPricePerMillionChars)
	require.Zero(t, *copy.AudioSTTPricePerHour)
	require.True(t, copy.ForceOpenAIUltrafast)
	copy.VideoModelPrices["grok-imagine-video"]["480p"] = 99
	require.Equal(t, 0.03, source.VideoModelPrices["grok-imagine-video"]["480p"], "copy must not alias source price map")
}

func TestSanitizeGroupOpenAIFastAlsoClearsUltrafastOutsideSupportedPlatforms(t *testing.T) {
	group := &Group{Platform: PlatformAnthropic, ForceOpenAIFast: true, ForceOpenAIUltrafast: true, FreeOpenAIFast: true}
	sanitizeGroupOpenAIFast(group)
	require.False(t, group.ForceOpenAIFast)
	require.False(t, group.ForceOpenAIUltrafast)
	require.False(t, group.FreeOpenAIFast)
}
