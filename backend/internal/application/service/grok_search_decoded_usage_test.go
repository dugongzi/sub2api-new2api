//go:build unit

package service

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/stretchr/testify/require"
)

func TestGrokSearchCountFromDecodedResponseKeepsUsageDetails(t *testing.T) {
	for _, want := range []int{0, 3} {
		raw := fmt.Sprintf(`{"id":"r","object":"response","status":"completed","output":[{"type":"web_search_call","id":"ws_1","status":"completed"}],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2,"server_side_tool_usage_details":{"web_search_calls":%d}}}`, want)
		var resp apicompat.ResponsesResponse
		require.NoError(t, json.Unmarshal([]byte(raw), &resp))
		body, err := json.Marshal(resp)
		require.NoError(t, err)
		require.Equal(t, want, countGrokNativeSearchCallsFromJSONBytes(body))
	}
}
