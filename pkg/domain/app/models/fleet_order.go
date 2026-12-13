package models

type FleetOrder struct {
	Mission     FleetMission
	Destination Coordinate
	Ships       []FleetShip
	Cargo       []FleetResource
}

func (o FleetOrder) ValidateCargo(ships []Ship) bool {
	var totalAllowedCargo int
	for _, ship := range ships {
		totalAllowedCargo += ship.Cargo
	}

	var totalRequestedCargo int
	for _, cargo := range o.Cargo {
		totalRequestedCargo += int(cargo.Amount)
	}

	return totalRequestedCargo <= totalAllowedCargo
}
