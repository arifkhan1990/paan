package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var MembershipType = factory.New(func(fake *factory.Faker) models.MembershipType {
	return models.MembershipType{
		Name: "Membership " + fake.Unique().Alphanumeric(6),
		Code: "type_" + fake.Unique().Alphanumeric(8),
	}
})
