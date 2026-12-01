package usecases

import (
	"errors"
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/usecases/drivenportstest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type fetchPlayersTestSuite struct {
	ctrl             *gomock.Controller
	mockPlayerRepo   *drivenportstest.MockForManagingPlayers
	mockUniverseRepo *drivenportstest.MockForFetchingUniverses
	mockExecutor     *drivenportstest.MockForExecutingSimulationStep
	mockClock        *drivenportstest.MockForFetchingTime
	usecase          *FetchPlayersUseCase
}

func TestUnit_FetchPlayers_Get(t *testing.T) {
	t.Run("calls executor with universe and timestamp", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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
			Get(gomock.Any(), player.Id).
			Times(1).
			Return(player, nil)

		actual, err := suite.usecase.Get(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, player, actual)
	})

	t.Run("retries executor when fleet event is resolved", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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
			Get(gomock.Any(), player.Id).
			Times(1).
			Return(player, nil)

		actual, err := suite.usecase.Get(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, player, actual)
	})

	t.Run("returns error when executor indicates that a planet has been updated", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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

		_, err := suite.usecase.Get(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a planet has been deleted", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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

		_, err := suite.usecase.Get(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a fleet has been created", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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

		_, err := suite.usecase.Get(t.Context(), player.Id)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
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
			Get(gomock.Any(), player.Id).
			Times(1).
			Return(models.Player{}, expectedErr)

		_, err := suite.usecase.Get(t.Context(), player.Id)

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})
}

func TestUnit_FetchPlayers_ListForApiUser(t *testing.T) {
	t.Run("lists existing players", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)

		apiUser := uuid.New()
		expected := []models.Player{
			{
				Id:       uuid.New(),
				ApiUser:  apiUser,
				Universe: uuid.New(),
				Name:     "player-1",
			},
			{
				Id:       uuid.New(),
				ApiUser:  apiUser,
				Universe: uuid.New(),
				Name:     "player-2",
			},
		}

		suite.mockPlayerRepo.EXPECT().
			ListForApiUser(gomock.Any(), apiUser).
			Times(1).
			Return(expected, nil)

		actual, err := suite.usecase.ListForApiUser(t.Context(), apiUser)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, expected, actual)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)

		expectedErr := errors.New("stubbed error")

		suite.mockPlayerRepo.EXPECT().
			ListForApiUser(gomock.Any(), gomock.Any()).
			Times(1).
			Return(nil, expectedErr)

		_, err := suite.usecase.ListForApiUser(t.Context(), uuid.New())

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})
}

func setupFetchPlayersTestSuite(t *testing.T) *fetchPlayersTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockPlayerRepo := drivenportstest.NewMockForManagingPlayers(ctrl)
	mockUniverseRepo := drivenportstest.NewMockForFetchingUniverses(ctrl)
	mockExecutor := drivenportstest.NewMockForExecutingSimulationStep(ctrl)
	mockClock := drivenportstest.NewMockForFetchingTime(ctrl)

	return &fetchPlayersTestSuite{
		ctrl:             ctrl,
		mockPlayerRepo:   mockPlayerRepo,
		mockUniverseRepo: mockUniverseRepo,
		mockExecutor:     mockExecutor,
		mockClock:        mockClock,
		usecase: NewFetchPlayersUseCase(
			mockPlayerRepo,
			mockUniverseRepo,
			mockExecutor,
			mockClock,
		),
	}
}
