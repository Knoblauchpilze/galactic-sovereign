package usecases

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	domainservices "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/services"
	"github.com/google/uuid"
)

type DeleteFleetUseCase struct {
	simulator drivenports.ForExecutingSimulationStep
	clock     drivenports.ForFetchingTime
}

func NewDeleteFleetUseCase(
	simulator drivenports.ForExecutingSimulationStep,
	clock drivenports.ForFetchingTime,
) *DeleteFleetUseCase {
	return &DeleteFleetUseCase{
		simulator: simulator,
		clock:     clock,
	}
}

func (u *DeleteFleetUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	moment := u.clock.Now(ctx)

	// TODO: Should probably be a new domain service and another deletion guard
	result, err := domainservices.AdvanceSimulationForRecallUntil(ctx, u.simulator, id, moment, planetDeletionGuard)
	if err != nil {
		return err
	}

	if result.Resolution != models.FleetCancelled {
		return domainerrors.ErrInvalidSimulationStepResult
	}

	return nil
}
