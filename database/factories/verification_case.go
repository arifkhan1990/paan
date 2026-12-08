package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var VerificationCase = factory.New(func(_ *factory.Faker) models.VerificationCase {
	return models.VerificationCase{}
}).For("user", User)
