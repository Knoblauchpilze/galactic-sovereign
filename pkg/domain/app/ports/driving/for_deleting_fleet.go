package drivingports

import (
	"context"

	"github.com/google/uuid"
)

type ForDeletingFleet interface {
	Delete(ctx context.Context, id uuid.UUID) error
}
