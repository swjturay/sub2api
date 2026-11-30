package openai_ws_v2

import (
	"math"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// ResponseDiagnostics records independent response observations for a single
// attempt or turn. It does not change the first-token timer or usage counters.
type ResponseDiagnostics struct {
	FirstFrameMs    *int
	FirstAnswerMs   *int
	ReasoningTokens *int
	safetyBuffered  bool
}

func (d *ResponseDiagnostics) ObserveUsage(usage gjson.Result) {
	for _, path := range []string{"output_tokens_details.reasoning_tokens", "completion_tokens_details.reasoning_tokens"} {
		value := usage.Get(path)
		if n := value.Num; value.Type == gjson.Number && n >= 0 && n <= math.MaxInt32 && n == math.Trunc(n) {
			tokens := int(n)
			d.ReasoningTokens = &tokens
			return
		}
	}
}

func (d *ResponseDiagnostics) ObservePayload(data []byte) {
	if usage := gjson.GetBytes(data, "response.usage"); usage.IsObject() {
		d.ObserveUsage(usage)
	} else if usage := gjson.GetBytes(data, "usage"); usage.IsObject() {
		d.ObserveUsage(usage)
	}
}

func (d *ResponseDiagnostics) ObserveFrame(data []byte, eventType string, startedAt, receivedAt time.Time) {
	if startedAt.IsZero() || receivedAt.Before(startedAt) {
		return
	}
	elapsed := receivedAt.Sub(startedAt).Milliseconds()
	if elapsed > math.MaxInt32 {
		return
	}

	isChatChunk := eventType == "" && (gjson.GetBytes(data, "object").String() == "chat.completion.chunk" ||
		gjson.GetBytes(data, "choices").IsArray())
	if isResponseFrame(eventType) || isChatChunk {
		d.noteFrame(startedAt, receivedAt)
	}
	if !d.safetyBuffered && (gjson.GetBytes(data, "safety_buffering").IsObject() ||
		eventType == "response.metadata" && gjson.GetBytes(data, "metadata.type").String() == "safety_buffering") {
		d.safetyBuffered = true
		d.FirstAnswerMs = nil
	}
	if !d.safetyBuffered && d.FirstAnswerMs == nil && startsAnswer(data, eventType, isChatChunk) {
		ms := int(elapsed)
		d.FirstAnswerMs = &ms
	}
}

func isResponseFrame(eventType string) bool {
	return (strings.HasPrefix(eventType, "response.") && eventType != "response.failed") ||
		strings.HasPrefix(eventType, "codex.")
}

func (d *ResponseDiagnostics) noteFrame(startedAt, receivedAt time.Time) {
	if d.FirstFrameMs != nil || startedAt.IsZero() || receivedAt.Before(startedAt) {
		return
	}
	if elapsed := receivedAt.Sub(startedAt).Milliseconds(); elapsed <= math.MaxInt32 {
		ms := int(elapsed)
		d.FirstFrameMs = &ms
	}
}

func startsAnswer(data []byte, eventType string, isChatChunk bool) bool {
	if isChatChunk {
		for _, choice := range gjson.GetBytes(data, "choices").Array() {
			delta := choice.Get("delta")
			if delta.Get("content").String() != "" || delta.Get("refusal").String() != "" || delta.Get("function_call.arguments").String() != "" {
				return true
			}
			for _, call := range delta.Get("tool_calls").Array() {
				if call.Get("function.arguments").String() != "" {
					return true
				}
			}
		}
		return false
	}
	return strings.HasPrefix(eventType, "response.") &&
		!strings.HasPrefix(eventType, "response.reasoning") && strings.HasSuffix(eventType, ".delta") &&
		gjson.GetBytes(data, "delta").Type == gjson.String && gjson.GetBytes(data, "delta").String() != ""
}
