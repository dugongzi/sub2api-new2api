//go:build unit

package service

import (
	"context"
	"testing"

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
