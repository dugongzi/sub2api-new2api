// The fixture only contacts a mock bound to the application's loopback interface.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	api "github.com/DR-lin-eng/sub2api-no2api/pkg/pluginapi/v1"
)

const pluginID = "local.task8.marker"
const capability = "openai.oauth.outbound_transport.v1"
const maxBytes = 64 << 10

type transport struct {
	api.UnimplementedTransportPluginServer
}

func (transport) GetInfo(context.Context, *api.GetInfoRequest) (*api.GetInfoResponse, error) {
	return &api.GetInfoResponse{PluginId: pluginID, PluginVersion: "1.0.0", ProtocolVersion: api.ProtocolVersion, TransportApiVersion: api.TransportAPIVersion, Capabilities: []string{capability}}, nil
}
func (transport) Health(context.Context, *api.HealthRequest) (*api.HealthResponse, error) {
	return &api.HealthResponse{Healthy: true}, nil
}
func (transport) ValidateConfig(context.Context, *api.ValidateConfigRequest) (*api.ValidateConfigResponse, error) {
	return &api.ValidateConfigResponse{Valid: true}, nil
}
func (transport) ApplyConfig(context.Context, *api.ApplyConfigRequest) (*api.ApplyConfigResponse, error) {
	return &api.ApplyConfigResponse{Applied: true}, nil
}
func (transport) Forward(stream api.TransportPlugin_ForwardServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	start := first.GetStart()
	if start == nil || start.Platform != "openai" || start.AccountType != "oauth" {
		return fmt.Errorf("expected an OpenAI OAuth request")
	}
	target, err := url.Parse(start.Url)
	if err != nil {
		return fmt.Errorf("invalid fixture URL")
	}
	var localPath, media string
	switch {
	case start.Method == "GET" && start.Url == "https://chatgpt.com/backend-api/wham/accounts/check":
		localPath, media = "/discovery", "application/json"
	case start.Method == "POST" && strings.HasSuffix(target.Path, "/responses"):
		localPath, media = "/marker", "text/event-stream"
	default:
		return fmt.Errorf("unexpected fixture operation")
	}
	// Drain the synthetic request. Only its numeric fixture account ID reaches the mock.
	size := 0
	for {
		frame, err := stream.Recv()
		if err != nil {
			return err
		}
		if frame.GetBodyEnd() {
			break
		}
		size += len(frame.GetBodyChunk())
		if size > maxBytes {
			return fmt.Errorf("fixture request exceeds limit")
		}
	}
	req, err := http.NewRequestWithContext(stream.Context(), start.Method, "http://127.0.0.1:18793"+localPath, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Task8-Plugin", pluginID)
	req.Header.Set("X-Task8-Account", fmt.Sprint(start.AccountId))
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("marker mock returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxBytes {
		return fmt.Errorf("fixture response exceeds limit")
	}
	headers := map[string]*api.HeaderValues{"Content-Type": {Values: []string{media}}}
	if err := stream.Send(&api.ForwardResponse{Frame: &api.ForwardResponse_Start{Start: &api.ForwardResponseStart{StatusCode: 200, Status: "200 OK", Protocol: "HTTP/1.1", ProtocolMajor: 1, ProtocolMinor: 1, Headers: headers, ContentLength: int64(len(body))}}}); err != nil {
		return err
	}
	if err := stream.Send(&api.ForwardResponse{Frame: &api.ForwardResponse_BodyChunk{BodyChunk: body}}); err != nil {
		return err
	}
	return stream.Send(&api.ForwardResponse{Frame: &api.ForwardResponse_End{End: &api.ForwardResponseEnd{BytesReceived: int64(len(body))}}})
}
func main() { api.Serve(transport{}) }
