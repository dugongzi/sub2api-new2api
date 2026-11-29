package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBindRequestedReasoningEffortCapturesValueBeforePolicyRewrite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	group := &service.Group{
		Platform:           service.PlatformOpenAI,
		MaxReasoningEffort: "medium",
		ReasoningEffortMappings: []service.ReasoningEffortMapping{
			{From: "max", To: "xhigh"},
		},
	}
	c.Request = c.Request.WithContext(service.WithResolvedTargetPlatform(c.Request.Context(), service.PlatformOpenAI))
	body := []byte(`{"model":"gpt-5.6","reasoning":{"effort":"max"}}`)

	forwarded, changed, _ := applyOpenAIReasoningEffortPolicyForRequest(c, &service.APIKey{Group: group}, body)
	require.True(t, changed)
	require.JSONEq(t, `{"model":"gpt-5.6","reasoning":{"effort":"medium"}}`, string(forwarded))
	got := service.RequestedReasoningEffortFromContext(c.Request.Context())
	require.NotNil(t, got)
	require.Equal(t, "max", *got)
}

func TestRequestedReasoningEffortStampFillsMissingAndPreservesTurnValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	c.Request = c.Request.WithContext(service.WithRequestedReasoningEffort(c.Request.Context(), "max"))
	turnValue := "high"
	requestValue := "max"

	openAIResult := &service.OpenAIForwardResult{}
	stampOpenAIRequestedReasoningEffort(openAIResult, c)
	require.Equal(t, &requestValue, openAIResult.RequestedReasoningEffort)
	openAIResult.RequestedReasoningEffort = &turnValue
	stampOpenAIRequestedReasoningEffort(openAIResult, c)
	require.Equal(t, &turnValue, openAIResult.RequestedReasoningEffort)

	forwardResult := &service.ForwardResult{}
	stampForwardRequestedReasoningEffort(forwardResult, &requestValue)
	require.Equal(t, &requestValue, forwardResult.RequestedReasoningEffort)
	forwardResult.RequestedReasoningEffort = &turnValue
	stampForwardRequestedReasoningEffort(forwardResult, &requestValue)
	require.Equal(t, &turnValue, forwardResult.RequestedReasoningEffort)
}
