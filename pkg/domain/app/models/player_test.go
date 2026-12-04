package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUnit_Player_CreateHomeworld(t *testing.T) {
	t.Run("creates a homeworld belonging to the player", func(t *testing.T) {
		universe := sampleUniverse()
		player := Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: universe.Id,
			Name:     "player",
			Version:  0,
			Planets:  []PlayerPlanet{},
		}

		actual := player.CreateHomeworld(universe, t1)

		expected := Planet{
			Id:         actual.Id,
			Player:     player.Id,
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
		assertCoordinateAreWithinRange(t, player.Planets[0].Coordinate, universe.Topology)

		expectedPlayer := Player{
			Id:        player.Id,
			ApiUser:   player.ApiUser,
			Universe:  player.Universe,
			Name:      player.Name,
			CreatedAt: player.CreatedAt,
			Version:   1,
			Homeworld: actual.Id,
			Planets: []PlayerPlanet{
				{
					Id:         actual.Id,
					Name:       actual.Name,
					Coordinate: actual.Coordinate,
				},
			},
		}
		assert.Equal(t, expectedPlayer, player)
	})

	t.Run("assigns planet when slice is nil", func(t *testing.T) {
		universe := sampleUniverse()
		player := Player{
			Id:      uuid.New(),
			Version: 0,
			Planets: nil,
		}

		actual := player.CreateHomeworld(universe, t1)

		assert.Equal(t, player.Id, actual.Player)
		assert.True(t, actual.Homeworld)
		assert.Equal(t, "homeworld", actual.Name)
		assert.Equal(t, actual.Id, player.Homeworld)

		assert.Len(t, player.Planets, 1)
		assert.Equal(t, 1, player.Version)
		assert.Equal(t, actual.Id, player.Planets[0].Id)
		assert.Equal(t, actual.Name, player.Planets[0].Name)
		assertCoordinateAreWithinRange(t, player.Planets[0].Coordinate, universe.Topology)
	})
}

func TestUnit_Player_Colonize(t *testing.T) {
	u := sampleUniverse()

	t.Run("creates a planet belonging to the player", func(t *testing.T) {
		p := Player{
			Id:        uuid.New(),
			Homeworld: uuid.New(),
			Planets:   []PlayerPlanet{},
		}

		actual := p.Colonize(u, t1)

		assert.Equal(t, p.Id, actual.Player)
		assert.False(t, actual.Homeworld)
		assert.Equal(t, "colony", actual.Name)
		assert.NotEqual(t, actual.Id, p.Homeworld)

		assert.Len(t, p.Planets, 1)
		assert.Equal(t, actual.Id, p.Planets[0].Id)
		assert.Equal(t, actual.Name, p.Planets[0].Name)
		assertCoordinateAreWithinRange(t, p.Planets[0].Coordinate, u.Topology)
	})

	t.Run("assigns planet when slice is nil", func(t *testing.T) {
		p := Player{
			Id:        uuid.New(),
			Homeworld: uuid.New(),
			Planets:   nil,
		}

		actual := p.Colonize(u, t1)

		assert.Equal(t, p.Id, actual.Player)
		assert.False(t, actual.Homeworld)
		assert.Equal(t, "colony", actual.Name)
		assert.NotEqual(t, actual.Id, p.Homeworld)

		assert.Len(t, p.Planets, 1)
		assert.Equal(t, actual.Id, p.Planets[0].Id)
		assert.Equal(t, actual.Name, p.Planets[0].Name)
		assertCoordinateAreWithinRange(t, p.Planets[0].Coordinate, u.Topology)
	})

	t.Run("assigns planet when multiple planets already exist", func(t *testing.T) {
		homeworld := PlayerPlanet{
			Id:   uuid.New(),
			Name: "homeworld",
			Coordinate: Coordinate{Galaxy: 2,
				SolarSystem: 12,
				Position:    14,
			},
		}

		p := Player{
			Id:        uuid.New(),
			Homeworld: homeworld.Id,
			Planets:   []PlayerPlanet{homeworld},
		}

		actual := p.Colonize(u, t1)

		assert.Equal(t, p.Id, actual.Player)
		assert.False(t, actual.Homeworld)
		assert.Equal(t, "colony", actual.Name)
		assert.NotEqual(t, actual.Id, p.Homeworld)

		assert.Len(t, p.Planets, 2)
		assert.Equal(t, homeworld, p.Planets[0])
		assert.Equal(t, actual.Id, p.Planets[1].Id)
		assert.Equal(t, actual.Name, p.Planets[1].Name)
		assertCoordinateAreWithinRange(t, p.Planets[1].Coordinate, u.Topology)
	})
}

func assertCoordinateAreWithinRange(
	t *testing.T,
	actual Coordinate,
	topology UniverseTopology,
) {
	t.Helper()

	assert.GreaterOrEqual(t, actual.Galaxy, 0, "Galaxy is not within bounds: %v, %v", actual, topology)
	assert.Less(t, actual.Galaxy, topology.Galaxies, "Galaxy is not within bounds: %v, %v", actual, topology)
	assert.GreaterOrEqual(t, actual.SolarSystem, 0, "Solar system is not within bounds: %v, %v", actual, topology)
	assert.Less(t, actual.SolarSystem, topology.SolarSystems, "Solar system is not within bounds: %v, %v", actual, topology)
	assert.GreaterOrEqual(t, actual.Position, 0, "Orbit is not within bounds: %v, %v", actual, topology)
	assert.Less(t, actual.Position, topology.Orbits, "Orbit is not within bounds: %v, %v", actual, topology)
}
