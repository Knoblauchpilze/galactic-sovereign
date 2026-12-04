package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	domainservices "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/services"
	"github.com/google/uuid"
)

type FetchPlayersUseCase struct {
	playerRepo   drivenports.ForManagingPlayers
	universeRepo drivenports.ForFetchingUniverses
	simulator    drivenports.ForExecutingSimulationStep
	clock        drivenports.ForFetchingTime
}

func NewFetchPlayersUseCase(
	playerRepo drivenports.ForManagingPlayers,
	universeRepo drivenports.ForFetchingUniverses,
	simulator drivenports.ForExecutingSimulationStep,
	clock drivenports.ForFetchingTime,
) *FetchPlayersUseCase {
	return &FetchPlayersUseCase{
		playerRepo:   playerRepo,
		universeRepo: universeRepo,
		simulator:    simulator,
		clock:        clock,
	}
}

func (u *FetchPlayersUseCase) Get(ctx context.Context, id uuid.UUID) (models.Player, error) {
	universe, err := u.universeRepo.GetByPlayerId(ctx, id)
	if err != nil {
		return models.Player{}, err
	}

	moment := u.clock.Now(ctx)

	err = domainservices.AdvanceSimulationForUniverseUntil(ctx, u.simulator, universe, moment)
	if err != nil {
		return models.Player{}, err
	}

	return u.playerRepo.Get(ctx, id)
}

func (u *FetchPlayersUseCase) ListForApiUser(ctx context.Context, apiUser uuid.UUID) ([]models.Player, error) {
	universes, err := u.universeRepo.GetByApiUser(ctx, apiUser)
	if err != nil {
		return []models.Player{}, err
	}

	moment := u.clock.Now(ctx)

	for _, universe := range universes {
		err = domainservices.AdvanceSimulationForUniverseUntil(ctx, u.simulator, universe, moment)
		if err != nil {
			return []models.Player{}, err
		}
	}

	return u.playerRepo.ListForApiUser(ctx, apiUser)
}
