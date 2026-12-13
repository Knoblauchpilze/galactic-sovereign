package mappers

import (
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driving/dtos"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
)

const (
	invalidFleetMission = models.FleetMission("")
)

func ToFleetOrder(
	dto dtos.FleetDtoRequest,
) (models.FleetOrder, error) {
	mission, err := toFleetMission(dto.Mission)
	if err != nil {
		return models.FleetOrder{}, err
	}

	req := models.FleetOrder{
		Mission: mission,
		Destination: models.Coordinate{
			// Should always be not nil as the API specs requires it
			// and it's enforced by the validator (in the controller)
			Galaxy:      *dto.Destination.Galaxy,
			SolarSystem: *dto.Destination.SolarSystem,
			Position:    *dto.Destination.Position,
		},
		Ships: toFleetShips(dto.Ships),
		Cargo: toFleetResources(dto.Resources),
	}

	return req, nil
}

func toFleetMission(mission dtos.FleetMissionDto) (models.FleetMission, error) {
	switch mission {
	case dtos.MissionColonize:
		return models.MissionColonize, nil
	case dtos.MissionTransport:
		return models.MissionTransport, nil
	default:
		return invalidFleetMission, ErrInvalidEnumMapping
	}
}

func toFleetShip(
	ship dtos.FleetShipDtoRequest,
) models.FleetShip {
	return models.FleetShip{
		Ship:  ship.Ship,
		Count: ship.Count,
	}
}

func toFleetShips(
	ships []dtos.FleetShipDtoRequest,
) []models.FleetShip {
	out := make([]models.FleetShip, 0, len(ships))

	for _, s := range ships {
		dto := toFleetShip(s)
		out = append(out, dto)
	}

	return out
}

func toFleetResource(
	resource dtos.FleetResourceDtoRequest,
) models.FleetResource {
	return models.FleetResource{
		Resource: resource.Resource,
		// Purposefully only allow integer amounts for fleets created externally.
		// This prevents strange logic to have to display non-integer resources
		// and generally expose the details of resource update to the consumers
		// of the API.
		Amount: float64(resource.Amount),
	}
}

func toFleetResources(
	resources []dtos.FleetResourceDtoRequest,
) []models.FleetResource {
	out := make([]models.FleetResource, 0, len(resources))

	for _, s := range resources {
		dto := toFleetResource(s)
		out = append(out, dto)
	}

	return out
}

func ToFleetResponse(fleet models.Fleet) dtos.FleetDtoResponse {
	return dtos.FleetDtoResponse{
		Id:      fleet.Id,
		Source:  fleet.Source,
		Mission: fleet.Mission,
		Destination: dtos.FleetDestinationDtoResponse{
			Galaxy:      fleet.Destination.Coordinate.Galaxy,
			SolarSystem: fleet.Destination.Coordinate.SolarSystem,
			Position:    fleet.Destination.Coordinate.Position,
			Target:      fleet.Destination.Target,
		},
		Schedule: dtos.FleetScheduleDtoResponse{
			ArrivalAt: fleet.Schedule.ArrivalAt,
			ReturnAt:  fleet.Schedule.ReturnAt,
			Status:    fleet.Schedule.Status,
		},
		CreatedAt: fleet.CreatedAt,
		UpdatedAt: fleet.UpdatedAt,
		Ships:     toFleetShipsResponse(fleet.Ships),
		Resources: toFleetResourcesResponse(fleet.Resources),
	}
}

func toFleetShipResponse(
	ship models.FleetShip,
) dtos.FleetShipDtoResponse {
	return dtos.FleetShipDtoResponse{
		Ship:  ship.Ship,
		Count: ship.Count,
	}
}

func toFleetShipsResponse(
	ships []models.FleetShip,
) []dtos.FleetShipDtoResponse {
	out := make([]dtos.FleetShipDtoResponse, 0, len(ships))

	for _, s := range ships {
		dto := toFleetShipResponse(s)
		out = append(out, dto)
	}

	return out
}

func toFleetResourceResponse(
	resource models.FleetResource,
) dtos.FleetResourceDtoResponse {
	return dtos.FleetResourceDtoResponse{
		Resource: resource.Resource,
		Amount:   resource.Amount,
	}
}

func toFleetResourcesResponse(
	resources []models.FleetResource,
) []dtos.FleetResourceDtoResponse {
	out := make([]dtos.FleetResourceDtoResponse, 0, len(resources))

	for _, r := range resources {
		dto := toFleetResourceResponse(r)
		out = append(out, dto)
	}

	return out
}

func ToFleetsResponse(fleets []models.Fleet) []dtos.FleetDtoResponse {
	out := make([]dtos.FleetDtoResponse, 0, len(fleets))

	for _, f := range fleets {
		dto := ToFleetResponse(f)
		out = append(out, dto)
	}

	return out
}
