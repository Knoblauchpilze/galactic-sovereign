package models

type FleetOrder struct {
	Mission     FleetMission
	Destination Coordinate
	Ships       []FleetShip
	Cargo       []FleetResource
}

func (o FleetOrder) ValidateCargo(_ []Ship) bool {
	// TODO: Implement this
	return true
}
