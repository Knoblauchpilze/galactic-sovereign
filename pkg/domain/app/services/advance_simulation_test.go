package domainservices

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/services/drivenportstest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type simulationStepTestSuite struct {
	ctrl         *gomock.Controller
	mockExecutor *drivenportstest.MockForExecutingSimulationStep
}

type SimulatorMock func(context.Context, uuid.UUID, time.Time, models.SimulationStepResolver) (models.SimulationStepResult, error)

func TestUnit_AdvanceSimulationUntil(t *testing.T) {
	t.Run("calls executor with correct parameter", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		expected := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet:     &planet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(expected, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, expected, result)
	})

	t.Run("calls resolver again when it returns FleetEventResolved", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result1 := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet:     &planet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("calls resolver again when it returns FleetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		result1 := models.SimulationStepResult{
			Resolution: models.FleetDeleted,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet:     &planet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("stops calling resolver when it returns FleetCreated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Planet:     &planet,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result, result)
	})

	t.Run("returns error when resolver returns FleetCancelled", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("stops calling resolver when it returns PlanetUpdated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet:     &planet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result, result)
	})

	t.Run("returns error when executor returns an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns error when subsequent calls to executor return an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			Execute(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})
}

func TestUnit_AdvanceSimulationForUniverseUntil(t *testing.T) {
	t.Run("calls executor with correct parameter", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()

		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("calls resolver again when it returns FleetEventResolved", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result1 := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("calls resolver again when it returns FleetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()

		result1 := models.SimulationStepResult{
			Resolution: models.FleetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns FleetCreated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Planet:     &planet,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns FleetCancelled", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("stops calling resolver when it returns PlanetUpdated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()

		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet:     &planet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns PlanetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor returns an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()

		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns error when subsequent calls to executor return an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns error when resolver is called no fleet event", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		universe := uuid.New()
		planet := generateSamplePlanet()

		applyingSimulator := func(
			ctx context.Context,
			universe uuid.UUID,
			timestamp time.Time,
			resolver models.SimulationStepResolver,
		) (models.SimulationStepResult, error) {
			step := models.SimulationStep{
				Timestamp:      timestamp,
				Planet:         &planet,
				NextFleetEvent: nil,
			}
			return resolver(step)
		}

		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe, t2, gomock.Any()).
			Times(1).
			DoAndReturn(applyingSimulator)

		err := AdvanceSimulationForUniverseUntil(t.Context(), suite.mockExecutor, universe, t2)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})
}

func TestUnit_AdvanceSimulationForDeleteUntil(t *testing.T) {
	t.Run("calls executor with correct parameter", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		expected := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(expected, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, expected, result)
	})

	t.Run("calls resolver again when it returns FleetEventResolved", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result1 := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("calls resolver again when it returns FleetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		result1 := models.SimulationStepResult{
			Resolution: models.FleetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("returns error when resolver returns FleetCreated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns FleetCancelled", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns PlanetUpdated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("stops calling resolver when it returns PlanetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		result := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result, result)
	})

	t.Run("returns error when executor returns an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()

		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns error when subsequent calls to executor return an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})
}

func TestUnit_AdvanceSimulationForRecallUntil(t *testing.T) {
	t.Run("calls executor with correct parameter", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		expected := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(expected, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, expected, result)
	})

	t.Run("calls resolver again when it returns FleetEventResolved", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result1 := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("calls resolver again when it returns FleetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result1 := models.SimulationStepResult{
			Resolution: models.FleetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result1, nil)
		result2 := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result2, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result2, result)
	})

	t.Run("returns error when resolver returns FleetCreated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns PlanetUpdated", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when resolver returns PlanetDeleted", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("stops calling resolver when it returns FleetCancelled", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		resolver := generateDummyResolver()
		result, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, result, result)
	})

	t.Run("returns error when executor returns an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteForRecall(gomock.Any(), fleet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForRecallUntil(t.Context(), suite.mockExecutor, fleet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})

	t.Run("returns error when subsequent calls to executor return an error", func(t *testing.T) {
		suite := setupSimulationStepTestSuite(t)

		planet := generateSamplePlanet()
		fleet := generateSampleFleet(planet)

		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet:      &fleet,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		errSample := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), planet.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, errSample)

		resolver := generateDummyResolver()
		_, err := AdvanceSimulationForDeleteUntil(t.Context(), suite.mockExecutor, planet.Id, t2, resolver)

		assert.ErrorIs(t, err, errSample, "Actual err: %v", err)
	})
}

func setupSimulationStepTestSuite(t *testing.T) *simulationStepTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockExecutor := drivenportstest.NewMockForExecutingSimulationStep(ctrl)

	return &simulationStepTestSuite{
		ctrl:         ctrl,
		mockExecutor: mockExecutor,
	}
}

func generateSamplePlanet() models.Planet {
	return models.Planet{
		Id:        uuid.New(),
		Player:    uuid.New(),
		CreatedAt: t1,
		UpdatedAt: t1,
		Version:   0,
	}
}

func generateSampleFleet(source models.Planet) models.Fleet {
	return models.Fleet{
		Id:      uuid.New(),
		Source:  source.Id,
		Mission: models.MissionColonize,
		Schedule: models.FleetFlightSchedule{
			ArrivalAt: t2,
			ReturnAt:  t4,
			Status:    models.StatusOutbound,
		},
		CreatedAt: t1,
		UpdatedAt: t1,
		Version:   0,
	}
}

func generateDummyResolver() models.SimulationStepResolver {
	return func(_ models.SimulationStep) (models.SimulationStepResult, error) {
		return models.SimulationStepResult{}, nil
	}
}
