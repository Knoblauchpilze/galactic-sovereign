package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/request"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/usecases/drivenportstest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type createPlayerTestSuite struct {
	ctrl             *gomock.Controller
	mockPlayerRepo   *drivenportstest.MockForManagingPlayers
	mockUniverseRepo *drivenportstest.MockForFetchingUniverses
	mockExecutor     *drivenportstest.MockForExecutingSimulationStep
	mockClock        *drivenportstest.MockForFetchingTime
	usecase          *CreatePlayerUseCase
}

type PlayerCreatorMock func(ctx context.Context, player models.Player, homeworld models.Planet) error

func TestUnit_CreatePlayer_Create(t *testing.T) {
	t.Run("calls executor with universe and timestamp", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		creator, capturedPlayer, capturedHomeworld := generateCapturingPlayerCreatorMock()
		suite.mockPlayerRepo.EXPECT().
			Create(gomock.Any(), gomock.Any(), gomock.Any()).
			Times(1).
			DoAndReturn(creator)

		actual, err := suite.usecase.Create(t.Context(), request)
		require.NoError(t, err, "Actual err: %v", err)

		expectedPlayer := models.Player{
			Id:        capturedPlayer.Id,
			ApiUser:   request.ApiUser,
			Universe:  request.Universe,
			Name:      request.Name,
			CreatedAt: capturedPlayer.CreatedAt,
			Version:   1,
			Homeworld: capturedHomeworld.Id,
			Planets: []models.PlayerPlanet{
				{
					Id:         capturedHomeworld.Id,
					Name:       capturedHomeworld.Name,
					Coordinate: capturedHomeworld.Coordinate,
				},
			},
		}
		assert.Equal(t, &expectedPlayer, capturedPlayer)
		assert.Equal(t, expectedPlayer, actual)

		expectedHomeworld := models.Planet{
			Id:         capturedHomeworld.Id,
			Player:     capturedPlayer.Id,
			Name:       capturedHomeworld.Name,
			Homeworld:  true,
			Coordinate: capturedHomeworld.Coordinate,
			Fields:     capturedHomeworld.Fields,
			CreatedAt:  t2,
			UpdatedAt:  t2,
			Version:    0,
			Resources: []models.PlanetResource{
				{
					Resource: universe.Resources[0].Id,
					Amount:   float64(universe.Resources[0].StartAmount),
				},
			},
			Storages: []models.PlanetResourceStorage{
				{
					Resource: universe.Resources[0].Id,
					Storage:  universe.Resources[0].StartStorage,
				},
			},
			Productions: []models.PlanetResourceProduction{
				{
					Resource:   universe.Resources[0].Id,
					Production: universe.Resources[0].StartProduction,
				},
			},
			Buildings: []models.PlanetBuilding{
				{
					Building: universe.Buildings[0].Id,
				},
			},
			Ships:          []models.PlanetShip{},
			BuildingAction: nil,
			ShipActions:    nil,
		}
		assert.Equal(t, &expectedHomeworld, capturedHomeworld)
	})

	t.Run("retries executor when fleet event is resolved", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetEventResolved,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		creator, capturedPlayer, _ := generateCapturingPlayerCreatorMock()
		suite.mockPlayerRepo.EXPECT().
			Create(gomock.Any(), gomock.Any(), gomock.Any()).
			Times(1).
			DoAndReturn(creator)

		actual, err := suite.usecase.Create(t.Context(), request)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, capturedPlayer, &actual)
	})

	t.Run("returns error when executor indicates that a planet has been updated", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.PlanetUpdated,
			Planet: &models.Planet{
				Id:     uuid.New(),
				Player: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a planet has been deleted", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.PlanetDeleted,
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a fleet has been created", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetCreated,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when executor indicates that a fleet has been cancelled", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		result := models.SimulationStepResult{
			Resolution: models.FleetCancelled,
			Fleet: &models.Fleet{
				Id: uuid.New(),
			},
		}
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(result, nil)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrInvalidSimulationStepResult, "Actual err: %v", err)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockClock.EXPECT().Now(gomock.Any()).Times(1).Return(t2)
		suite.mockExecutor.EXPECT().
			ExecuteFleetForUniverse(gomock.Any(), universe.Id, t2, gomock.Any()).
			Times(1).
			Return(models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent)
		expectedErr := errors.New("stubbed error")
		suite.mockPlayerRepo.EXPECT().
			Create(gomock.Any(), gomock.Any(), gomock.Any()).
			Times(1).
			Return(expectedErr)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})

	t.Run("returns error when universe is not found", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		universe := generateTestUniverse()
		request := generateTestPlayerRequest(universe)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Universe{}, domainerrors.ErrNotFound)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrUniverseNotFound, "Actual err: %v", err)
	})
}

func setupCreatePlayerTestSuite(t *testing.T) *createPlayerTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockPlayerRepo := drivenportstest.NewMockForManagingPlayers(ctrl)
	mockUniverseRepo := drivenportstest.NewMockForFetchingUniverses(ctrl)
	mockExecutor := drivenportstest.NewMockForExecutingSimulationStep(ctrl)
	mockClock := drivenportstest.NewMockForFetchingTime(ctrl)

	return &createPlayerTestSuite{
		ctrl:             ctrl,
		mockPlayerRepo:   mockPlayerRepo,
		mockUniverseRepo: mockUniverseRepo,
		mockExecutor:     mockExecutor,
		mockClock:        mockClock,
		usecase: NewCreatePlayerUseCase(
			mockPlayerRepo,
			mockUniverseRepo,
			mockExecutor,
			mockClock,
		),
	}
}

func generateTestUniverse() models.Universe {
	return models.Universe{
		Id: uuid.New(),
		Resources: []models.Resource{
			{
				Id:              metalResourceId,
				StartAmount:     145,
				StartStorage:    226,
				StartProduction: 897,
			},
		},
		Buildings: []models.Building{{Id: uuid.New()}},
		OccupancyMap: models.OccupancyMap{
			Topology: models.UniverseTopology{
				Galaxies:     2,
				SolarSystems: 14,
				Orbits:       17,
			},
			UsedSlots: make(map[models.Coordinate]uuid.UUID),
		},
	}
}

func generateTestPlayerRequest(universe models.Universe) request.PlayerCreationRequest {
	return request.PlayerCreationRequest{
		ApiUser:  uuid.New(),
		Universe: universe.Id,
		Name:     "the-best-player",
	}
}

func generateCapturingPlayerCreatorMock() (PlayerCreatorMock, *models.Player, *models.Planet) {
	var capturedPlayer models.Player
	var capturedHomeworld models.Planet

	creator := func(ctx context.Context, player models.Player, homeworld models.Planet) error {
		capturedPlayer = player
		capturedHomeworld = homeworld

		return nil
	}

	return creator, &capturedPlayer, &capturedHomeworld
}
