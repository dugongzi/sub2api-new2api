package apicompat

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestBufferedCallContent(t *testing.T) {
	a := NewBufferedResponseAccumulator()
	a.ProcessEvent(&ResponsesStreamEvent{Type: "response.output_item.added", Item: &ResponsesOutput{Type: "function_call", CallID: "a", EncryptedContent: "early"}})
	require.Equal(t, "early", a.BuildOutput()[0].EncryptedContent)
	a.ProcessEvent(&ResponsesStreamEvent{Type: "response.output_item.done", Item: &ResponsesOutput{Type: "function_call", CallID: "a", EncryptedContent: "late"}})
	resp := &ResponsesResponse{Output: []ResponsesOutput{{Type: "function_call", CallID: "a"}}}
	a.SupplementResponseOutput(resp)
	require.Equal(t, "late", resp.Output[0].EncryptedContent)
	resp.Output[0].EncryptedContent = "final"
	a.SupplementResponseOutput(resp)
	require.Equal(t, "final", resp.Output[0].EncryptedContent)
}
