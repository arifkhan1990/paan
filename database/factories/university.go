package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var University = factory.New(func(fake *factory.Faker) models.University {
	return models.University{
		Name:    fake.Company(),
		Slug:    strings.ToLower(fake.Unique().Alphanumeric(10)),
		Country: fake.CountryCode(),
	}
})
