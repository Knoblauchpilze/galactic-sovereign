package domainservices

import (
	"errors"
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnit_ResolveSimulationStepThen(t *testing.T) {
	t.Run("advances planet to time when no fleet event is available", func(t *testing.T) {
		step := models.SimulationStep{
			Timestamp: t3,
			Planet: &models.Planet{
				Id:        uuid.New(),
				CreatedAt: t1,
				UpdatedAt: t2,
				Version:   1,
			},
			NextFleetEvent: nil,
		}

		actual, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		expected := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet: &models.Planet{
				Id:        step.Planet.Id,
				CreatedAt: t1,
				UpdatedAt: t3,
				Version:   2,
			},
			Fleet: nil,
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("advances fleet to time when fleet arrives", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Fleet)
		assert.Equal(t, fleet.Id, result.Fleet.Id)
		assert.Equal(t, t2, result.Fleet.UpdatedAt)
		assert.Equal(t, 3, result.Fleet.Version)
	})

	t.Run("advances planet to time when fleet arrives", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Planet)
		assert.Equal(t, target.Id, result.Planet.Id)
		assert.Equal(t, t2, result.Planet.UpdatedAt)
		assert.Equal(t, 3, result.Planet.Version)
	})

	t.Run("does not advance planet when fleet arrives to an empty location", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: nil,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    nil,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Fleet)
		assert.Equal(t, fleet.Id, result.Fleet.Id)
		assert.Equal(t, t2, result.Fleet.UpdatedAt)
		assert.Equal(t, 3, result.Fleet.Version)
		assert.Nil(t, result.Planet)
	})

	t.Run("marks fleet as returning when fleet arrives", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Fleet)
		assert.Equal(t, fleet.Id, result.Fleet.Id)
		assert.Equal(t, models.StatusReturning, result.Fleet.Schedule.Status)
	})

	t.Run("transfers resources from fleet to planet when fleet arrives", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		target := models.Planet{
			Id: uuid.New(),
			Resources: []models.PlanetResource{
				{Resource: metalResourceId, Amount: 56.3},
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Resources: []models.FleetResource{
				{Resource: metalResourceId, Amount: 36},
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Fleet)
		assert.Empty(t, result.Fleet.Resources)
		require.NotNil(t, result.Planet)
		expectedResources := []models.PlanetResource{
			{Resource: metalResourceId, Amount: 92.3},
		}
		assert.Equal(t, expectedResources, result.Planet.Resources)
	})

	t.Run("does not register ship on planet when fleet arrives", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
			Ships: []models.PlanetShip{
				{Ship: lightFighterId, Count: 2},
			},
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Ships: []models.FleetShip{
				{Ship: lightFighterId, Count: 3},
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetEventResolved, result.Resolution)
		require.NotNil(t, result.Planet)
		require.NotNil(t, result.Fleet)
		expectedPlanetShips := []models.PlanetShip{
			{Ship: lightFighterId, Count: 2},
		}
		assert.Equal(t, expectedPlanetShips, result.Planet.Ships)
		expectedFleetShips := []models.FleetShip{
			{Ship: lightFighterId, Count: 3},
		}
		assert.Equal(t, expectedFleetShips, result.Fleet.Ships)
	})

	t.Run("deletes fleet when fleet returns", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Nil(t, result.Fleet)
	})

	t.Run("advances planet to time when fleet returns", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		require.NotNil(t, result.Planet)
		assert.Equal(t, source.Id, result.Planet.Id)
		assert.Equal(t, t4, result.Planet.UpdatedAt)
		assert.Equal(t, 4, result.Planet.Version)
	})

	t.Run("transfers resources from fleet to planet when fleet returns", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
			Resources: []models.PlanetResource{
				{Resource: crystalResourceId, Amount: 12.5},
				{Resource: metalResourceId, Amount: 27.9},
			},
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: nil,
			},
			Resources: []models.FleetResource{
				{Resource: crystalResourceId, Amount: 59.25},
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetDeleted, result.Resolution)
		require.NotNil(t, result.Planet)
		expectedResources := []models.PlanetResource{
			{Resource: crystalResourceId, Amount: 71.75},
			{Resource: metalResourceId, Amount: 27.9},
		}
		assert.Equal(t, expectedResources, result.Planet.Resources)
	})

	t.Run("registers fleet ships on planet when fleet returns", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
			Ships: []models.PlanetShip{
				{Ship: lightFighterId, Count: 3},
				{Ship: smallCargoId, Count: 4},
			},
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Ships: []models.FleetShip{
				{Ship: smallCargoId, Count: 1},
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		require.NotNil(t, result.Planet)
		assert.Equal(t, source.Id, result.Planet.Id)
		expected := []models.PlanetShip{
			{Ship: lightFighterId, Count: 3},
			{Ship: smallCargoId, Count: 5},
		}
		assert.Equal(t, expected, result.Planet.Ships)
	})

	t.Run("indicates fleet deletion when fleet returns", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		result, err := ResolveSimulationStepThen(noOpMutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, models.FleetDeleted, result.Resolution)
		assert.Nil(t, result.Fleet)
	})

	t.Run("returns error when planet already progressed past fleet arrival time", func(t *testing.T) {

		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t3,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t3,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    &target,
			},
		}

		_, err := ResolveSimulationStepThen(noOpMutator)(step)

		assert.ErrorIs(t, err, domainerrors.ErrPlanetNotUpToDate, "Actual err: %v", err)
	})

	t.Run("returns error when planet already progressed past fleet return time", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t5,
			Version:   1,
		}
		target := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t4,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: &target.Id,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusReturning,
			},
			CreatedAt: t1,
			UpdatedAt: t4,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t4,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t4,
				Fleet:     fleet,
				Planet:    &source,
			},
		}

		_, err := ResolveSimulationStepThen(noOpMutator)(step)

		assert.ErrorIs(t, err, domainerrors.ErrPlanetNotUpToDate, "Actual err: %v", err)
	})

	t.Run("applies mutator when no fleet event is pending", func(t *testing.T) {
		step := models.SimulationStep{
			Timestamp: t3,
			Planet: &models.Planet{
				Id:        uuid.New(),
				CreatedAt: t1,
				UpdatedAt: t2,
				Version:   1,
			},
			NextFleetEvent: nil,
		}

		called := 0
		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			called++

			result := models.SimulationStepResult{
				Resolution: models.PlanetUpdated,
				Planet:     step.Planet,
				Fleet:      nil,
			}

			return result, nil
		}

		_, err := ResolveSimulationStepThen(mutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, 1, called)
	})

	t.Run("does not apply mutator when fleet event is pending", func(t *testing.T) {
		source := models.Planet{
			Id:        uuid.New(),
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}
		fleet := models.Fleet{
			Id:     uuid.New(),
			Source: source.Id,
			Destination: models.FleetDestination{
				Target: nil,
			},
			Schedule: models.FleetFlightSchedule{
				ArrivalAt: t2,
				ReturnAt:  t4,
				Status:    models.StatusOutbound,
			},
			CreatedAt: t1,
			UpdatedAt: t1,
			Version:   1,
		}

		step := models.SimulationStep{
			Timestamp: t3,
			Planet:    nil,
			NextFleetEvent: &models.FleetEventContext{
				Timestamp: t2,
				Fleet:     fleet,
				Planet:    nil,
			},
		}

		called := 0
		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			called++

			result := models.SimulationStepResult{
				Resolution: models.PlanetUpdated,
				Planet:     step.Planet,
				Fleet:      nil,
			}

			return result, nil
		}

		_, err := ResolveSimulationStepThen(mutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, 0, called)
	})

	t.Run("returns error when mutator returns error", func(t *testing.T) {
		step := models.SimulationStep{
			Timestamp: t3,
			Planet: &models.Planet{
				Id:        uuid.New(),
				CreatedAt: t1,
				UpdatedAt: t2,
				Version:   1,
			},
			NextFleetEvent: nil,
		}

		errSample := errors.New("stubbed error")
		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			return models.SimulationStepResult{}, errSample
		}

		_, err := ResolveSimulationStepThen(mutator)(step)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns planet modified by mutator", func(t *testing.T) {
		planet := models.Planet{
			Id:        uuid.New(),
			Fields:    37,
			CreatedAt: t1,
			UpdatedAt: t2,
			Version:   1,
		}
		step := models.SimulationStep{
			Timestamp:      t3,
			Planet:         new(planet),
			NextFleetEvent: nil,
		}

		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			result := models.SimulationStepResult{
				Resolution: models.PlanetUpdated,
				Planet:     step.Planet,
				Fleet:      nil,
			}

			result.Planet.Fields = 36

			return result, nil
		}

		actual, err := ResolveSimulationStepThen(mutator)(step)
		require.NoError(t, err, "Actual err: %v", err)

		expected := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet: &models.Planet{

				Id:        planet.Id,
				Fields:    36,
				CreatedAt: t1,
				UpdatedAt: t3,
				Version:   2,
			},
			Fleet: nil,
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("returns error when mutator yields FleetEventResolved", func(t *testing.T) {
		step := models.SimulationStep{
			Timestamp: t3,
			Planet: &models.Planet{
				Id:        uuid.New(),
				CreatedAt: t1,
				UpdatedAt: t2,
				Version:   1,
			},
			NextFleetEvent: nil,
		}

		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			result := models.SimulationStepResult{
				Resolution: models.FleetEventResolved,
				Planet:     step.Planet,
				Fleet:      nil,
			}

			return result, nil
		}

		_, err := ResolveSimulationStepThen(mutator)(step)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when mutator yields FleetDeleted", func(t *testing.T) {
		step := models.SimulationStep{
			Timestamp: t3,
			Planet: &models.Planet{
				Id:        uuid.New(),
				CreatedAt: t1,
				UpdatedAt: t2,
				Version:   1,
			},
			NextFleetEvent: nil,
		}

		mutator := func(step models.SimulationStep) (models.SimulationStepResult, error) {
			result := models.SimulationStepResult{
				Resolution: models.FleetDeleted,
				Planet:     step.Planet,
				Fleet:      nil,
			}

			return result, nil
		}

		_, err := ResolveSimulationStepThen(mutator)(step)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})
}

func noOpMutator(step models.SimulationStep) (models.SimulationStepResult, error) {
	result := models.SimulationStepResult{
		Resolution: models.PlanetUpdated,
		Planet:     step.Planet,
		Fleet:      nil,
	}

	return result, nil
}
