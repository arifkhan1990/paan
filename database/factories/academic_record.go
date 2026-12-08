package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AcademicRecord = factory.New(func(fake *factory.Faker) models.AcademicRecord {
	registration := "REG-" + fake.Unique().Alphanumeric(8)

	return models.AcademicRecord{
		RegistrationNumber: &registration,
	}
}).For("department", Department).For("programme", DegreeProgramme)
