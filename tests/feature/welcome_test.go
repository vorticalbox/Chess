package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"github.com/vorticalbox/chess/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}
