package coachllm

import "context"

// FakeCoachLLM is a test double for CoachLLM. Chat calls ChatFn when set;
// otherwise it returns an error. ListModels returns Models or a single
// DefaultModel entry. DefaultModel returns Default when set.
type FakeCoachLLM struct {
	ChatFn       func(context.Context, ChatRequest) (ChatResponse, error)
	ListModelsFn func(context.Context) ([]ModelInfo, error)
	Models       []ModelInfo
	Default      string
}

// NewFakeCoachLLM returns a FakeCoachLLM whose Chat always fails with
// "offline" unless ChatFn is configured.
func NewFakeCoachLLM() *FakeCoachLLM {
	return &FakeCoachLLM{Default: "fake-model"}
}

func (f *FakeCoachLLM) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if f != nil && f.ChatFn != nil {
		return f.ChatFn(ctx, req)
	}
	return ChatResponse{}, errOffline
}

func (f *FakeCoachLLM) ListModels(ctx context.Context) ([]ModelInfo, error) {
	if f != nil && f.ListModelsFn != nil {
		return f.ListModelsFn(ctx)
	}
	if f != nil && len(f.Models) > 0 {
		return append([]ModelInfo(nil), f.Models...), nil
	}
	if f != nil && f.Default != "" {
		return []ModelInfo{{Name: f.Default, ID: f.Default}}, nil
	}
	return []ModelInfo{{Name: "fake-model", ID: "fake-model"}}, nil
}

func (f *FakeCoachLLM) DefaultModel() string {
	if f != nil && f.Default != "" {
		return f.Default
	}
	return "fake-model"
}

var errOffline = &offlineError{}

type offlineError struct{}

func (e *offlineError) Error() string { return "coachllm: offline" }