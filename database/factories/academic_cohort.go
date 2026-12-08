package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AcademicCohort = factory.New(func(fake *factory.Faker) models.AcademicCohort {
	return models.AcademicCohort{
		Label:     "Batch " + fake.Unique().Alphanumeric(6),
		StartYear: 2020,
	}
}).For("department", Department)
