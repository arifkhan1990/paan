package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Faculty = factory.New(func(fake *factory.Faker) models.Faculty {
	return models.Faculty{
		Name: fake.Sentence(),
		Slug: strings.ToLower(fake.Unique().Alphanumeric(10)),
	}
}).For("university", University)
