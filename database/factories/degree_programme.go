package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var DegreeProgramme = factory.New(func(fake *factory.Faker) models.DegreeProgramme {
	return models.DegreeProgramme{
		Name:  "Programme " + fake.Unique().Alphanumeric(6),
		Level: models.DegreeLevelUndergraduate,
	}
}).For("department", Department)
