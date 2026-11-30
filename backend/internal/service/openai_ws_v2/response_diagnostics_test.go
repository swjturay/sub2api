package openai_ws_v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestResponseDiagnosticsSeparatesFramesAnswersAndUsage(t *testing.T) {
	start := time.Unix(100, 0)
	var diagnostics ResponseDiagnostics
	observe := func(event, payload string, delay time.Duration) {
		diagnostics.ObserveFrame([]byte(payload), event, start, start.Add(delay))
		diagnostics.ObservePayload([]byte(payload))
	}
	observe("keepalive", `{}`, time.Millisecond)
	require.Nil(t, diagnostics.FirstFrameMs)
	observe("response.created", `{}`, 10*time.Millisecond)
	observe("response.reasoning_summary_text.delta", `{"delta":"thinking"}`, 20*time.Millisecond)
	require.Equal(t, 10, *diagnostics.FirstFrameMs)
	require.Nil(t, diagnostics.FirstAnswerMs)
	observe("response.function_call_arguments.delta", `{"delta":"{}"}`, 30*time.Millisecond)
	require.Equal(t, 30, *diagnostics.FirstAnswerMs)
	observe("response.completed", `{"response":{"usage":{"output_tokens":43,"output_tokens_details":{"reasoning_tokens":0}}}}`, 40*time.Millisecond)
	require.Equal(t, 0, *diagnostics.ReasoningTokens)
	observe("response.metadata", `{"metadata":{"type":"safety_buffering"}}`, 50*time.Millisecond)
	require.Nil(t, diagnostics.FirstAnswerMs)
	require.Equal(t, 10, *diagnostics.FirstFrameMs)
}
