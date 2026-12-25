package drivenadapters

import (
	"context"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/db"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	drivenports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driven"
	"github.com/google/uuid"
)

const (
	lockPlayerForUpdateQuery = `
SELECT
	id
FROM
	player
WHERE
	id = $1
FOR UPDATE`

	lockPlayerUniverseForUpdateQuery = `
SELECT
	p.id
FROM
	universe AS u
	INNER JOIN player AS p ON p.universe = u.id
WHERE
	p.id = $1
FOR NO KEY UPDATE OF u`

	listFleetImpactQuery = `
SELECT
	f.id AS fleet_id,
	psource.player = $1 AS outgoing,
	COALESCE(pdest.player = $1, false) AS incoming
FROM
	fleet AS f
	INNER JOIN planet AS psource ON psource.id = f.source
	INNER JOIN fleet_destination AS fd ON fd.fleet = f.id
	LEFT JOIN planet as pdest ON pdest.id = fd.planet
WHERE
	psource.player = $1
	OR pdest.player = $1`
)

type PlayerDeleter struct {
	conn database.Connection
}

func NewPlayerDeleter(conn database.Connection) *PlayerDeleter {
	return &PlayerDeleter{
		conn: conn,
	}
}

func (m *PlayerDeleter) Delete(
	ctx context.Context,
	id uuid.UUID,
	deleter drivenports.PlayerDeleter,
) error {
	tx, err := m.conn.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Close(ctx)

	err = lockPlayerUniverseForUpdate(ctx, tx, id)
	if err != nil {
		return err
	}

	actual, err := db.QueryOneTx[uuid.UUID](ctx, tx, lockPlayerForUpdateQuery, id)
	if err != nil {
		return parseDbError(err)
	}
	if actual != id {
		return domainerrors.ErrNotFound
	}

	player, err := loadPlayerAndDetails(ctx, tx, id)
	if err != nil {
		return err
	}

	fleetImpacts, err := db.QueryAllTx[models.PlayerFleetImpact](ctx, tx, listFleetImpactQuery, id)
	if err != nil {
		return err
	}

	err = deleter(player, fleetImpacts)
	if err != nil {
		// There's no point in checking the error here: it is not logged
		// and there's already an error pending.
		// nolint:errcheck
		tx.Rollback()

		return err
	}

	return deletePlayerAndDetails(ctx, tx, player)
}

func lockPlayerUniverseForUpdate(ctx context.Context, tx database.Transaction, player uuid.UUID) error {
	actual, err := db.QueryOneTx[uuid.UUID](ctx, tx, lockPlayerUniverseForUpdateQuery, player)
	if err != nil {
		return parseDbError(err)
	}
	if actual != player {
		return domainerrors.ErrNotFound
	}

	return nil
}
