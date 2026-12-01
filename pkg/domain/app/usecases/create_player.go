package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/request"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
)

type CreatePlayerUseCase struct {
	playerRepo   drivenports.ForManagingPlayers
	universeRepo drivenports.ForFetchingUniverses
}

func NewCreatePlayerUseCase(
	playerRepo drivenports.ForManagingPlayers,
	universeRepo drivenports.ForFetchingUniverses,
) *CreatePlayerUseCase {
	return &CreatePlayerUseCase{
		playerRepo:   playerRepo,
		universeRepo: universeRepo,
	}
}

func (u *CreatePlayerUseCase) Create(
	ctx context.Context,
	req request.PlayerCreationRequest,
) (models.Player, error) {
	// TODO: Run the simulation through ExecuteFleetForUniverse and then perform
	// the creation.
	player := request.FromPlayerCreationRequest(req)

	universe, err := u.universeRepo.Get(ctx, player.Universe)
	if err != nil {
		if err == domainerrors.ErrNotFound {
			return models.Player{}, domainerrors.ErrUniverseNotFound
		}
		return models.Player{}, err
	}

	homeworld := player.CreateHomeworld(universe)

	// TODO: Could be that the planet was used, in which case an optimistic lock error will be returned
	// The actual error will be ErrCoordinateAlreadyUsed. Probably it would make sense to retry. It is
	// needed to reload the universe in this case to get an up-to-date occupancy map.
	err = u.playerRepo.Create(ctx, player, homeworld)
	if err != nil {
		return models.Player{}, err
	}

	return player, nil
}
