package drivenadapters

import (
	"testing"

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
			name: "planet with planets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		{
			name: "planet with outgoing fleet",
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
			name: "planet with incoming fleet",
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
			name: "planet with both outgoing and incoming fleets",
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
			name: "planet with fleet directed towards self",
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

	t.Run("returns error when player is not found", func(t *testing.T) {
		adapter, _ := newTestPlayerDeleter(t)

		err := adapter.Delete(t.Context(), uuid.New(), dummyDelete)

		assert.ErrorIs(t, err, domainerrors.ErrNotFound, "Actual err: %v", err)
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
