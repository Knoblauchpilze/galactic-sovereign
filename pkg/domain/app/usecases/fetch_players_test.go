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

type fetchPlayersTestSuite struct {
	ctrl           *gomock.Controller
	mockPlayerRepo *drivenportstest.MockForManagingPlayers
	usecase        *FetchPlayersUseCase
}

func TestUnit_FetchPlayers_Get(t *testing.T) {
	t.Run("gets existing player", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)
		expected := models.Player{
			Id:       uuid.New(),
			ApiUser:  uuid.New(),
			Universe: uuid.New(),
			Name:     "my-player",
		}

		suite.mockPlayerRepo.EXPECT().
			Get(gomock.Any(), expected.Id).
			Times(1).
			Return(expected, nil)

		actual, err := suite.usecase.Get(t.Context(), expected.Id)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, expected, actual)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupFetchPlayersTestSuite(t)

		expectedErr := errors.New("stubbed error")
		suite.mockPlayerRepo.EXPECT().
			Get(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Player{}, expectedErr)

		_, err := suite.usecase.Get(t.Context(), uuid.New())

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

	return &fetchPlayersTestSuite{
		ctrl:           ctrl,
		mockPlayerRepo: mockPlayerRepo,
		usecase:        NewFetchPlayersUseCase(mockPlayerRepo),
	}
}
