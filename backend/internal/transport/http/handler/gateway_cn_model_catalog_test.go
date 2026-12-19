package handler

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestGatewayCNModelCatalog(t *testing.T) {
	for _, platform := range []string{service.PlatformKimi, service.PlatformZhipu, service.PlatformDeepseek, service.PlatformMiniMax} {
		require.Equal(t, service.DefaultCNModelIDs(platform), defaultModelIDsForPlatform(platform))
	}
}
