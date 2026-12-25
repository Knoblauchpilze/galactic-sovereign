package drivenadapters

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIT_UniverseLock_Concurrency(t *testing.T) {
	t.Run("player deletion waits for fleet dispatch and sees the committed fleet", func(t *testing.T) {
		conn := newTestConnection(t)

		player, _ := insertTestPlayerInUniverse(t, conn)
		planet := loadPlanetFromDb(t, conn, player.Homeworld)
		fleet := generateSampleFleet(planet)

		deleter := NewPlayerDeleter(conn)
		executor := NewSimulationStepExecutor(conn)

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		gate := newExecutionGate(t)
		simulateDispatch := gate.createGatedResolver(generateFleetCreator(fleet))
		dispatch := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return executor.Execute(ctx, planet.Id, planet.UpdatedAt, simulateDispatch)
		})
		dispatch.run()
		require.True(t, gate.waitUntilEntered(5*time.Second), "dispatch did not reach its simulator")

		callbackEntered := make(chan struct{})
		var capturedImpacts []models.PlayerFleetImpact
		deleteCallback := func(_ models.Player, impacts []models.PlayerFleetImpact) error {
			capturedImpacts = impacts
			close(callbackEntered)
			if len(impacts) == 0 {
				return errors.New("expected fleet impact")
			}
			return domainerrors.ErrFleetInFlight
		}
		deletion := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, deleter.Delete(ctx, player.Id, deleteCallback)
		})
		deletion.run()

		select {
		case <-callbackEntered:
			t.Fatalf("player deletion reached its callback while dispatch held the universe")
		case <-deletion.done:
			t.Fatalf("player deletion completed while dispatch held the universe: %v", deletion.err)
		case <-time.After(100 * time.Millisecond):
		}

		gate.open()
		dispatch.assertReturnWithNoError(t, 5*time.Second)
		err := deletion.waitForReturn(t, 5*time.Second)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)
		expectedFleets := []models.PlayerFleetImpact{
			{FleetId: fleet.Id, Outgoing: true},
		}
		assert.Equal(t, expectedFleets, capturedImpacts)
		assertPlayerExists(t, conn, player.Id)
		assertPlanetExists(t, conn, planet.Id)
		assertFleetExists(t, conn, fleet.Id)
	})

	t.Run("planet execution waits for player deletion and returns not found", func(t *testing.T) {
		conn := newTestConnection(t)
		deleter := NewPlayerDeleter(conn)
		executor := NewSimulationStepExecutor(conn)
		player, _ := insertTestPlayerInUniverse(t, conn)
		planet := loadPlanetFromDb(t, conn, player.Homeworld)

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		gate := newExecutionGate(t)
		deleteCallback := func(_ models.Player, _ []models.PlayerFleetImpact) error {
			gate.enterOnce.Do(func() { close(gate.entered) })
			<-gate.released
			return nil
		}
		deletion := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, deleter.Delete(ctx, player.Id, deleteCallback)
		})
		deletion.run()
		require.True(t, gate.waitUntilEntered(5*time.Second), "player deletion did not reach its callback")

		executionEntered := make(chan struct{})
		simulate := generatePlanetSimulator(func(p *models.Planet) { p.Version++ })
		execution := newAsyncExecutionHelper(func() (models.SimulationStepResult, error) {
			return executor.Execute(ctx, planet.Id, planet.UpdatedAt, func(step models.SimulationStep) (models.SimulationStepResult, error) {
				close(executionEntered)
				return simulate(step)
			})
		})
		execution.run()

		select {
		case <-executionEntered:
			t.Fatalf("planet execution reached its simulator while deletion held the universe")
		case <-execution.done:
			t.Fatalf("planet execution completed while deletion held the universe: %v", execution.err)
		case <-time.After(100 * time.Millisecond):
		}

		gate.open()
		deletion.assertReturnWithNoError(t, 5*time.Second)
		err := execution.waitForReturn(t, 5*time.Second)

		assert.ErrorIs(t, err, domainerrors.ErrNotFound, "Actual err: %v", err)
		select {
		case <-executionEntered:
			t.Error("planet execution invoked its resolver")
		default:
		}
		assertPlayerDoesNotExist(t, conn, player.Id)
		assertPlanetDoesNotExist(t, conn, planet.Id)
	})
}
