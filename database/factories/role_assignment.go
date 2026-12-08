package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var RoleAssignment = factory.New(func(_ *factory.Faker) models.RoleAssignment {
	return models.RoleAssignment{}
}).For("user", User).For("role", Role)
