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

type deletePlayerTestSuite struct {
	ctrl           *gomock.Controller
	mockPlayerRepo *drivenportstest.MockForManagingPlayers
	usecase        *DeletePlayerUseCase
}

func TestUnit_DeletePlayer_Delete(t *testing.T) {
	t.Run("deletes existing player", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)

		player := models.Player{Id: uuid.New()}

		suite.mockPlayerRepo.EXPECT().
			Get(gomock.Any(), player.Id).
			Times(1).
			Return(player, nil)
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), player).
			Times(1).
			Return(nil)

		err := suite.usecase.Delete(t.Context(), player.Id)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("succeeds when building action is not found", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)

		playerId := uuid.New()

		suite.mockPlayerRepo.EXPECT().
			Get(gomock.Any(), playerId).
			Times(1).
			Return(models.Player{}, domainerrors.ErrNotFound)

		err := suite.usecase.Delete(t.Context(), playerId)
		require.NoError(t, err, "Actual err: %v", err)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		suite := setupDeletePlayerTestSuite(t)

		player := models.Player{Id: uuid.New()}

		suite.mockPlayerRepo.EXPECT().
			Get(gomock.Any(), player.Id).
			Times(1).
			Return(player, nil)
		expectedErr := errors.New("stubbed error")
		suite.mockPlayerRepo.EXPECT().
			Delete(gomock.Any(), gomock.Any()).
			Times(1).
			Return(expectedErr)

		err := suite.usecase.Delete(t.Context(), player.Id)

		assert.ErrorIs(t, err, expectedErr, "Actual err: %v", err)
	})
}

func setupDeletePlayerTestSuite(t *testing.T) *deletePlayerTestSuite {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockPlayerRepo := drivenportstest.NewMockForManagingPlayers(ctrl)

	return &deletePlayerTestSuite{
		ctrl:           ctrl,
		mockPlayerRepo: mockPlayerRepo,
		usecase:        NewDeletePlayerUseCase(mockPlayerRepo),
	}
}
