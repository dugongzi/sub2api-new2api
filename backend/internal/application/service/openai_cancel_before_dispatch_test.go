package service

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOpenAICanceledBeforeDispatchMakesNoUpstreamRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, protocol := range []string{"responses", "messages", "chat"} {
		t.Run(protocol, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			body := []byte(`{"model":"gpt-5.5","stream":false,"instructions":"test","input":"hi","messages":[{"role":"user","content":"hi"}],"max_tokens":16}`)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body)).WithContext(ctx)
			upstream := &httpUpstreamRecorder{}
			svc := &OpenAIGatewayService{httpUpstream: upstream, cfg: &config.Config{}}
			account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"access_token": "test-token"}, Extra: map[string]any{"openai_passthrough": true, "openai_oauth_responses_websockets_v2_mode": OpenAIWSIngressModeOff}}
			var err error
			switch protocol {
			case "responses":
				_, err = svc.Forward(ctx, c, account, body)
			case "messages":
				_, err = svc.ForwardAsAnthropic(ctx, c, account, body, "", "gpt-5.5")
			case "chat":
				_, err = svc.ForwardAsChatCompletions(ctx, c, account, body, "", "gpt-5.5")
			}
			require.ErrorIs(t, err, context.Canceled)
			var failover *UpstreamFailoverError
			require.False(t, errors.As(err, &failover))
			require.Empty(t, upstream.requests)
			require.Nil(t, upstream.lastReq)
		})
	}
}
