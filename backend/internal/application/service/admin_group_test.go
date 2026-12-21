//go:build unit

package service

import (
	"context"
	"testing"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

func TestAdminServiceCreateGroupVideoModelPrices(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &adminServiceImpl{groupRepo: repo}
	input := &CreateGroupInput{
		Name:             "video",
		Platform:         PlatformGrok,
		RateMultiplier:   1,
		VideoModelPrices: map[string]map[string]float64{"model-x": {"720p": 0.12}},
	}

	_, err := svc.CreateGroup(context.Background(), input)

	require.NoError(t, err)
	require.Equal(t, map[string]map[string]float64{"model-x": {"720p": 0.12}}, repo.created.VideoModelPrices)
}

func TestAdminServiceUpdateGroupVideoModelPricesNilAndEmptySemantics(t *testing.T) {
	original := map[string]map[string]float64{"model-x": {"720p": 0.12}}
	group := &Group{ID: 17, Name: "video", Platform: PlatformGrok, Status: StatusActive, VideoModelPrices: original}
	repo := &groupRepoStubForAdmin{getByID: group}
	svc := &adminServiceImpl{groupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), group.ID, &UpdateGroupInput{})
	require.NoError(t, err)
	require.Equal(t, original, repo.updated.VideoModelPrices, "nil must preserve configured prices")

	_, err = svc.UpdateGroup(context.Background(), group.ID, &UpdateGroupInput{VideoModelPrices: map[string]map[string]float64{}})
	require.NoError(t, err)
	require.Nil(t, repo.updated.VideoModelPrices, "an empty map must clear configured prices")
}

func TestAdminGroupInvalidPeakRateConfig(t *testing.T) {
	group := &Group{ID: 17, Name: "peak", Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeSubscription}
	repo := &groupRepoStubForAdmin{getByID: group}
	svc := &adminServiceImpl{groupRepo: repo}
	enabled := true
	_, err := svc.CreateGroup(t.Context(), &CreateGroupInput{
		Name: group.Name, Platform: group.Platform, RateMultiplier: 1,
		SubscriptionType: group.SubscriptionType, PeakRateEnabled: true,
	})
	require.Equal(t, 400, infraerrors.Code(err))
	require.Equal(t, "INVALID_PEAK_RATE_CONFIG", infraerrors.Reason(err))
	require.Nil(t, repo.created)
	_, err = svc.UpdateGroup(t.Context(), group.ID, &UpdateGroupInput{PeakRateEnabled: &enabled})
	require.Equal(t, 400, infraerrors.Code(err))
	require.Equal(t, "INVALID_PEAK_RATE_CONFIG", infraerrors.Reason(err))
	require.Nil(t, repo.updated)
}
