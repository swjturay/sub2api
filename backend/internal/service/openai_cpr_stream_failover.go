package service

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	OpenAICPRStreamOverloadReason GatewayFailureReason = "cpr_stream_overload"
	openAICPRStreamPreludeLimit                        = 64 << 10
)

type openAICPRResponsesFailoverKey struct{}

// WithOpenAICPRResponsesFailover enables the pre-output gate for native HTTP/SSE
// Responses. During the retry, scheduling is restricted to CPR accounts.
func WithOpenAICPRResponsesFailover(ctx context.Context, retry bool) context.Context {
	return context.WithValue(ctx, openAICPRResponsesFailoverKey{}, retry)
}

func openAICPRResponsesFailoverEnabled(ctx context.Context) bool {
	_, enabled := ctx.Value(openAICPRResponsesFailoverKey{}).(bool)
	return enabled
}

func openAICPRResponsesRetryOnly(ctx context.Context) bool {
	retry, _ := ctx.Value(openAICPRResponsesFailoverKey{}).(bool)
	return retry
}

func (s *OpenAIGatewayService) stageOpenAIRawRelayPrelude(c *gin.Context, resp *http.Response) error {
	// A heartbeat commits HTTP headers. Keep turn state writable until we know
	// which attempt supplies the stream.
	if s.cfg != nil && s.cfg.Gateway.StreamKeepaliveInterval > 0 && resp.Header.Get(openAICodexTurnStateHeader) == "" {
		stop := startOpenAISSEKeepalive(c, time.Duration(s.cfg.Gateway.StreamKeepaliveInterval)*time.Second)
		defer stop()
	}

	reader := bufio.NewReaderSize(resp.Body, 32<<10)
	var tail io.Reader = reader
	var prelude bytes.Buffer
	frameStart := 0
	for {
		line, err := reader.ReadSlice('\n')
		prelude.Write(line)
		if err != nil {
			if !errors.Is(err, bufio.ErrBufferFull) {
				tail = openAICPRPreludeReadError{err}
			}
			break
		}
		if prelude.Len() > openAICPRStreamPreludeLimit {
			break
		}
		if len(bytes.TrimRight(line, "\r\n")) != 0 {
			continue
		}
		frame := prelude.Bytes()[frameStart:]
		frameStart = prelude.Len()
		if len(bytes.TrimSpace(frame)) == 0 {
			continue
		}
		event, data := openAICPRPreludeEvent(frame)
		if event == "" && data == "" { // SSE comments and heartbeats
			continue
		}
		if isOpenAICPRStreamOverload(event, data) {
			return &UpstreamFailoverError{
				StatusCode:       http.StatusServiceUnavailable,
				Scope:            GatewayFailureScopeRequest,
				Reason:           OpenAICPRStreamOverloadReason,
				RawRelayResponse: true,
				ResponseBody:     bytes.Clone(frame),
			}
		}
		switch event {
		case "response.metadata", "codex.response.metadata", "codex.rate_limits":
			// CPR can send these before an overload without emitting model output.
			continue
		}
		if (event != "response.created" && event != "response.in_progress") ||
			len(gjson.Get(data, "response.output").Array()) > 0 {
			break
		}
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(prelude.Bytes()), tail), resp.Body}
	return nil
}

type openAICPRPreludeReadError struct{ err error }

func (e openAICPRPreludeReadError) Read([]byte) (int, error) { return 0, e.err }

func openAICPRPreludeEvent(frame []byte) (event, data string) {
	var payload []string
	for line := range strings.SplitSeq(string(frame), "\n") {
		line = strings.TrimSuffix(line, "\r")
		switch {
		case line == "", strings.HasPrefix(line, ":"):
		case strings.HasPrefix(line, "event:"):
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			payload = append(payload, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		default:
			return "unknown", ""
		}
	}
	data = strings.Join(payload, "\n")
	if gjson.Valid(data) {
		effective := effectiveOpenAISSEEventType([]byte(data), event)
		if event != "" && event != effective {
			return "unknown", data
		}
		event = effective
	} else if len(payload) > 0 || event != "" {
		return "unknown", data
	}
	return event, data
}

func isOpenAICPRStreamOverload(event, data string) bool {
	if event != "response.failed" && event != "error" {
		return false
	}
	errorObject := gjson.Get(data, "response.error")
	if !errorObject.IsObject() {
		errorObject = gjson.Get(data, "error")
	}
	if !errorObject.IsObject() && event == "error" {
		errorObject = gjson.Parse(data)
	}
	switch errorObject.Get("code").String() {
	case "server_is_overloaded", "slow_down":
		return true
	case "server_error":
		return strings.EqualFold(strings.TrimSpace(errorObject.Get("message").String()),
			"Our servers are currently overloaded. Please try again later.")
	default:
		return false
	}
}

func WriteOpenAICPRStreamOverload(c *gin.Context, frame []byte) {
	MarkResponseCommitted(c)
	if !c.Writer.Written() {
		c.Header("Content-Type", "text/event-stream")
		c.Header("X-Accel-Buffering", "no")
		c.Writer.WriteHeader(http.StatusOK)
	}
	_, _ = c.Writer.Write(frame)
	c.Writer.Flush()
}
