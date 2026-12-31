package seeders

import (
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(context.Context) error {
	return nil
}
