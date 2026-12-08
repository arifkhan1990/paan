package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Role = factory.New(func(fake *factory.Faker) models.Role {
	return models.Role{
		Name:        "role_" + fake.Unique().Alphanumeric(8),
		DisplayName: fake.Sentence(),
	}
})
