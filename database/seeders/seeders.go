package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Riley Reviewer"
		user.Email = "reviewer@example.com"
		user.Role = models.RoleReviewer
	}); err != nil {
		return err
	}

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Pat Publisher"
		user.Email = "publisher@example.com"
		user.Role = models.RolePublisher
	})

	return err
}
