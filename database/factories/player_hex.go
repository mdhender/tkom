package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PlayerHex = factory.New(func(_ *factory.Faker) models.PlayerHex {
	return models.PlayerHex{Terrain: models.Plains, LastSeenTurn: 1}
})
