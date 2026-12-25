package drivenadapters

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIT_PlayerDeleter_GetBehavior(t *testing.T) {
	testCases := []struct {
		name        string
		generator   func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact)
		expectedErr error
	}{
		{
			name: "player with planets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		{
			name: "player with outgoing fleet",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				planet := loadPlanetFromDb(t, conn, player.Homeworld)
				fleet := insertTestFleet(t, conn, planet)

				fleetImpact := models.PlayerFleetImpact{
					FleetId:  fleet.Id,
					Incoming: false,
					Outgoing: true,
				}

				return player, []models.PlayerFleetImpact{fleetImpact}
			},
			expectedErr: domainerrors.ErrFleetInFlight,
		},
		{
			name: "player with incoming fleet",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player1, universe := insertTestPlayerInUniverse(t, conn)
				planet1 := loadPlanetFromDb(t, conn, player1.Homeworld)

				player2 := insertTestPlayer(t, conn, universe.Id)
				// Purposefully not registering the planet2 as the homeworld of player2: this is
				// not needed by the test.
				planet2 := insertTestPlanet(t, conn, player2.Id, addPlanetHomeworld)
				fleet := insertTestFleet(t, conn, planet2)
				fleet.Destination = models.FleetDestination{
					Coordinate: planet1.Coordinate,
					Target:     &planet1.Id,
				}
				upsertFleetDestination(t, conn, fleet)

				fleetImpact := models.PlayerFleetImpact{
					FleetId:  fleet.Id,
					Incoming: true,
					Outgoing: false,
				}

				return player1, []models.PlayerFleetImpact{fleetImpact}
			},
			expectedErr: domainerrors.ErrFleetInFlight,
		},
		{
			name: "player with both outgoing and incoming fleets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player1, universe := insertTestPlayerInUniverse(t, conn)
				planet1 := loadPlanetFromDb(t, conn, player1.Homeworld)
				fleet1 := insertTestFleet(t, conn, planet1)

				player2 := insertTestPlayer(t, conn, universe.Id)
				// Purposefully not registering the planet2 as the homeworld of player2: this is
				// not needed by the test.
				planet2 := insertTestPlanet(t, conn, player2.Id, addPlanetHomeworld)
				fleet2 := insertTestFleet(t, conn, planet2)
				fleet2.Destination = models.FleetDestination{
					Coordinate: planet1.Coordinate,
					Target:     &planet1.Id,
				}
				upsertFleetDestination(t, conn, fleet2)

				impacts := []models.PlayerFleetImpact{
					{
						FleetId:  fleet1.Id,
						Incoming: false,
						Outgoing: true,
					},
					{
						FleetId:  fleet2.Id,
						Incoming: true,
						Outgoing: false,
					},
				}

				return player1, impacts
			},
			expectedErr: domainerrors.ErrFleetInFlight,
		},
		{
			name: "player with fleet directed towards self",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				homeworld := loadPlanetFromDb(t, conn, player.Homeworld)
				planet2 := insertTestPlanet(t, conn, player.Id)

				planet2Summary := models.PlayerPlanet{
					Id:         planet2.Id,
					Name:       planet2.Name,
					Coordinate: planet2.Coordinate,
				}
				player.Planets = append(player.Planets, planet2Summary)

				fleet := insertTestFleet(t, conn, homeworld)
				fleet.Destination = models.FleetDestination{
					Coordinate: planet2.Coordinate,
					Target:     &planet2.Id,
				}
				upsertFleetDestination(t, conn, fleet)

				fleetImpact := models.PlayerFleetImpact{
					FleetId:  fleet.Id,
					Incoming: true,
					Outgoing: true,
				}

				return player, []models.PlayerFleetImpact{fleetImpact}
			},
			expectedErr: domainerrors.ErrFleetInFlight,
		},
		{
			name: "player with unrelated fleets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player1, universe := insertTestPlayerInUniverse(t, conn)

				player2 := insertTestPlayer(t, conn, universe.Id)
				planet2 := insertTestPlanet(t, conn, player2.Id, addPlanetHomeworld)

				insertTestFleet(t, conn, planet2)

				return player1, []models.PlayerFleetImpact{}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			adapter, conn := newTestPlayerDeleter(t)

			player, fleets := tc.generator(t, conn)

			var capturedPlayer models.Player
			var capturedFleets []models.PlayerFleetImpact
			deleter := func(p models.Player, fi []models.PlayerFleetImpact) error {
				capturedPlayer = p
				capturedFleets = fi
				return nil
			}

			err := adapter.Delete(t.Context(), player.Id, deleter)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr, "Actual err: %v", err)
			} else {
				assertPlayerDoesNotExist(t, conn, player.Id)
				require.NoError(t, err, "Actual err: %v", err)
			}

			assert.Equal(t, player, capturedPlayer)
			assert.Equal(t, fleets, capturedFleets)
		})
	}
}

func TestIT_PlayerDeleter_Delete(t *testing.T) {
	t.Run("deletes player with planet", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)

		player, _ := insertTestPlayerInUniverse(t, conn)

		err := adapter.Delete(t.Context(), player.Id, dummyDelete)
		require.NoError(t, err, "Actual err: %v", err)

		assertPlayerDoesNotExist(t, conn, player.Id)
		assertPlanetDoesNotExist(t, conn, player.Homeworld)
		assertPlanetIsNotHomeworld(t, conn, player.Homeworld)
	})

	t.Run("does not delete player and returns error when fleet is outgoing", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)

		planet, player, _ := insertTestPlanetForPlayer(t, conn)
		fleet := insertTestFleet(t, conn, planet)

		err := adapter.Delete(t.Context(), player.Id, dummyDelete)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)
		assertPlayerExists(t, conn, player.Id)
		assertPlanetExists(t, conn, planet.Id)
		assertFleetExists(t, conn, fleet.Id)
	})

	t.Run("does not delete player and returns error when fleet is incoming", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)

		source, destination, _ := insertTwoTestPlanets(t, conn)
		// This is necessary so that the player has a homeworld and can be loaded
		addPlanetHomeworld(t, conn, &destination)
		fleet := insertTestFleet(t, conn, source)
		fleet.Destination = models.FleetDestination{
			Coordinate: destination.Coordinate,
			Target:     &destination.Id,
		}
		upsertFleetDestination(t, conn, fleet)

		err := adapter.Delete(t.Context(), destination.Player, dummyDelete)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)
		assertPlayerExists(t, conn, destination.Player)
		assertPlanetExists(t, conn, destination.Id)
		assertFleetExists(t, conn, fleet.Id)
	})

	t.Run("does not delete player when callback returns an error", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)

		player, _ := insertTestPlayerInUniverse(t, conn)

		errSample := errors.New("stubbed error")
		errDelete := func(_ models.Player, _ []models.PlayerFleetImpact) error {
			return errSample
		}
		err := adapter.Delete(t.Context(), player.Id, errDelete)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
		assertPlayerExists(t, conn, player.Id)
		assertPlanetExists(t, conn, player.Homeworld)
		assertPlanetIsHomeworld(t, conn, player.Homeworld, player.Id)
	})

	t.Run("does not delete player when second planet has fleets", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)

		player, _ := insertTestPlayerInUniverse(t, conn)
		homeworld := loadPlanetFromDb(t, conn, player.Homeworld)
		planet2 := insertTestPlanet(t, conn, player.Id)
		fleet := insertTestFleet(t, conn, planet2)

		summary := models.PlayerPlanet{
			Id:         planet2.Id,
			Name:       planet2.Name,
			Coordinate: planet2.Coordinate,
		}
		player.Planets = append(player.Planets, summary)

		err := adapter.Delete(t.Context(), player.Id, dummyDelete)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)

		playerFromDb := loadPlayerFromDb(t, conn, player.Id)
		assert.Equal(t, player, playerFromDb)
		homeworldFromDb := loadPlanetFromDb(t, conn, homeworld.Id)
		assert.Equal(t, homeworld, homeworldFromDb)
		planet2FromDb := loadPlanetFromDb(t, conn, planet2.Id)
		assert.Equal(t, planet2, planet2FromDb)
		fleetFromDb := loadFleetFromDb(t, conn, fleet.Id)
		assert.Equal(t, fleet, fleetFromDb)
	})

	t.Run("returns error when player is not found", func(t *testing.T) {
		adapter, _ := newTestPlayerDeleter(t)

		err := adapter.Delete(t.Context(), uuid.New(), dummyDelete)

		assert.ErrorIs(t, err, domainerrors.ErrNotFound, "Actual err: %v", err)
	})
}

func TestIT_PlayerDeleter_Concurrency(t *testing.T) {
	t.Run("serializes concurrent deletions on the same player", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)
		player, _ := insertTestPlayerInUniverse(t, conn)

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		gate := newExecutionGate(t)
		firstCallback := func(_ models.Player, _ []models.PlayerFleetImpact) error {
			gate.enterOnce.Do(func() { close(gate.entered) })
			<-gate.released
			return nil
		}
		deleteFirst := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, adapter.Delete(ctx, player.Id, firstCallback)
		})
		deleteFirst.run()

		require.True(t, gate.waitUntilEntered(5*time.Second), "first deletion did not reach its callback")

		secondCallback := func(_ models.Player, _ []models.PlayerFleetImpact) error {
			t.Error("second deletion should not reach its callback")
			return nil
		}
		deleteSecond := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, adapter.Delete(ctx, player.Id, secondCallback)
		})
		deleteSecond.run()

		select {
		case <-deleteSecond.done:
			t.Fatalf("second deletion completed while the player was held: %v", deleteSecond.err)
		case <-time.After(100 * time.Millisecond):
		}

		assertPlayerExists(t, conn, player.Id)
		assertPlanetExists(t, conn, player.Homeworld)

		gate.open()
		deleteFirst.assertReturnWithNoError(t, 5*time.Second)
		err := deleteSecond.waitForReturn(t, 5*time.Second)
		require.ErrorIs(t, err, domainerrors.ErrNotFound, "Actual err: %v", err)

		assertPlayerDoesNotExist(t, conn, player.Id)
		assertPlanetDoesNotExist(t, conn, player.Homeworld)
		assertPlanetIsNotHomeworld(t, conn, player.Homeworld)
	})

	t.Run("allows deletion of a player in another universe while a deletion is held", func(t *testing.T) {
		adapter, conn := newTestPlayerDeleter(t)
		player1, universe1 := insertTestPlayerInUniverse(t, conn)
		player2, universe2 := insertTestPlayerInUniverse(t, conn)
		require.NotEqual(t, universe1.Id, universe2.Id)

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		gate := newExecutionGate(t)
		firstCallback := func(_ models.Player, _ []models.PlayerFleetImpact) error {
			gate.enterOnce.Do(func() { close(gate.entered) })
			<-gate.released
			return nil
		}
		delete1 := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, adapter.Delete(ctx, player1.Id, firstCallback)
		})
		delete1.run()

		require.True(t, gate.waitUntilEntered(5*time.Second), "first deletion did not reach its callback")

		delete2 := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, adapter.Delete(ctx, player2.Id, dummyDelete)
		})
		delete2.run()
		delete2.assertReturnWithNoError(t, 5*time.Second)

		assertPlayerDoesNotExist(t, conn, player2.Id)
		assertPlanetDoesNotExist(t, conn, player2.Homeworld)
		assertPlayerExists(t, conn, player1.Id)
		assertPlanetExists(t, conn, player1.Homeworld)

		gate.open()
		delete1.assertReturnWithNoError(t, 5*time.Second)
		assertPlayerDoesNotExist(t, conn, player1.Id)
		assertPlanetDoesNotExist(t, conn, player1.Homeworld)
	})
}

func newTestPlayerDeleter(t *testing.T) (*PlayerDeleter, database.Connection) {
	t.Helper()
	conn := newTestConnection(t)
	return NewPlayerDeleter(conn), conn
}

func dummyDelete(models.Player, []models.PlayerFleetImpact) error {
	return nil
}

func loadPlayerFromDb(t *testing.T, conn database.Connection, id uuid.UUID) models.Player {
	t.Helper()

	tx, err := conn.BeginTx(t.Context())
	require.NoError(t, err, "Actual err: %v", err)
	defer tx.Close(t.Context())

	player, err := loadPlayerAndDetails(t.Context(), tx, id)
	require.NoError(t, err, "Actual err: %v", err)

	return player
}
