package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	"github.com/google/uuid"
)

type FetchPlayersUseCase struct {
	playerRepo drivenports.ForManagingPlayers
}

func NewFetchPlayersUseCase(
	playerRepo drivenports.ForManagingPlayers,
) *FetchPlayersUseCase {
	return &FetchPlayersUseCase{
		playerRepo: playerRepo,
	}
}

func (u *FetchPlayersUseCase) Get(ctx context.Context, id uuid.UUID) (models.Player, error) {
	return u.playerRepo.Get(ctx, id)
}

func (u *FetchPlayersUseCase) ListForApiUser(ctx context.Context, apiUser uuid.UUID) ([]models.Player, error) {
	return u.playerRepo.ListForApiUser(ctx, apiUser)
}
