package coachllm

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
)

func laravelTestContext(t *testing.T) context.Context {
	t.Helper()
	cfg := laraveltest.Config()
	cfg.Database.URL = "sqlite::memory:"
	return laraveltest.New(t, laravel.Options{
		Config:  cfg,
		Drivers: []db.Driver{sqlite.Driver},
	}, laraveltest.Env(map[string]string{
		"APP_ENV":           "testing",
		"OTEL_SDK_DISABLED": "true",
		"DATABASE_URL":      "sqlite::memory:",
	})).Context()
}
