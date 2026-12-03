package drivenadapters

import (
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIT_PlayerDeleter_GetBehavior(t *testing.T) {
	testCases := []struct {
		name      string
		generator func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact)
	}{
		{
			name: "planet with planets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		// TODO: Implement this
		{
			name: "planet with outgoing fleet",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		{
			name: "planet with incoming fleet",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		{
			name: "planet with both outgoing and incoming fleets",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
			},
		},
		{
			name: "planet with fleet directed towards self",
			generator: func(t *testing.T, conn database.Connection) (models.Player, []models.PlayerFleetImpact) {
				player, _ := insertTestPlayerInUniverse(t, conn)
				return player, []models.PlayerFleetImpact{}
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
			require.NoError(t, err, "Actual err: %v", err)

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
}

func newTestPlayerDeleter(t *testing.T) (*PlayerDeleter, database.Connection) {
	t.Helper()
	conn := newTestConnection(t)
	return NewPlayerDeleter(conn), conn
}

func dummyDelete(models.Player, []models.PlayerFleetImpact) error {
	return nil
}
