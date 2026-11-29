package drivingports

import (
	"context"

	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/request"
)

type ForCreatingPlayer interface {
	Create(ctx context.Context, req request.PlayerCreationRequest) (models.Player, error)
}
