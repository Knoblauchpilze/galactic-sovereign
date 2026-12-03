package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	domainservices "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/services"
	"github.com/google/uuid"
)

type DeletePlayerUseCase struct {
	universeRepo drivenports.ForFetchingUniverses
	simulator    drivenports.ForExecutingSimulationStep
	clock        drivenports.ForFetchingTime
	playerRepo   drivenports.ForDeletingPlayer
}

func NewDeletePlayerUseCase(
	universeRepo drivenports.ForFetchingUniverses,
	simulator drivenports.ForExecutingSimulationStep,
	clock drivenports.ForFetchingTime,
	playerRepo drivenports.ForDeletingPlayer,
) *DeletePlayerUseCase {
	return &DeletePlayerUseCase{
		universeRepo: universeRepo,
		simulator:    simulator,
		clock:        clock,
		playerRepo:   playerRepo,
	}
}

func (u *DeletePlayerUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	universe, err := u.universeRepo.GetByPlayerId(ctx, id)
	if err != nil {
		return err
	}

	moment := u.clock.Now(ctx)

	err = domainservices.AdvanceSimulationForUniverseUntil(ctx, u.simulator, universe, moment)
	if err != nil {
		return err
	}

	err = u.playerRepo.Delete(ctx, id, playerDeletionGuard)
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
