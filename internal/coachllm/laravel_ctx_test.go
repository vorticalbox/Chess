package coachllm

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

func laravelTestContext(t *testing.T) context.Context {
	t.Helper()
	return laraveltest.New(t, laravel.Options{}, laraveltest.Env(map[string]string{
		"APP_ENV":           "testing",
		"OTEL_SDK_DISABLED": "true",
	})).Context()
}
