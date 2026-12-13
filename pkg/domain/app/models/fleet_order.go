package models

import "github.com/google/uuid"

type FleetOrder struct {
	Mission     FleetMission
	Destination Coordinate
	Ships       []FleetShip
	Cargo       []FleetResource
}

func (o FleetOrder) ValidateCargo(ships []Ship) bool {
	temp := make(map[uuid.UUID]int)
	for _, s := range ships {
		temp[s.Id] = s.Cargo
	}

	var totalAllowedCargo int
	for _, ship := range o.Ships {
		cargo := temp[ship.Ship]
		totalAllowedCargo += ship.Count * cargo
	}

	var totalRequestedCargo int
	for _, cargo := range o.Cargo {
		totalRequestedCargo += int(cargo.Amount)
	}

	return totalRequestedCargo <= totalAllowedCargo
}
