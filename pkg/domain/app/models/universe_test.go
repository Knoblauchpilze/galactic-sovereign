package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

var (
	metalResourceId   = uuid.MustParse("b4419b6b-b3bf-4576-aa92-055283addbc8")
	crystalResourceId = uuid.MustParse("cd2ac9aa-9968-4ff5-b746-88f1f810fbb3")
)

func TestUnit_Universe_CreatePlanet(t *testing.T) {
	playerId := uuid.New()

	t.Run("creates a homeworld belonging to the player", func(t *testing.T) {
		universe := sampleUniverse()

		actual := universe.CreatePlanet(playerId, t1, true)

		expected := Planet{
			Id:         actual.Id,
			Player:     playerId,
			Name:       "homeworld",
			Homeworld:  true,
			Coordinate: actual.Coordinate,
			Fields:     actual.Fields,
			CreatedAt:  t1,
			UpdatedAt:  t1,
			Version:    0,
			Resources: []PlanetResource{
				{
					Resource: universe.Resources[0].Id,
					Amount:   float64(universe.Resources[0].StartAmount),
				},
				{
					Resource: universe.Resources[1].Id,
					Amount:   float64(universe.Resources[1].StartAmount),
				},
			},
			Storages: []PlanetResourceStorage{
				{
					Resource: universe.Resources[0].Id,
					Storage:  universe.Resources[0].StartStorage,
				},
				{
					Resource: universe.Resources[1].Id,
					Storage:  universe.Resources[1].StartStorage,
				},
			},
			Productions: []PlanetResourceProduction{
				{
					Resource:   universe.Resources[0].Id,
					Production: universe.Resources[0].StartProduction,
				},
				{
					Resource:   universe.Resources[1].Id,
					Production: universe.Resources[1].StartProduction,
				},
			},
			Buildings: []PlanetBuilding{
				{
					Building: universe.Buildings[0].Id,
					Level:    0,
				},
				{
					Building: universe.Buildings[1].Id,
					Level:    0,
				},
			},
			Ships: []PlanetShip{
				{
					Ship:  universe.Ships[0].Id,
					Count: 0,
				},
				{
					Ship:  universe.Ships[1].Id,
					Count: 0,
				},
			},
			BuildingAction: nil,
			ShipActions:    nil,
		}
		assert.Equal(t, expected, actual)
		assertCoordinateAreWithinRange(t, actual.Coordinate, universe.Topology)
	})

	t.Run("creates a colony belonging to the player", func(t *testing.T) {
		universe := sampleUniverse()

		actual := universe.CreatePlanet(playerId, t1, false)

		expected := Planet{
			Id:         actual.Id,
			Player:     playerId,
			Name:       "colony",
			Homeworld:  false,
			Coordinate: actual.Coordinate,
			Fields:     actual.Fields,
			CreatedAt:  t1,
			UpdatedAt:  t1,
			Version:    0,
			Resources: []PlanetResource{
				{
					Resource: universe.Resources[0].Id,
					Amount:   float64(universe.Resources[0].StartAmount),
				},
				{
					Resource: universe.Resources[1].Id,
					Amount:   float64(universe.Resources[1].StartAmount),
				},
			},
			Storages: []PlanetResourceStorage{
				{
					Resource: universe.Resources[0].Id,
					Storage:  universe.Resources[0].StartStorage,
				},
				{
					Resource: universe.Resources[1].Id,
					Storage:  universe.Resources[1].StartStorage,
				},
			},
			Productions: []PlanetResourceProduction{
				{
					Resource:   universe.Resources[0].Id,
					Production: universe.Resources[0].StartProduction,
				},
				{
					Resource:   universe.Resources[1].Id,
					Production: universe.Resources[1].StartProduction,
				},
			},
			Buildings: []PlanetBuilding{
				{
					Building: universe.Buildings[0].Id,
					Level:    0,
				},
				{
					Building: universe.Buildings[1].Id,
					Level:    0,
				},
			},
			Ships: []PlanetShip{
				{
					Ship:  universe.Ships[0].Id,
					Count: 0,
				},
				{
					Ship:  universe.Ships[1].Id,
					Count: 0,
				},
			},
			BuildingAction: nil,
			ShipActions:    nil,
		}
		assert.Equal(t, expected, actual)
		assertCoordinateAreWithinRange(t, actual.Coordinate, universe.Topology)
	})

	t.Run("creates a planet at a free spot", func(t *testing.T) {
		u := sampleUniverse()
		u.OccupancyMap = OccupancyMap{
			Topology: UniverseTopology{
				Galaxies:     1,
				SolarSystems: 1,
				Orbits:       2,
			},
			UsedSlots: map[Coordinate]uuid.UUID{
				{Galaxy: 0, SolarSystem: 0, Position: 1}: uuid.New(),
			},
		}

		actual := u.CreatePlanet(playerId, t1, false)

		expected := Coordinate{
			Galaxy:      0,
			SolarSystem: 0,
			Position:    0,
		}
		assert.Equal(t, expected, actual.Coordinate)
		assert.Equal(t, u.OccupancyMap.UsedSlots[expected], actual.Id)
	})
}

func TestUnit_Universe_ValidCoordinates(t *testing.T) {
	t.Run("returns false when galaxy is negative", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: -5, SolarSystem: 1, Position: 2}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns false when galaxy is out of bounds", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 3, SolarSystem: 1, Position: 2}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns false when solar system is negative", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 0, SolarSystem: -1, Position: 2}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns false when solar system is out of bounds", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 0, SolarSystem: 3, Position: 2}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns false when position is negative", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 0, SolarSystem: 1, Position: -29}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns false when position is out of bounds", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 0, SolarSystem: 1, Position: 3}
		valid := u.ValidCoordinates(coord)

		assert.False(t, valid)
	})

	t.Run("returns true when position is within bounds", func(t *testing.T) {
		u := Universe{
			Topology: UniverseTopology{Galaxies: 1, SolarSystems: 2, Orbits: 3},
		}

		coord := Coordinate{Galaxy: 0, SolarSystem: 1, Position: 2}
		valid := u.ValidCoordinates(coord)

		assert.True(t, valid)
	})
}

func sampleResources() []Resource {
	return []Resource{
		{
			Id:              metalResourceId,
			StartAmount:     145,
			StartStorage:    123,
			StartProduction: 985,
		},
		{
			Id:              crystalResourceId,
			StartAmount:     325,
			StartStorage:    421,
			StartProduction: 752,
		},
	}
}

func sampleBuildings() []Building {
	return []Building{
		{
			Id: uuid.New(),
			Costs: []BuildingCost{
				{
					Resource: metalResourceId,
					Cost:     550,
					Progress: 26.4,
				},
			},
		},
		{
			Id: uuid.New(),
			Storages: []BuildingResourceStorage{
				{
					Resource: metalResourceId,
					Scale:    1500.0,
					Progress: 26.4,
				},
			},
			ShipSpeedup: &BuildingShipSpeedup{
				Scaling:  LinearScaling,
				Base:     12.0,
				Progress: 26.0,
			},
		},
	}
}

func sampleShips() []Ship {
	return []Ship{
		{
			Id: uuid.New(),
			Costs: []ShipCost{
				{
					Resource: metalResourceId,
					Cost:     987,
				},
			},
		},
		{
			Id: uuid.New(),
			Costs: []ShipCost{
				{
					Resource: crystalResourceId,
					Cost:     1234,
				},
			},
		},
	}
}

func sampleOccupancyMap() OccupancyMap {
	return OccupancyMap{
		Topology: UniverseTopology{
			Galaxies:     5,
			SolarSystems: 281,
			Orbits:       26,
		},
		UsedSlots: make(map[Coordinate]uuid.UUID),
	}
}

func sampleUniverse() Universe {
	occupancyMap := sampleOccupancyMap()
	return Universe{
		Id:           uuid.New(),
		Topology:     occupancyMap.Topology,
		Resources:    sampleResources(),
		Buildings:    sampleBuildings(),
		Ships:        sampleShips(),
		OccupancyMap: occupancyMap,
	}
}
