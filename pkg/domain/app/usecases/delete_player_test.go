package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/usecases/drivenportstest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type deletePlayerTestSuite struct {
	ctrl             *gomock.Controller
	mockUniverseRepo *drivenportstest.MockForFetchingUniverses
	mockClock        *drivenportstest.MockForFetchingTime
	mockExecutor     *drivenportstest.MockForExecutingSimulationStep
	mockPlayerRepo   *drivenportstest.MockForDeletingPlayer
	usecase          *DeletePlayerUseCase
}

type PlayerDeleterMock func(context.Context, uuid.UUID, drivenports.PlayerDeleter) error

func TestUnit_DeletePlayer_Delete(t *testing.T) {
	t.Run("calls executor with universe and timestamp", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			Return(nil)

		err := suite.usecase.Delete(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("retries executor when fleet event is resolved", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			Return(nil)

		err := suite.usecase.Delete(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a planet has been updated", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet: &models.Planet{
				Id:     uuid.New(),
				Player: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a planet has been deleted", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a fleet has been created", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a fleet has been cancelled", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		expectedErr := errors.New("stubbed error")
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			Return(expectedErr)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})

	t.Run("succeeds when player has no fleet", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		deleter := generatePlayerDeleterApplierMock(player, []models.PlayerFleetImpact{})
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			DoAndReturn(deleter)

		err := suite.usecase.Delete(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("returns error when player has incoming fleets", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		fleets := []models.PlayerFleetImpact{
			{FleetId: uuid.New(), Outgoing: false, Incoming: true},
		}
		deleter := generatePlayerDeleterApplierMock(player, fleets)
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			DoAndReturn(deleter)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)
	})

	t.Run("returns error when player has outgoing fleets", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)
		player := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockUniverseRepo.EXPECT().
			GetByPlayerId(gomock.Any(), player.Id).
			Times(1).
			Return(player.Universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), player.Universe, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		fleets := []models.PlayerFleetImpact{
			{FleetId: uuid.New(), Outgoing: true, Incoming: false},
		}
		deleter := generatePlayerDeleterApplierMock(player, fleets)
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player.Id, gomock.Any()).
			Times(1).
			DoAndReturn(deleter)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrFleetInFlight, "Actual err: %v", err)
	})
}

func setupDeletePlayerTestSuite(t *testing.T) *deletePlayerTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)

	mockUniverseRepo := drivenportstest.NewMockForFetchingUniverses(ctrl)
	mockClock := drivenportstest.NewMockForFetchingTime(ctrl)
	mockExecutor := drivenportstest.NewMockForExecutingSimulationStep(ctrl)
	mockPlayerRepo := drivenportstest.NewMockForDeletingPlayer(ctrl)

	return &deletePlayerTestSuite{
		ctrl:             ctrl,
		mockUniverseRepo: mockUniverseRepo,
		mockClock:        mockClock,
		mockExecutor:     mockExecutor,
		mockPlayerRepo:   mockPlayerRepo,
		usecase: NewDeletePlayerUseCase(
			mockUniverseRepo,
			mockExecutor,
			mockClock,
			mockPlayerRepo,
		),
	}
}

// generatePlanetSimulatorRecorderMock genrates a function mock for the simulation step
// exeuctor which applies the provided resolver to a known planet.
// The planet is provided as a pointer to the resolver which means it will be able to
// capture changes persisted to it.
func generatePlayerDeleterApplierMock(
	player models.Player,
	fleets []models.PlayerFleetImpact,
) PlayerDeleterMock {
	return func(
		_ context.Context,
		_ uuid.UUID,
		deleter drivenports.PlayerDeleter,
	) error {
		return deleter(player, fleets)
	}
}
