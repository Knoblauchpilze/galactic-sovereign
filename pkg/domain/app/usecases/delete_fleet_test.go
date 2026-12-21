package usecases

import (
	"errors"
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/usecases/drivenportstest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type deleteFleetTestSuite struct {
	ctrl         *gomock.Controller
	mockClock    *drivenportstest.MockForFetchingTime
	mockExecutor *drivenportstest.MockForExecutingSimulationStep
	usecase      *DeleteFleetUseCase
}

func TestUnit_DeleteFleet_Delete(t *testing.T) {
	t.Run("calls executor with planet and timestamp", func(t *testing.T) {
		suite := setupDeleteFleetTestSuite(t)
		id := uuid.New()

		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("retries executor when fleet event is resolved", func(t *testing.T) {
		suite := setupDeleteFleetTestSuite(t)
		id := uuid.New()

		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		fleetResult := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), id, t2, gomock.Any()).
			Times(1).
			Return(fleetResult, nil)
		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
		}
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	// TODO: Add more tests to verify error case when an unexpected simulation step result is returned?

	t.Run("returns error when deleter fails", func(t *testing.T) {
		suite := setupDeleteFleetTestSuite(t)
		id := uuid.New()

		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		expected := errors.New("stubbed error")
		suite.mockExecutor.EXPECT().
			ExecuteForDelete(gomock.Any(), id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, expected)

		err := suite.usecase.Delete(t.Context(), id)

		assert.ErrorIs(t, err, expected, "Actual err: %v", err)
	})
}

func setupDeleteFleetTestSuite(t *testing.T) *deleteFleetTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)

	mockClock := drivenportstest.NewMockForFetchingTime(ctrl)
	mockExecutor := drivenportstest.NewMockForExecutingSimulationStep(ctrl)

	return &deleteFleetTestSuite{
		ctrl:         ctrl,
		mockClock:    mockClock,
		mockExecutor: mockExecutor,
		usecase:      NewDeleteFleetUseCase(mockExecutor, mockClock),
	}
}
