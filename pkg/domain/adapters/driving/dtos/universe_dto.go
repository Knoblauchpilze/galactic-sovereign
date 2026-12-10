package dtos

import (
	"time"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/google/uuid"
)

type UniverseDtoRequest struct {
	Name     string             `json:"name" example:"aquarius" binding:"required"`
	Topology TopologyDtoRequest `json:"topology" binding:"required"`
}

type TopologyDtoRequest struct {
	Galaxies     *int `json:"galaxies" binding:"required,gt=0" minimum:"0"`
	SolarSystems *int `json:"solar_systems" binding:"required,gt=0" minimum:"0"`
	Orbits       *int `json:"orbits" binding:"required,gt=0" minimum:"0"`
}

type UniverseDtoResponse struct {
	Id   uuid.UUID `json:"id" format:"uuid" binding:"required"`
	Name string    `json:"name" example:"oberon" binding:"required"`

	CreatedAt time.Time `json:"created_at" format:"date-time" binding:"required"`

	Topology TopologyDtoResponse `json:"topology" binding:"required"`

	Resources []ResourceDtoResponse `json:"resources" binding:"required"`
	Buildings []BuildingDtoResponse `json:"buildings" binding:"required"`
	Ships     []ShipDtoResponse     `json:"ships" binding:"required"`
}

type TopologyDtoResponse struct {
	Galaxies     int `json:"galaxies" binding:"required" minimum:"0"`
	SolarSystems int `json:"solar_systems" binding:"required" minimum:"0"`
	Orbits       int `json:"orbits" binding:"required" minimum:"0"`
}

type ResourceDtoResponse struct {
	Id   uuid.UUID `json:"id" format:"uuid" binding:"required"`
	Name string    `json:"name" example:"metal" binding:"required"`

	StartAmount     int `json:"start_amount" binding:"required" minimum:"0"`
	StartProduction int `json:"start_production" binding:"required" minimum:"0"`
	StartStorage    int `json:"start_storage" binding:"required" minimum:"0"`

	BuildingBuildTimeHoursPerUnit float64 `json:"building_build_time_hours_per_unit" binding:"required" minimum:"0"`
	ShipyardBuildTimeHoursPerUnit float64 `json:"shipyard_build_time_hours_per_unit" binding:"required" minimum:"0"`

	CreatedAt time.Time `json:"created_at" format:"date-time" binding:"required"`
}

type BuildingDtoResponse struct {
	Id        uuid.UUID `json:"id" format:"uuid" binding:"required"`
	Name      string    `json:"name" example:"metal mine" binding:"required"`
	CreatedAt time.Time `json:"created_at" format:"date-time" binding:"required"`

	Costs       []BuildingCostDtoResponse               `json:"costs" binding:"required"`
	Productions []BuildingResourceProductionDtoResponse `json:"productions" binding:"required"`
	Storages    []BuildingResourceStorageDtoResponse    `json:"storages" binding:"required"`
	ShipSpeedup *BuildingShipSpeedupDtoResponse         `json:"ship_speedup,omitempty"`
}

type BuildingCostDtoResponse struct {
	Resource uuid.UUID `json:"resource" format:"uuid" binding:"required"`
	Cost     int       `json:"cost" binding:"required"`
	Progress float64   `json:"progress" binding:"required"`
}

type BuildingResourceProductionDtoResponse struct {
	Resource uuid.UUID `json:"resource" format:"uuid" binding:"required"`
	Base     int       `json:"base" binding:"required"`
	Progress float64   `json:"progress" binding:"required"`
}

type BuildingResourceStorageDtoResponse struct {
	Resource uuid.UUID `json:"resource" format:"uuid" binding:"required"`
	Base     int       `json:"base" binding:"required"`
	Scale    float64   `json:"scale" binding:"required"`
	Progress float64   `json:"progress" binding:"required"`
}

type BuildingShipSpeedupDtoResponse struct {
	Scaling  models.ScalingMode `json:"scaling" binding:"required"`
	Base     float64            `json:"base" binding:"required"`
	Progress float64            `json:"progress" binding:"required"`
}

type ShipDtoResponse struct {
	Id        uuid.UUID `json:"id" format:"uuid" binding:"required"`
	Name      string    `json:"name" example:"light fighter" binding:"required"`
	CreatedAt time.Time `json:"created_at" format:"date-time" binding:"required"`

	BaseSpeed            int                                  `json:"base_speed" binding:"required" minimum:"1"`
	Cargo                int                                  `json:"cargo" binding:"required" minimum:"0"`
	Costs                []ShipCostDtoResponse                `json:"costs" binding:"required"`
	BuildingRequirements []ShipBuildingRequirementDtoResponse `json:"building_requirements" binding:"required"`
}

type ShipCostDtoResponse struct {
	Resource uuid.UUID `json:"resource" format:"uuid" binding:"required"`
	Cost     int       `json:"cost" binding:"required"`
}

type ShipBuildingRequirementDtoResponse struct {
	Building uuid.UUID `json:"building" format:"uuid" binding:"required"`
	Level    int       `json:"level" binding:"required"`
}
