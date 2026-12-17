package internal

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driving/dtos"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIT_Server(t *testing.T) {
	t.Run("create a player and assert homeworld properties", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)
		assert.Equal(t, oberonUniverseId, player.Universe)
		assert.Equal(t, "test-player", player.Name)
		assert.Len(t, player.Planets, 1)
		assert.Equal(t, player.Homeworld, player.Planets[0].Id)
		assert.Equal(t, "homeworld", player.Planets[0].Name)

		// Get the homeworld and assert basic properties
		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		assert.True(t, homeworld.Homeworld)
		assert.Equal(t, "homeworld", homeworld.Name)
		assert.Equal(t, player.Id, homeworld.Player)
		assert.Len(t, homeworld.Resources, 3)
		assert.Len(t, homeworld.Buildings, 7)
		assert.Nil(t, homeworld.BuildingAction)
	})

	t.Run("create a building action and cancel it", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)
		assert.Equal(t, oberonUniverseId, player.Universe)
		assert.Equal(t, "test-player", player.Name)
		assert.Len(t, player.Planets, 1)
		assert.Equal(t, player.Homeworld, player.Planets[0].Id)
		assert.Equal(t, "homeworld", player.Planets[0].Name)

		// Create a building action on the planet
		actionReq := dtos.BuildingActionDtoRequest{
			Building: metalMineId,
		}
		action := doPost[dtos.BuildingActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "actions"), actionReq,
		)
		assert.Equal(t, metalMineId, action.Building)
		assert.Len(t, action.Costs, 2)
		assert.Len(t, action.Productions, 1)
		assert.Empty(t, action.Storages)

		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		require.NotNil(t, homeworld.BuildingAction)
		assert.Equal(t, action, *homeworld.BuildingAction)

		// Cancel the building action
		doDelete(t, urlFor(baseUrl, "planets", homeworld.Id.String(), "actions"))

		homeworld = doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		assert.Nil(t, homeworld.BuildingAction)
	})

	t.Run("create a player and a building action and delete the player", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-b",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Create a building action
		actionReq := dtos.BuildingActionDtoRequest{Building: metalMineId}
		action := doPost[dtos.BuildingActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "actions"), actionReq,
		)

		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)

		assert.Equal(t, player.Id, homeworld.Player)
		assert.True(t, homeworld.Homeworld)
		require.NotNil(t, homeworld.BuildingAction)
		assert.Equal(t, action.Id, homeworld.BuildingAction.Id)
		assert.Equal(t, metalMineId, homeworld.BuildingAction.Building)
		assert.Equal(t, 1, homeworld.BuildingAction.DesiredLevel)

		// Delete the player
		doDelete(t, urlFor(baseUrl, "players", player.Id.String()))

		assertGetStatus(t, urlFor(baseUrl, "planets", homeworld.Id.String()), http.StatusNotFound)
		assertGetStatus(t, urlFor(baseUrl, "players", player.Id.String()), http.StatusNotFound)
	})

	t.Run("create a player and a ship action", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Fetch the universe and pick a ship from it
		universe := doGet[dtos.UniverseDtoResponse](
			t, urlFor(baseUrl, "universes", oberonUniverseId.String()),
		)
		require.NotEmpty(t, universe.Ships)
		ship := findShip(t, universe, "light fighter")

		// Credit the homeworld with enough resources to afford the ship
		for _, cost := range ship.Costs {
			addPlanetResources(t, conn, player.Homeworld, cost.Resource, cost.Cost)
		}

		// Create a ship action on the planet: should fail as buildings
		// requirements are not met
		actionReq := dtos.ShipActionDtoRequest{
			Ship:  ship.Id,
			Count: 1,
		}
		assertPostStatus(
			t,
			urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"),
			actionReq,
			http.StatusConflict,
		)

		bumpPlanetBuilding(t, conn, player.Homeworld, shipyardId, 2)

		// This call should succeed now that the building requirements are met
		action := doPost[dtos.ShipActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"), actionReq,
		)
		assert.Equal(t, ship.Id, action.Ship)
		assert.Equal(t, 1, action.Count)

		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		require.Len(t, homeworld.ShipActions, 1)
		assert.Equal(t, action, homeworld.ShipActions[0])
	})

	t.Run("create a player and a ship action and delete the player", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Fetch the universe and pick a ship from it
		universe := doGet[dtos.UniverseDtoResponse](
			t, urlFor(baseUrl, "universes", oberonUniverseId.String()),
		)
		require.NotEmpty(t, universe.Ships)
		ship := findShip(t, universe, "small cargo ship")
		bumpPlanetBuilding(t, conn, player.Homeworld, shipyardId, 2)

		// Credit the homeworld with enough resources to afford the ship
		for _, cost := range ship.Costs {
			addPlanetResources(t, conn, player.Homeworld, cost.Resource, cost.Cost)
		}

		// Create a ship action on the planet
		actionReq := dtos.ShipActionDtoRequest{
			Ship:  ship.Id,
			Count: 1,
		}
		action := doPost[dtos.ShipActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"), actionReq,
		)
		assert.Equal(t, ship.Id, action.Ship)
		assert.Equal(t, 1, action.Count)

		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		require.Len(t, homeworld.ShipActions, 1)
		assert.Equal(t, action, homeworld.ShipActions[0])

		// Delete the player
		doDelete(t, urlFor(baseUrl, "players", player.Id.String()))

		assertGetStatus(t, urlFor(baseUrl, "planets", player.Homeworld.String()), http.StatusNotFound)
		assertGetStatus(t, urlFor(baseUrl, "players", player.Id.String()), http.StatusNotFound)
	})

	t.Run("create a player and a ship action and delete the planet", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Fetch the universe and pick a ship from it
		universe := doGet[dtos.UniverseDtoResponse](
			t, urlFor(baseUrl, "universes", oberonUniverseId.String()),
		)
		require.NotEmpty(t, universe.Ships)
		ship := findShip(t, universe, "small cargo ship")
		bumpPlanetBuilding(t, conn, player.Homeworld, shipyardId, 2)

		// Credit the homeworld with enough resources to afford the ship
		for _, cost := range ship.Costs {
			addPlanetResources(t, conn, player.Homeworld, cost.Resource, cost.Cost)
		}

		// Create a ship action on the planet
		actionReq := dtos.ShipActionDtoRequest{
			Ship:  ship.Id,
			Count: 1,
		}
		action := doPost[dtos.ShipActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"), actionReq,
		)
		assert.Equal(t, ship.Id, action.Ship)
		assert.Equal(t, 1, action.Count)

		// Delete the planet: it should fail
		assertDeleteStatus(t, urlFor(baseUrl, "planets", player.Homeworld.String()), http.StatusConflict)
	})

	t.Run("ships actions are ordered by creation date", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Fetch the universe and pick a ship from it
		universe := doGet[dtos.UniverseDtoResponse](
			t, urlFor(baseUrl, "universes", oberonUniverseId.String()),
		)
		require.NotEmpty(t, universe.Ships)
		ship := findShip(t, universe, "light fighter")

		// Credit the homeworld with enough resources to afford twice the ship
		for _, cost := range ship.Costs {
			addPlanetResources(t, conn, player.Homeworld, cost.Resource, 2*cost.Cost)
		}

		bumpPlanetBuilding(t, conn, player.Homeworld, shipyardId, 2)

		// Create a ship action on the planet: should fail as buildings
		// requirements are not met
		actionReq := dtos.ShipActionDtoRequest{
			Ship:  ship.Id,
			Count: 1,
		}

		// Create a first ship action
		action1 := doPost[dtos.ShipActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"), actionReq,
		)
		assert.Equal(t, ship.Id, action1.Ship)
		assert.Equal(t, 1, action1.Count)

		// Create a second ship action
		action2 := doPost[dtos.ShipActionDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "ships"), actionReq,
		)
		assert.Equal(t, ship.Id, action2.Ship)
		assert.Equal(t, 1, action2.Count)

		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		assert.Equal(t, homeworld.ShipActions, []dtos.ShipActionDtoResponse{action1, action2})
	})
}

func TestIT_Server_Fleets(t *testing.T) {
	t.Run("create a fleet with a planet as destination", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-1",
		}
		player1 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Create a second player
		playerReq = dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-2",
		}
		player2 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Verify both players have no fleets
		fleets1 := doGet[[]dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "players", player1.Id.String(), "fleets"),
		)
		fleets2 := doGet[[]dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "players", player2.Id.String(), "fleets"),
		)
		assert.Equal(t, []dtos.FleetDtoResponse{}, fleets1)
		assert.Equal(t, []dtos.FleetDtoResponse{}, fleets2)

		bumpPlanetShip(t, conn, player1.Homeworld, lightFighterId, 5)

		// Create a fleet
		fleetReq := dtos.FleetDtoRequest{
			Mission: dtos.MissionColonize,
			Destination: dtos.FleetDestinationDtoRequest{
				Galaxy:      &player2.Planets[0].Coordinate.Galaxy,
				SolarSystem: &player2.Planets[0].Coordinate.SolarSystem,
				Position:    &player2.Planets[0].Coordinate.Position,
			},
			Ships: []dtos.FleetShipDtoRequest{
				{Ship: lightFighterId, Count: 3},
			},
		}

		// Fail to create a colonize fleet with a colonized destination
		assertPostStatus(
			t,
			urlFor(baseUrl, "planets", player1.Homeworld.String(), "fleets"),
			fleetReq,
			http.StatusBadRequest,
		)

		fleetReq.Mission = dtos.MissionTransport
		fleet := doPost[dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "planets", player1.Homeworld.String(), "fleets"), fleetReq,
		)
		expectedShips := []dtos.FleetShipDtoResponse{
			{Ship: lightFighterId, Count: 3},
		}
		assert.Equal(t, models.MissionTransport, fleet.Mission)
		expectedDestination := dtos.FleetDestinationDtoResponse{
			Galaxy:      player2.Planets[0].Coordinate.Galaxy,
			SolarSystem: player2.Planets[0].Coordinate.SolarSystem,
			Position:    player2.Planets[0].Coordinate.Position,
			Target:      &player2.Homeworld,
		}
		assert.Equal(t, expectedDestination, fleet.Destination)
		assert.Equal(t, models.StatusOutbound, fleet.Schedule.Status)
		assert.Equal(t, expectedShips, fleet.Ships)

		// Verify the fleet is visible to both players
		fleets1 = doGet[[]dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "players", player1.Id.String(), "fleets"),
		)
		fleets2 = doGet[[]dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "players", player2.Id.String(), "fleets"),
		)
		// PostgreSQL stores timestamps with microsecond precision
		expectedFleet := fleet
		expectedFleet.CreatedAt = fleet.CreatedAt.UTC().Truncate(time.Microsecond)
		expectedFleet.UpdatedAt = fleet.UpdatedAt.UTC().Truncate(time.Microsecond)
		expectedFleet.Schedule.ArrivalAt = fleet.Schedule.ArrivalAt.UTC().Truncate(time.Microsecond)
		expectedFleet.Schedule.ReturnAt = fleet.Schedule.ReturnAt.UTC().Truncate(time.Microsecond)
		assert.Equal(t, []dtos.FleetDtoResponse{expectedFleet}, fleets1)
		assert.Equal(t, []dtos.FleetDtoResponse{expectedFleet}, fleets2)

		// Fetch the planet to verify ship counts
		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player1.Homeworld.String()),
		)
		expectedShip := dtos.PlanetShipDtoResponse{Ship: lightFighterId, Count: 2}
		assert.Contains(t, homeworld.Ships, expectedShip)
	})

	t.Run("create a fleet with an empty destination", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-1",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		fleetReq := dtos.FleetDtoRequest{
			Mission: dtos.MissionColonize,
			Destination: dtos.FleetDestinationDtoRequest{
				// The modulo allows to wrap when the planet is in the last galaxy of
				// the universe. Oberon has 9 galaxies.
				Galaxy:      new((player.Planets[0].Coordinate.Galaxy + 1) % 9),
				SolarSystem: &player.Planets[0].Coordinate.SolarSystem,
				Position:    &player.Planets[0].Coordinate.Position,
			},
			Ships: []dtos.FleetShipDtoRequest{
				{Ship: lightFighterId, Count: 3},
			},
		}

		// Fail to create a fleet without ships
		assertPostStatus(
			t,
			urlFor(baseUrl, "planets", player.Homeworld.String(), "fleets"),
			fleetReq,
			http.StatusConflict,
		)

		bumpPlanetShip(t, conn, player.Homeworld, lightFighterId, fleetReq.Ships[0].Count+2)

		fleet := doPost[dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "fleets"), fleetReq,
		)
		expectedShips := []dtos.FleetShipDtoResponse{
			{Ship: lightFighterId, Count: 3},
		}
		assert.Equal(t, expectedShips, fleet.Ships)

		// Verify the fleet with no target is visible to the player
		fleets := doGet[[]dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "players", player.Id.String(), "fleets"),
		)
		require.Len(t, fleets, 1)
		assert.Nil(t, fleets[0].Destination.Target)
		// PostgreSQL stores timestamps with microsecond precision
		expectedFleet := fleet
		expectedFleet.CreatedAt = fleet.CreatedAt.UTC().Truncate(time.Microsecond)
		expectedFleet.UpdatedAt = fleet.UpdatedAt.UTC().Truncate(time.Microsecond)
		expectedFleet.Schedule.ArrivalAt = fleet.Schedule.ArrivalAt.UTC().Truncate(time.Microsecond)
		expectedFleet.Schedule.ReturnAt = fleet.Schedule.ReturnAt.UTC().Truncate(time.Microsecond)
		assert.Equal(t, expectedFleet, fleets[0])
	})

	t.Run("prevent deletion of planet when a fleet is in flight", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-1",
		}
		player1 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Create a second player
		playerReq = dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-2",
		}
		player2 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		colony1 := insertTestPlanet(t, conn, player1.Id)
		bumpPlanetShip(t, conn, colony1.Id, lightFighterId, 5)
		colony2 := insertTestPlanet(t, conn, player2.Id)

		// Create a fleet
		fleetReq := dtos.FleetDtoRequest{
			Mission: dtos.MissionTransport,
			Destination: dtos.FleetDestinationDtoRequest{
				Galaxy:      &colony2.Coordinate.Galaxy,
				SolarSystem: &colony2.Coordinate.SolarSystem,
				Position:    &colony2.Coordinate.Position,
			},
			Ships: []dtos.FleetShipDtoRequest{
				{Ship: lightFighterId, Count: 3},
			},
		}
		doPost[dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "planets", colony1.Id.String(), "fleets"), fleetReq,
		)

		// Failure to delete the source of the fleet
		assertDeleteStatus(t, urlFor(baseUrl, "planets", colony1.Id.String()), http.StatusConflict)

		// Failure to delete the player owning the source of the fleet
		assertDeleteStatus(t, urlFor(baseUrl, "players", player1.Id.String()), http.StatusConflict)

		// Failure to delete the destination of the fleet
		assertDeleteStatus(t, urlFor(baseUrl, "planets", colony2.Id.String()), http.StatusConflict)

		// Failure to delete the player owning the destination of the fleet
		assertDeleteStatus(t, urlFor(baseUrl, "players", player2.Id.String()), http.StatusConflict)
	})

	t.Run("create a fleet with cargo and delivers it upon arrival", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-1",
		}
		player1 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Create a second player
		playerReq = dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-2",
		}
		player2 := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Prepare to make sure there's an expected amount of resources/ships
		// on the planets
		bumpPlanetShip(t, conn, player1.Homeworld, lightFighterId, 5)
		addPlanetResources(t, conn, player2.Homeworld, metalResourceId, 0)
		addPlanetResources(t, conn, player2.Homeworld, crystalResourceId, 0)

		// Create a fleet
		fleetReq := dtos.FleetDtoRequest{
			Mission: dtos.MissionTransport,
			Destination: dtos.FleetDestinationDtoRequest{
				Galaxy:      &player2.Planets[0].Coordinate.Galaxy,
				SolarSystem: &player2.Planets[0].Coordinate.SolarSystem,
				Position:    &player2.Planets[0].Coordinate.Position,
			},
			Ships: []dtos.FleetShipDtoRequest{
				{Ship: lightFighterId, Count: 3},
			},
			Resources: []dtos.FleetResourceDtoRequest{
				{Resource: metalResourceId, Amount: 151},
			},
		}

		// Fail to create a fleet when the ships cannot hold all the cargo
		assertPostStatus(
			t,
			urlFor(baseUrl, "planets", player1.Homeworld.String(), "fleets"),
			fleetReq,
			http.StatusBadRequest,
		)

		fleetReq.Resources = []dtos.FleetResourceDtoRequest{
			{Resource: metalResourceId, Amount: 150},
		}
		fleet := doPost[dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "planets", player1.Homeworld.String(), "fleets"), fleetReq,
		)
		expectedShips := []dtos.FleetShipDtoResponse{
			{Ship: lightFighterId, Count: 3},
		}
		expectedFleetResources := []dtos.FleetResourceDtoResponse{
			{Resource: metalResourceId, Amount: 150.0},
		}
		assert.Equal(t, expectedShips, fleet.Ships)
		assert.Equal(t, expectedFleetResources, fleet.Resources)

		// Fetch the planet to verify resources
		// The planet starts with 500 resources. 150 get deducted and there should
		// be a small production due to the time the test takes to run.
		homeworld1 := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player1.Homeworld.String()),
		)
		actual := findResource(t, homeworld1, metalResourceId)
		assert.InDeltaf(
			t, 350, actual.Amount, 0.5,
			"Metal stock is not consistent with starting value and fleet cargo",
		)

		// Update the fleet arrival to make it processable
		makeArrivalAtTime(t, conn, fleet.Id, time.Now())

		// Fetching the planet should trigger the fleet event which will deposit
		// resources. Considering that planets start with 500 metal and that the
		// fleet carries 150, around 650 is expected, plus a bit of variability
		// due to test processing time.
		homeworld2 := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player2.Homeworld.String()),
		)
		actual = findResource(t, homeworld2, metalResourceId)
		assert.InDeltaf(
			t, 650, actual.Amount, 0.5,
			"Metal stock is not consistent with starting value and fleet cargo",
		)

		// Update the fleet return to make it processable
		makeReturnAtTime(t, conn, fleet.Id, time.Now())

		// Fetching the planet should trigger the fleet event which will deposit
		// resources. Considering that planets start with 500 metal and that the
		// fleet carries 150, around 650 is expected, plus a bit of variability
		// due to test processing time.
		homeworld1 = doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player1.Homeworld.String()),
		)
		actual = findResource(t, homeworld1, metalResourceId)
		assert.InDeltaf(
			t, 350, actual.Amount, 0.5,
			"Metal stock is not consistent with starting value and fleet cargo",
		)
	})

	t.Run("create a fleet with cargo and delivers it upon return", func(t *testing.T) {
		conn := newTestConnection(t)
		conf := newTestServerConfig()

		s := CreateGameServer(conf, conn, slog.Default())
		baseUrl := asyncStartServer(t, s)

		// Create a player
		playerReq := dtos.PlayerDtoRequest{
			ApiUser:  uuid.New(),
			Universe: oberonUniverseId,
			Name:     "test-player-1",
		}
		player := doPost[dtos.PlayerDtoResponse](
			t, urlFor(baseUrl, "players"), playerReq,
		)

		// Prepare to make sure there's an expected amount of resources/ships
		// on the planets
		bumpPlanetShip(t, conn, player.Homeworld, lightFighterId, 5)

		// Create a fleet
		fleetReq := dtos.FleetDtoRequest{
			Mission: dtos.MissionColonize,
			Destination: dtos.FleetDestinationDtoRequest{
				// The modulo allows to wrap when the planet is in the last galaxy of
				// the universe. Oberon has 9 galaxies.
				Galaxy:      new((player.Planets[0].Coordinate.Galaxy + 1) % 9),
				SolarSystem: &player.Planets[0].Coordinate.SolarSystem,
				Position:    &player.Planets[0].Coordinate.Position,
			},
			Ships: []dtos.FleetShipDtoRequest{
				{Ship: lightFighterId, Count: 3},
			},
			Resources: []dtos.FleetResourceDtoRequest{
				{Resource: metalResourceId, Amount: 149},
			},
		}

		fleet := doPost[dtos.FleetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String(), "fleets"), fleetReq,
		)
		expectedShips := []dtos.FleetShipDtoResponse{
			{Ship: lightFighterId, Count: 3},
		}
		expectedFleetResources := []dtos.FleetResourceDtoResponse{
			{Resource: metalResourceId, Amount: 149.0},
		}
		assert.Equal(t, expectedShips, fleet.Ships)
		assert.Equal(t, expectedFleetResources, fleet.Resources)

		// Fetch the planet to verify resources
		// The planet starts with 500 resources. 149 get deducted and there should
		// be a small production due to the time the test takes to run.
		homeworld := doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		actual := findResource(t, homeworld, metalResourceId)
		assert.InDeltaf(
			t, 351, actual.Amount, 0.5,
			"Metal stock is not consistent with starting value and fleet cargo",
		)

		// Set the fleet to returning so its return event can be processed
		makeReturnAtTime(t, conn, fleet.Id, time.Now())

		// Fetching the planet should trigger the fleet event which will deposit
		// resources. Considering that planets start with 500 metal and that the
		// fleet carries back 149, around 500 is expected (the starting amount),
		// plus a bit of variability due to test processing time.
		homeworld = doGet[dtos.PlanetDtoResponse](
			t, urlFor(baseUrl, "planets", player.Homeworld.String()),
		)
		actual = findResource(t, homeworld, metalResourceId)
		assert.InDeltaf(
			t, 500, actual.Amount, 0.5,
			"Metal stock is not consistent with starting value and fleet cargo",
		)
	})
}

func findShip(t *testing.T, universe dtos.UniverseDtoResponse, shipName string) dtos.ShipDtoResponse {
	t.Helper()

	id := slices.IndexFunc(universe.Ships, func(s dtos.ShipDtoResponse) bool {
		return s.Name == shipName
	})
	require.GreaterOrEqual(t, id, 0, "Failed to find %s ship", shipName)

	return universe.Ships[id]
}

func findResource(t *testing.T, planet dtos.PlanetDtoResponse, resource uuid.UUID) dtos.PlanetResourceDtoResponse {
	t.Helper()

	id := slices.IndexFunc(planet.Resources, func(r dtos.PlanetResourceDtoResponse) bool {
		return r.Resource == resource
	})
	require.GreaterOrEqual(t, id, 0, "Failed to find %s resource", resource)

	return planet.Resources[id]
}

func assertGetStatus(t *testing.T, url string, expectedStatus int) {
	t.Helper()

	resp, err := http.Get(url)
	require.NoError(t, err, "GET %s: %v", url, err)
	require.Equal(t, expectedStatus, resp.StatusCode, "GET %s returned %d", url, resp.StatusCode)
}

func assertPostStatus[T any](t *testing.T, url string, body T, expectedStatus int) {
	t.Helper()

	bodyBytes, err := json.Marshal(body)
	require.NoError(t, err, "Actual err: %v", err)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(bodyBytes))
	req.Header.Add("Content-Type", "application/json")
	require.NoError(t, err, "Actual err: %v", err)

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err, "POST %s: %v", url, err)
	require.Equal(t, expectedStatus, resp.StatusCode, "POST %s returned %d", url, resp.StatusCode)
}

func assertDeleteStatus(t *testing.T, url string, expectedStatus int) {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	require.NoError(t, err, "Actual err: %v", err)

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err, "DELETE %s: %v", url, err)
	require.Equal(t, expectedStatus, resp.StatusCode, "DELETE %s returned %d", url, resp.StatusCode)
}
