//go:build unit

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAnthropicStreamingPreludeRejectsOversizeBeforeWriting(t *testing.T) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	payload := `data: {"type":"response.created","response":{"id":"resp_test","model":"gpt-5"}}` + "\n\n" +
		`data: {"type":"response.output_item.added","item":{"type":"function_call","call_id":"call_test","name":"` +
		strings.Repeat("x", openAIFirstOutputStageMaxBytes) + `"}}` + "\n\n"
	response := &http.Response{Header: make(http.Header), Body: io.NopCloser(strings.NewReader(payload))}
	s := &OpenAIGatewayService{}
	result, err := s.handleAnthropicStreamingResponse(response, c, rawChatCompletionsTestAccount(), "gpt-5", "gpt-5", "gpt-5", time.Now())
	require.ErrorIs(t, err, errOpenAIFirstOutputStageLimit)
	require.NotNil(t, result)
	require.False(t, result.ClientDisconnect)
	require.False(t, c.Writer.Written())
	require.Empty(t, recorder.Body.String())
}
