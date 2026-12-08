package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Department = factory.New(func(fake *factory.Faker) models.Department {
	return models.Department{
		Name: "Department of " + fake.Sentence(),
		Slug: strings.ToLower(fake.Unique().Alphanumeric(10)),
	}
}).For("faculty", Faculty)
