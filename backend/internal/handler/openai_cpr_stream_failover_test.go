//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type cprFailoverCache struct {
	stickyWritebackCache
	responses map[string]int64
}

func (c *cprFailoverCache) GetSessionAccountID(ctx context.Context, groupID int64, key string) (int64, error) {
	if strings.HasPrefix(key, "openai:response:") || strings.HasPrefix(key, "openai:http-response-owner:") {
		return c.responses[key], nil
	}
	return c.stickyWritebackCache.GetSessionAccountID(ctx, groupID, key)
}

func (c *cprFailoverCache) SetSessionAccountID(ctx context.Context, groupID int64, key string, accountID int64, ttl time.Duration) error {
	if strings.HasPrefix(key, "openai:response:") || strings.HasPrefix(key, "openai:http-response-owner:") {
		c.responses[key] = accountID
		return nil
	}
	return c.stickyWritebackCache.SetSessionAccountID(ctx, groupID, key, accountID, ttl)
}

const cprOverloadFrame = "event: response.failed\r\n" +
	`data: {"type":"response.failed","response":{"id":"resp_a","error":{"code":"server_error","message":"Our servers are currently overloaded. Please try again later."}}}` + "\r\n\r\n"

const cprCreatedFrame = "event: response.created\n" +
	`data: {"type":"response.created","response":{"id":"resp_a","output":[]}}` + "\n\n"

const cprMetadataPrelude = "event: codex.rate_limits\n" +
	`data: {"type":"codex.rate_limits"}` + "\n\n" +
	"event: codex.response.metadata\n" +
	`data: {"type":"codex.response.metadata"}` + "\n\n" +
	cprCreatedFrame +
	"event: response.metadata\n" +
	`data: {"type":"response.metadata","response_id":"resp_a","metadata":{}}` + "\n\n"

const cprDeltaFrame = "event: response.output_text.delta\n" +
	`data: {"type":"response.output_text.delta","delta":"visible"}` + "\n\n"

type cprFailoverUpstream struct {
	openAIPassthroughKeepaliveUpstream
	beforeBackup func()
}

func (u *cprFailoverUpstream) Do(req *http.Request, proxyURL string, accountID int64, concurrency int) (*http.Response, error) {
	if accountID == 2 && u.beforeBackup != nil {
		u.beforeBackup()
	}
	return u.openAIPassthroughKeepaliveUpstream.Do(req, proxyURL, accountID, concurrency)
}

func newCPROverloadHandler(t *testing.T, upstream service.HTTPUpstream, cache service.GatewayCache, keepalive int) *OpenAIGatewayHandler {
	t.Helper()
	var accounts []service.Account
	for _, id := range []int64{1, 3, 2, 4} {
		accountType := service.AccountTypeCPR
		if id == 3 {
			accountType = service.AccountTypeAPIKey
		}
		accounts = append(accounts, service.Account{
			ID: id, Platform: service.PlatformOpenAI, Type: accountType,
			Status: service.StatusActive, Schedulable: true, Concurrency: 1,
			Priority: len(accounts), Credentials: map[string]any{"base_url": "https://cpr.example.test", "api_key": "test-key"},
		})
	}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.Gateway.StreamKeepaliveInterval = keepalive
	gw := service.NewOpenAIGatewayService(
		openAIImagesFailoverAccountRepo{accounts: accounts}, nil, nil, nil, nil, nil, cache, cfg,
		nil, nil, nil, nil, nil, upstream, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	h := NewOpenAIGatewayHandler(gw, service.NewConcurrencyService(nil), billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg), nil, nil, nil, nil, cfg)
	h.maxAccountSwitches = 2
	return h
}

func cprFailoverSSE(body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: body}
}

func TestCPRResponsesStreamOverloadFailover(t *testing.T) {
	for _, tc := range []struct {
		name       string
		path       string
		first      string
		backup     string
		concurrent bool
		previousID bool
		wantCalls  []int64
		wantSticky int64
		wantBody   string
	}{
		{"v1 success", "/v1/responses", cprCreatedFrame + cprOverloadFrame, openAIPassthroughKeepaliveSuccessSSE, false, false, []int64{1, 2}, 2, openAIPassthroughKeepaliveSuccessSSE},
		{"root success", "/responses", cprCreatedFrame + cprOverloadFrame, openAIPassthroughKeepaliveSuccessSSE, false, false, []int64{1, 2}, 2, openAIPassthroughKeepaliveSuccessSSE},
		{"overload after CPR metadata", "/v1/responses", cprMetadataPrelude + cprOverloadFrame, openAIPassthroughKeepaliveSuccessSSE, false, false, []int64{1, 2}, 2, openAIPassthroughKeepaliveSuccessSSE},
		{"successful stream preserves CPR metadata", "/v1/responses", cprMetadataPrelude + openAIPassthroughKeepaliveSuccessSSE, "", false, false, []int64{1}, 1, cprMetadataPrelude + openAIPassthroughKeepaliveSuccessSSE},
		{"output after CPR metadata stops failover", "/v1/responses", cprMetadataPrelude + cprDeltaFrame + cprOverloadFrame, "", false, false, []int64{1}, 1, cprMetadataPrelude + cprDeltaFrame + cprOverloadFrame},
		{"Codex concurrent change", "/backend-api/codex/responses", cprOverloadFrame, openAIPassthroughKeepaliveSuccessSSE, true, false, []int64{1, 2}, 99, openAIPassthroughKeepaliveSuccessSSE},
		{"backup overload stops", "/v1/responses", cprOverloadFrame, cprOverloadFrame, false, false, []int64{1, 2}, 1, cprOverloadFrame},
		{"backup fails after output", "/v1/responses", cprOverloadFrame, cprDeltaFrame + cprOverloadFrame, false, false, []int64{1, 2}, 1, cprDeltaFrame + cprOverloadFrame},
		{"top-level overload code", "/v1/responses", "event: error\ndata: {\"type\":\"error\",\"code\":\"server_is_overloaded\"}\n\n", openAIPassthroughKeepaliveSuccessSSE, false, false, []int64{1, 2}, 2, openAIPassthroughKeepaliveSuccessSSE},
		{"ordinary error", "/v1/responses", strings.Replace(cprOverloadFrame, "Our servers are currently overloaded. Please try again later.", "Something went wrong.", 1), "", false, false, []int64{1}, 1, "Something went wrong."},
		{"output already delivered", "/v1/responses", cprCreatedFrame + cprDeltaFrame + cprOverloadFrame, "", false, false, []int64{1}, 1, cprDeltaFrame + cprOverloadFrame},
		{"explicit continuation", "/v1/responses", cprCreatedFrame + cprOverloadFrame, "", false, true, []int64{1}, 1, cprCreatedFrame + cprOverloadFrame},
		{"compact path excluded", "/v1/responses/compact", cprCreatedFrame + cprOverloadFrame, "", false, false, []int64{1}, 1, cprCreatedFrame + cprOverloadFrame},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := &cprFailoverCache{
				stickyWritebackCache: stickyWritebackCache{accountID: 1},
				responses:            make(map[string]int64),
			}
			u := &cprFailoverUpstream{beforeBackup: func() {
				require.Equal(t, int64(1), cache.accountID, "backup must not bind before streaming")
				if tc.concurrent {
					cache.accountID = 99
				}
			}}
			u.responses = []*http.Response{
				cprFailoverSSE(io.NopCloser(strings.NewReader(tc.first))),
				cprFailoverSSE(io.NopCloser(strings.NewReader(tc.backup))),
			}
			h := newCPROverloadHandler(t, u, cache, 0)
			c, rec, _ := newOpenAIPassthroughKeepaliveContext(t)
			body := `{"model":"gpt-5.1","stream":true,"input":"hello"}`
			if tc.previousID {
				body = `{"model":"gpt-5.1","stream":true,"input":"hello","previous_response_id":"resp_previous"}`
				require.NoError(t, h.gatewayService.BindOpenAIHTTPResponseOwner(context.Background(), 3135, "resp_previous", 100, 99))
			}
			c.Request = httptestRequestCPRStream(tc.path, body)
			h.Responses(c)
			require.Equal(t, tc.wantCalls, u.callIDs(), rec.Body.String())
			require.Equal(t, tc.wantSticky, cache.accountID)
			require.Contains(t, rec.Body.String(), tc.wantBody)
			if tc.backup == openAIPassthroughKeepaliveSuccessSSE {
				require.Equal(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}

func TestCPRResponsesStreamOverloadAfterHeartbeat(t *testing.T) {
	first, writer := io.Pipe()
	defer writer.Close()
	u := &cprFailoverUpstream{}
	u.responses = []*http.Response{
		cprFailoverSSE(first),
		cprFailoverSSE(io.NopCloser(strings.NewReader(openAIPassthroughKeepaliveSuccessSSE))),
	}
	h := newCPROverloadHandler(t, u, nil, 1)
	c, rec, downstream := newOpenAIPassthroughKeepaliveContext(t)
	c.Request = httptestRequestCPRStream("/v1/responses", `{"model":"gpt-5.1","stream":true,"input":"hello"}`)
	done := make(chan struct{})
	go func() { h.Responses(c); close(done) }()
	select {
	case <-downstream.notify:
	case <-done:
		t.Fatalf("handler finished before heartbeat: %s", rec.Body.String())
	case <-time.After(5 * time.Second):
		t.Fatal("missing heartbeat")
	}
	_, err := io.WriteString(writer, cprCreatedFrame+cprOverloadFrame)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not finish after retry")
	}
	require.Equal(t, []int64{1, 2}, u.callIDs())
	require.Contains(t, rec.Body.String(), ": keepalive\n\n")
	require.Contains(t, rec.Body.String(), openAIPassthroughKeepaliveSuccessSSE)
	require.NotContains(t, rec.Body.String(), "resp_a")
}

func httptestRequestCPRStream(path, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("session_id", "sticky-cpr-test")
	return req
}
