package drivingports

import (
	"context"

	"github.com/google/uuid"
)

type ForDeletingPlayer interface {
	Delete(ctx context.Context, id uuid.UUID) error
}
