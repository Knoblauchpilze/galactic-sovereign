package drivingports

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/google/uuid"
)

type ForFetchingPlayers interface {
	Get(ctx context.Context, id uuid.UUID) (models.Player, error)
	ListForApiUser(ctx context.Context, apiUser uuid.UUID) ([]models.Player, error)
}
