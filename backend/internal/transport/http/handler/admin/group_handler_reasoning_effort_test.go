package admin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateGroupRequestReasoningEffortMappingsTriState(t *testing.T) {
	t.Run("omitted means unchanged", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{}`), &req))
		require.Nil(t, req.ReasoningEffortMappings)
	})

	t.Run("empty array means clear", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{"reasoning_effort_mappings":[]}`), &req))
		require.NotNil(t, req.ReasoningEffortMappings)
		require.Empty(t, *req.ReasoningEffortMappings)
	})

	t.Run("non empty array means replace", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{"reasoning_effort_mappings":[{"from":"max","to":"xhigh"}]}`), &req))
		require.NotNil(t, req.ReasoningEffortMappings)
		require.Len(t, *req.ReasoningEffortMappings, 1)
		require.Equal(t, "max", (*req.ReasoningEffortMappings)[0].From)
		require.Equal(t, "xhigh", (*req.ReasoningEffortMappings)[0].To)
	})
}

// W backend/internal/domain/reasoning_effort.go:13-20 carries model scope and match_type in the admin JSON contract.
func TestUpdateGroupRequestReasoningEffortModelScopes(t *testing.T) {
	var req UpdateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"reasoning_effort_mappings":[{"from":"max","to":"low","match_type":"prefix","model":"gpt-5"},{"from":"high","to":"medium","match_type":"suffix","model":"mini"}]}`), &req))
	require.NotNil(t, req.ReasoningEffortMappings)
	require.Equal(t, "prefix", (*req.ReasoningEffortMappings)[0].MatchType)
	require.Equal(t, "gpt-5", (*req.ReasoningEffortMappings)[0].Model)
	require.Equal(t, "suffix", (*req.ReasoningEffortMappings)[1].MatchType)
	require.Equal(t, "mini", (*req.ReasoningEffortMappings)[1].Model)
}
