package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestProxyCheckTimeJSON(t *testing.T) {
	checked := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	for _, stamp := range []*time.Time{nil, &checked} {
		proxy := &service.ProxyWithAccountCount{LatencyChecked: stamp}
		for _, mapped := range []any{ProxyWithAccountCountFromService(proxy), ProxyWithAccountCountFromServiceAdmin(proxy)} {
			data, err := json.Marshal(mapped)
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, json.Unmarshal(data, &fields))
			require.Equal(t, float64(0), fields["account_count"])
			if stamp == nil {
				require.NotContains(t, fields, "latency_checked_at")
			} else {
				require.Equal(t, stamp.Format(time.RFC3339), fields["latency_checked_at"])
			}
		}
	}
}
