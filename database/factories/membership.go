package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Membership = factory.New(func(fake *factory.Faker) models.Membership {
	memberNumber := "PAAN-" + fake.Unique().Alphanumeric(8)

	return models.Membership{
		MemberNumber: &memberNumber,
	}
}).For("user", User).For("type", MembershipType)
