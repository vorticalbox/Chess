package coachllm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type openAIReasoningContextKey struct{}

// WithOpenAIReasoning marks ctx so the production RoundTripper rewrites
// Chat Completions bodies even when the JSON model name is not an
// o1*/o3*/o4*/gpt-5* identifier. Chat uses this for LLM_REASONING_MODEL=1.
func WithOpenAIReasoning(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, openAIReasoningContextKey{}, true)
}

func openAIReasoningFromContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	marked, _ := ctx.Value(openAIReasoningContextKey{}).(bool)
	return marked
}

// openaiReasoningRoundTripper is the production Chat transport wrapper.
// Laravel Go's OpenAI-compatible driver still writes max_tokens (and may
// write temperature) on reasoning models; this RoundTripper rewrites those
// POST /chat/completions bodies before they leave the process.
type openaiReasoningRoundTripper struct {
	base http.RoundTripper
}

func newOpenAIReasoningRoundTripper(base http.RoundTripper) *openaiReasoningRoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &openaiReasoningRoundTripper{base: base}
}

func (t *openaiReasoningRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if t == nil {
		return http.DefaultTransport.RoundTrip(req)
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	if !shouldInspectReasoningRequest(req) {
		return base.RoundTrip(req)
	}

	body, err := consumeRequestBody(req)
	if err != nil {
		return nil, err
	}
	rewritten, changed := rewriteReasoningChatBody(req.Context(), body)
	out := req.Clone(req.Context())
	if !changed {
		restoreRequestBody(out, body)
		return base.RoundTrip(out)
	}

	restoreRequestBody(out, rewritten)
	out.Header.Set("Content-Length", strconv.Itoa(len(rewritten)))
	out.Header.Del("Transfer-Encoding")
	out.TransferEncoding = nil
	return base.RoundTrip(out)
}

func shouldInspectReasoningRequest(req *http.Request) bool {
	if req == nil || req.URL == nil {
		return false
	}
	if req.Method != http.MethodPost {
		return false
	}
	return strings.HasSuffix(req.URL.Path, "/chat/completions")
}

func consumeRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil {
		return nil, nil
	}
	body, err := io.ReadAll(req.Body)
	closeErr := req.Body.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return body, nil
}

func restoreRequestBody(req *http.Request, body []byte) {
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
}

func rewriteReasoningChatBody(ctx context.Context, body []byte) ([]byte, bool) {
	if len(bytes.TrimSpace(body)) == 0 {
		return body, false
	}

	var payload map[string]any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&payload); err != nil {
		return body, false
	}

	if !openAIReasoningFromContext(ctx) && !jsonModelIsOpenAIReasoning(payload["model"]) {
		return body, false
	}

	if _, hasCompletion := payload["max_completion_tokens"]; !hasCompletion {
		if maxTokens, ok := payload["max_tokens"]; ok {
			payload["max_completion_tokens"] = maxTokens
		}
	}
	delete(payload, "max_tokens")
	delete(payload, "temperature")

	rewritten, err := json.Marshal(payload)
	if err != nil {
		return body, false
	}
	return rewritten, true
}

func jsonModelIsOpenAIReasoning(model any) bool {
	name, ok := model.(string)
	if !ok {
		return false
	}
	return isOpenAIReasoningModelName(name)
}

// isOpenAIReasoningModelName matches the OpenAI reasoning prefixes from the
// adapter spec. Slice B owns the exported IsOpenAIReasoningModel helper;
// this copy keeps the RoundTripper independent of that parallel slice.
func isOpenAIReasoningModelName(model string) bool {
	name := strings.ToLower(strings.TrimSpace(model))
	name = strings.TrimPrefix(name, "openai/")
	return strings.HasPrefix(name, "o1") ||
		strings.HasPrefix(name, "o3") ||
		strings.HasPrefix(name, "o4") ||
		strings.HasPrefix(name, "gpt-5")
}
