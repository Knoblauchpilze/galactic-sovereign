package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	"github.com/google/uuid"
)

type DeletePlayerUseCase struct {
	playerRepo drivenports.ForManagingPlayers
}

func NewDeletePlayerUseCase(
	playerRepo drivenports.ForManagingPlayers,
) *DeletePlayerUseCase {
	return &DeletePlayerUseCase{
		playerRepo: playerRepo,
	}
}

func (u *DeletePlayerUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	// TODO: Create a dedicated port named e.g. ForDeletingPlayer which has the following function:
	// Delete(ctx context.Context, plqyer uuid.UUID, guard PlayerDeletionGuard) error
	// With:
	// type PlayerDeletionGuard func(models.Player, []models.PlayerFleetImpact) error
	// This allows the guard to check for fleets
	// https://github.com/Knoblauchpilze/galactic-sovereign/commit/54e97f1f7d6d7c4b0d2ee0a4a68dab18e32a13ca

	// TODO: The simulation step should probably be ran to get the updated planet count
	player, err := u.playerRepo.Get(ctx, id)
	if err != nil {
		if err == domainerrors.ErrNotFound {
			return nil
		}

		return err
	}

	err = u.playerRepo.Delete(ctx, player)
	if err != nil {
		return err
	}

	return nil
}

func playerDeletionGuard(player models.Player, fleetImpacts []models.PlayerFleetImpact) error {
	if len(fleetImpacts) > 0 {
		return domainerrors.ErrFleetInFlight
	}

	return nil
}
