package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/request"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	domainservices "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/services"
)

type CreatePlayerUseCase struct {
	playerRepo   drivenports.ForManagingPlayers
	universeRepo drivenports.ForFetchingUniverses
	simulator    drivenports.ForExecutingSimulationStep
	clock        drivenports.ForFetchingTime
}

func NewCreatePlayerUseCase(
	playerRepo drivenports.ForManagingPlayers,
	universeRepo drivenports.ForFetchingUniverses,
	simulator drivenports.ForExecutingSimulationStep,
	clock drivenports.ForFetchingTime,
) *CreatePlayerUseCase {
	return &CreatePlayerUseCase{
		playerRepo:   playerRepo,
		universeRepo: universeRepo,
		simulator:    simulator,
		clock:        clock,
	}
}

func (u *CreatePlayerUseCase) Create(
	ctx context.Context,
	req request.PlayerCreationRequest,
) (models.Player, error) {
	player := request.FromPlayerCreationRequest(req)

	universe, err := u.universeRepo.Get(ctx, player.Universe)
	if err != nil {
		if err == domainerrors.ErrNotFound {
			return models.Player{}, domainerrors.ErrUniverseNotFound
		}
		return models.Player{}, err
	}

	moment := u.clock.Now(ctx)

	err = domainservices.AdvanceSimulationForUniverseUntil(ctx, u.simulator, universe.Id, moment)
	if err != nil {
		return models.Player{}, err
	}

	homeworld := player.CreateHomeworld(universe, moment)

	// In case the picked position was used, ErrCoordinateAlreadyUsed will be returned.
	// It would make sense to retry. It is needed to reload the universe in this case
	// to get an up-to-date occupancy map. This can be done if needed but at the moment
	// it's not frequent enough that it's worth handling it.
	err = u.playerRepo.Create(ctx, player, homeworld)
	if err != nil {
		return models.Player{}, err
	}

	return player, nil
}
