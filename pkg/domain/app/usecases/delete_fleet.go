package usecases

import (
	"context"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/errors"
	"github.com/google/uuid"
)

type DeleteFleetUseCase struct {
}

func NewDeleteFleetUseCase() *DeleteFleetUseCase {
	return &DeleteFleetUseCase{}
}

func (u *DeleteFleetUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return errors.ErrNotImplemented
}
