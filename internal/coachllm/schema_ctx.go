package coachllm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"go.laravel.com/ai"
)

type jsonSchemaContextKey struct{}

type publishedSchema struct {
	schema ai.Schema
}

// schemaConstructMu serializes Output[dynamicJSONSchema] construction so two
// concurrent Chat calls cannot overwrite each other's published schema.
// ai.SchemaProvider.Schema takes no context, and MustSchemaOf instantiates a
// zero value, so the request schema is published here for that call.
var (
	schemaConstructMu   sync.Mutex
	publishedJSONSchema atomic.Pointer[publishedSchema]
)

// withJSONSchema stores a parsed JSON Schema on ctx so Chat can recover it
// after SDK construction. SchemaProvider still reads the published copy
// because Schema() cannot see ctx.
func withJSONSchema(ctx context.Context, schema ai.Schema) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, jsonSchemaContextKey{}, schema)
}

func jsonSchemaFromContext(ctx context.Context) (ai.Schema, bool) {
	if ctx == nil {
		return ai.Schema{}, false
	}
	schema, ok := ctx.Value(jsonSchemaContextKey{}).(ai.Schema)
	return schema, ok
}

func publishJSONSchema(schema ai.Schema) func() {
	schemaConstructMu.Lock()
	publishedJSONSchema.Store(&publishedSchema{schema: schema})
	return func() {
		publishedJSONSchema.Store(nil)
		schemaConstructMu.Unlock()
	}
}

func currentPublishedJSONSchema() (ai.Schema, bool) {
	published := publishedJSONSchema.Load()
	if published == nil {
		return ai.Schema{}, false
	}
	return published.schema, true
}

// dynamicJSONSchema implements ai.SchemaProvider so a runtime Chat JSONSchema
// can be attached through ai.Prompt(...).Output[dynamicJSONSchema]().
// Laravel Go v0.7.0 SchemaProvider is Schema() ai.Schema with no arguments.
type dynamicJSONSchema struct{}

// Schema returns the schema Chat published for this Output construction.
// The zero-value instance created by MustSchemaOf cannot carry request state.
func (dynamicJSONSchema) Schema() ai.Schema {
	if schema, ok := currentPublishedJSONSchema(); ok {
		return schema
	}
	return ai.Schema{
		Name: "coach_output",
		Raw:  map[string]any{"type": "object"},
	}
}

func parseJSONSchema(raw json.RawMessage) (ai.Schema, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ai.Schema{}, fmt.Errorf("coachllm: JSON schema is empty")
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ai.Schema{}, fmt.Errorf("coachllm: JSON schema: %w", err)
	}
	if len(decoded) == 0 {
		return ai.Schema{}, fmt.Errorf("coachllm: JSON schema is empty")
	}

	name := "coach_output"
	if n, ok := decoded["name"].(string); ok && strings.TrimSpace(n) != "" {
		name = strings.TrimSpace(n)
	} else if n, ok := decoded["title"].(string); ok && strings.TrimSpace(n) != "" {
		name = strings.TrimSpace(n)
	}

	return ai.Schema{Name: name, Raw: decoded}, nil
}
