package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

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
	usecase          *CreatePlayerUseCase
}

func TestUnit_CreatePlayer_Create(t *testing.T) {
	universe := models.Universe{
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

	request := request.PlayerCreationRequest{
		ApiUser:  uuid.New(),
		Universe: uuid.New(),
		Name:     "the-best-player",
	}

	t.Run("persists created player", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		var captured models.Player
		var capturedHomeworld models.Planet
		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), request.Universe).
			Times(1).
			Return(universe, nil)
		suite.mockPlayerRepo.EXPECT().
			Create(gomock.Any(), gomock.AssignableToTypeOf(captured), gomock.AssignableToTypeOf(capturedHomeworld)).
			Times(1).
			DoAndReturn(func(ctx context.Context, player models.Player, planet models.Planet) error {
				captured = player
				capturedHomeworld = planet
				return nil
			})

		beforeInsertion := time.Now()

		actual, err := suite.usecase.Create(t.Context(), request)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, request.Name, captured.Name)
		assert.True(t, beforeInsertion.Before(captured.CreatedAt))
		assert.Equal(t, 0, captured.Version)
		assert.Equal(t, captured, actual)

		expectedPlanet := models.PlayerPlanet{
			Id:         capturedHomeworld.Id,
			Name:       capturedHomeworld.Name,
			Coordinate: capturedHomeworld.Coordinate,
		}
		assert.Equal(t, []models.PlayerPlanet{expectedPlanet}, captured.Planets)

		assert.Equal(t, captured.Id, capturedHomeworld.Player)
		assert.True(t, capturedHomeworld.Homeworld)
		expectedResources := []models.PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   145,
			},
		}
		assert.Equal(t, expectedResources, capturedHomeworld.Resources)
		expectedStorages := []models.PlanetResourceStorage{
			{
				Resource: metalResourceId,
				Storage:  226,
			},
		}
		assert.Equal(t, expectedStorages, capturedHomeworld.Storages)
		expectedProductions := []models.PlanetResourceProduction{
			{
				Resource:   metalResourceId,
				Building:   nil,
				Production: 897,
			},
		}
		assert.Equal(t, expectedProductions, capturedHomeworld.Productions)
		expectedBuildings := []models.PlanetBuilding{
			{
				Building: universe.Buildings[0].Id,
				Level:    0,
			},
		}
		assert.Equal(t, expectedBuildings, capturedHomeworld.Buildings)
		assert.Nil(t, capturedHomeworld.BuildingAction)
	})

	t.Run("returns error when universe is not found", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Universe{}, domainerrors.ErrNotFound)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, domainerrors.ErrUniverseNotFound, "Actual err: %v", err)
	})

	t.Run("returns error when creation fails", func(t *testing.T) {
		suite := setupCreatePlayerTestSuite(t)

		suite.mockUniverseRepo.EXPECT().
			Get(gomock.Any(), gomock.Any()).
			Times(1).
			Return(universe, nil)
		expectedErr := errors.New("stubbed error")
		suite.mockPlayerRepo.EXPECT().
			Create(gomock.Any(), gomock.Any(), gomock.Any()).
			Times(1).
			Return(expectedErr)

		_, err := suite.usecase.Create(t.Context(), request)

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})
}

func setupCreatePlayerTestSuite(t *testing.T) *createPlayerTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockPlayerRepo := drivenportstest.NewMockForManagingPlayers(ctrl)
	mockUniverseRepo := drivenportstest.NewMockForFetchingUniverses(ctrl)

	return &createPlayerTestSuite{
		ctrl:             ctrl,
		mockPlayerRepo:   mockPlayerRepo,
		mockUniverseRepo: mockUniverseRepo,
		usecase: NewCreatePlayerUseCase(
			mockPlayerRepo,
			mockUniverseRepo,
		),
	}
}
