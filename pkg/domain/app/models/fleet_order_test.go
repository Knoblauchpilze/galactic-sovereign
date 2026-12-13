package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnit_FleetOrder_ValidateCargo(t *testing.T) {
	t.Run("allows cargo when ships can hold it", func(t *testing.T) {
		order := FleetOrder{
			Ships: []FleetShip{
				{Ship: lightFighterId, Count: 2},
				{Ship: smallCargoId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 30},
				{Resource: crystalResourceId, Amount: 50},
			},
		}

		ships := []Ship{
			{Id: lightFighterId, Cargo: 50},
			{Id: smallCargoId, Cargo: 10},
		}

		actual := order.ValidateCargo(ships)

		assert.True(t, actual)
	})

	t.Run("allows multiple resources in a single ship", func(t *testing.T) {
		order := FleetOrder{
			Ships: []FleetShip{
				{Ship: lightFighterId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 30},
				{Resource: crystalResourceId, Amount: 50},
			},
		}

		ships := []Ship{
			{Id: lightFighterId, Cargo: 500},
		}

		actual := order.ValidateCargo(ships)

		assert.True(t, actual)
	})

	t.Run("allows single resource in a multiple ship", func(t *testing.T) {
		order := FleetOrder{
			Ships: []FleetShip{
				{Ship: lightFighterId, Count: 1},
				{Ship: smallCargoId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 98},
			},
		}

		ships := []Ship{
			{Id: lightFighterId, Cargo: 50},
			{Id: smallCargoId, Cargo: 60},
		}

		actual := order.ValidateCargo(ships)

		assert.True(t, actual)
	})

	t.Run("allows cargo when it fills up exactly the available space", func(t *testing.T) {
		order := FleetOrder{
			Ships: []FleetShip{
				{Ship: lightFighterId, Count: 1},
				{Ship: smallCargoId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 35},
				{Resource: crystalResourceId, Amount: 75},
			},
		}

		ships := []Ship{
			{Id: lightFighterId, Cargo: 50},
			{Id: smallCargoId, Cargo: 60},
		}

		actual := order.ValidateCargo(ships)

		assert.True(t, actual)
	})

	t.Run("rejects cargo when too big", func(t *testing.T) {
		order := FleetOrder{
			Ships: []FleetShip{
				{Ship: lightFighterId, Count: 1},
				{Ship: smallCargoId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 36},
				{Resource: crystalResourceId, Amount: 75},
			},
		}

		ships := []Ship{
			{Id: lightFighterId, Cargo: 50},
			{Id: smallCargoId, Cargo: 60},
		}

		actual := order.ValidateCargo(ships)

		assert.False(t, actual)
	})
}

// func (o FleetOrder) ValidateCargo(ships []Ship) bool {
// 	temp := make(map[uuid.UUID]int)
// 	for _, s := range ships {
// 		temp[s.Id] = s.Cargo
// 	}

// 	var totalAllowedCargo int
// 	for _, ship := range o.Ships {
// 		cargo := temp[ship.Ship]
// 		totalAllowedCargo += cargo
// 	}

// 	var totalRequestedCargo int
// 	for _, cargo := range o.Cargo {
// 		totalRequestedCargo += int(cargo.Amount)
// 	}

// 	return totalRequestedCargo <= totalAllowedCargo
// }
