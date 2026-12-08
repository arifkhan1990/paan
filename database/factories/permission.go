package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Permission = factory.New(func(fake *factory.Faker) models.Permission {
	return models.Permission{
		Name:        "perm." + fake.Unique().Alphanumeric(8),
		DisplayName: fake.Sentence(),
		Group:       "test",
	}
})
