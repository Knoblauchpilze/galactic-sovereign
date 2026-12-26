package drivenadapters

import (
	"context"
	"time"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/db"
	"github.com/Knoblauchpilze/backend-toolkit/pkg/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/mappers"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/google/uuid"
)

const (
	// https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS
	// This variant allows to lock a planet and allow foreign key checks
	// typically to insert a fleet while checking that the corresponding
	// destination planet (which might be subject to another lock) still
	// exists.
	lockUniverseForUpdateQuery = `
SELECT
	id
FROM
	universe
WHERE
	id = $1
FOR NO KEY UPDATE`

	lockPlanetUniverseForUpdateQuery = `
SELECT
	p.id
FROM
	universe AS u
	INNER JOIN player AS pl ON pl.universe = u.id
	INNER JOIN planet AS p ON p.player = pl.id
WHERE
	p.id = $1
FOR NO KEY UPDATE OF u`

	getFirstUnresolvedFleetEventQuery = `
WITH target_universe AS (
	SELECT
		pl.universe
	FROM
		planet AS p
		INNER JOIN player AS pl ON pl.id = p.player
	WHERE
		p.id = $2
)
SELECT
	fe.fleet,
	fe.next_event_at,
	fe.event_type
FROM
	fleet_event AS fe
	INNER JOIN fleet AS f ON f.id = fe.fleet
	INNER JOIN planet AS p ON p.id = f.source
	INNER JOIN player AS pl ON pl.id = p.player
WHERE
	fe.next_event_at <= $1
	AND pl.universe = (SELECT universe FROM target_universe)
ORDER BY
	fe.next_event_at ASC,
	fe.fleet ASC
LIMIT 1`

	getFirstUnresolvedFleetEventByUniverseQuery = `
SELECT
	fe.fleet,
	fe.next_event_at,
	fe.event_type
FROM
	fleet_event AS fe
	INNER JOIN fleet AS f ON f.id = fe.fleet
	INNER JOIN planet AS p ON p.id = f.source
	INNER JOIN player AS pl ON pl.id = p.player
WHERE
	fe.next_event_at <= $1
	AND pl.universe = $2
ORDER BY
	fe.next_event_at ASC,
	fe.fleet ASC
LIMIT 1`
)

type SimulationStepExecutor struct {
	conn database.Connection
}

type fleetEvent struct {
	Fleet       uuid.UUID
	NextEventAt time.Time
	EventType   mappers.DbFleetEventType
}

func NewSimulationStepExecutor(conn database.Connection) *SimulationStepExecutor {
	return &SimulationStepExecutor{
		conn: conn,
	}
}

func (s *SimulationStepExecutor) Execute(
	ctx context.Context,
	planetId uuid.UUID,
	timestamp time.Time,
	simulate models.SimulationStepResolver,
) (models.SimulationStepResult, error) {
	tx, err := s.conn.BeginTx(ctx)
	if err != nil {
		return models.SimulationStepResult{}, err
	}
	defer tx.Close(ctx)

	err = lockPlanetUniverseForUpdate(ctx, tx, planetId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	fleetEvent, err := resolveNextFleetEvent(ctx, tx, timestamp, planetId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}
	event, err := maybeLoadFleetEvent(ctx, tx, fleetEvent)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	var simulationCtx simulationStepContext

	if event != nil {
		simulationCtx = *newFleetStepContext(*event, simulate)
	} else {
		planet, err := loadPlanetAndDetails(ctx, tx, planetId)
		if err != nil {
			return models.SimulationStepResult{}, err
		}

		simulationCtx = *newPlanetStepContext(planet, false, simulate)
	}

	result, err := simulationCtx.resolve(ctx, tx, timestamp)
	if err != nil {
		// There's no point in checking the error here: it is not logged
		// and there's already an error pending.
		// nolint:errcheck
		tx.Rollback()

		return models.SimulationStepResult{}, err
	}

	return result, nil
}

func (s *SimulationStepExecutor) ExecuteFleetForUniverse(
	ctx context.Context,
	universeId uuid.UUID,
	timestamp time.Time,
	simulate models.SimulationStepResolver,
) (models.SimulationStepResult, error) {
	tx, err := s.conn.BeginTx(ctx)
	if err != nil {
		return models.SimulationStepResult{}, err
	}
	defer tx.Close(ctx)

	err = lockUniverseForUpdate(ctx, tx, universeId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	fleetEvent, err := resolveNextFleetEventByUniverse(ctx, tx, timestamp, universeId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	// This is the main difference between this function and Execute or ExecuteForDelete:
	// in case there are no fleet events available, the function returns a sentinel error.
	// This allows callers to stop whenever all pending fleet events have been resolved.
	if fleetEvent == nil {
		return models.SimulationStepResult{}, domainerrors.ErrNoFleetEvent
	}

	event, err := maybeLoadFleetEvent(ctx, tx, fleetEvent)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	simulationCtx := *newFleetStepContext(*event, simulate)

	result, err := simulationCtx.resolve(ctx, tx, timestamp)
	if err != nil {
		// There's no point in checking the error here: it is not logged
		// and there's already an error pending.
		// nolint:errcheck
		tx.Rollback()

		return models.SimulationStepResult{}, err
	}

	return result, nil
}

func (s *SimulationStepExecutor) ExecuteForDelete(
	ctx context.Context,
	planetId uuid.UUID,
	timestamp time.Time,
	simulate models.SimulationStepResolver,
) (models.SimulationStepResult, error) {
	tx, err := s.conn.BeginTx(ctx)
	if err != nil {
		return models.SimulationStepResult{}, err
	}
	defer tx.Close(ctx)

	err = lockPlanetUniverseForUpdate(ctx, tx, planetId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	fleetEvent, err := resolveNextFleetEvent(ctx, tx, timestamp, planetId)
	if err != nil {
		return models.SimulationStepResult{}, err
	}
	event, err := maybeLoadFleetEvent(ctx, tx, fleetEvent)
	if err != nil {
		return models.SimulationStepResult{}, err
	}

	var simulationCtx simulationStepContext

	if event != nil {
		simulationCtx = *newFleetStepContext(*event, simulate)
	} else {
		planet, err := loadPlanetAndDetails(ctx, tx, planetId)
		if err != nil {
			return models.SimulationStepResult{}, err
		}

		simulationCtx = *newPlanetStepContext(planet, true, simulate)
	}

	result, err := simulationCtx.resolve(ctx, tx, timestamp)
	if err != nil {
		// There's no point in checking the error here: it is not logged
		// and there's already an error pending.
		// nolint:errcheck
		tx.Rollback()

		return models.SimulationStepResult{}, err
	}

	return result, nil
}

func (s *SimulationStepExecutor) ExecuteForRecall(
	ctx context.Context,
	fleetId uuid.UUID,
	timestamp time.Time,
	simulate models.SimulationStepResolver,
) (models.SimulationStepResult, error) {
	// TODO: Implement this
	return models.SimulationStepResult{}, errors.ErrNotImplemented
}

func resolveNextFleetEvent(
	ctx context.Context,
	tx database.Transaction,
	timestamp time.Time,
	planetId uuid.UUID,
) (*fleetEvent, error) {
	maybeFleetEvent, err := db.QueryOneTx[fleetEvent](
		ctx,
		tx,
		getFirstUnresolvedFleetEventQuery,
		timestamp,
		planetId,
	)
	if err == db.ErrNoMatchingRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &maybeFleetEvent, nil
}

func resolveNextFleetEventByUniverse(
	ctx context.Context,
	tx database.Transaction,
	timestamp time.Time,
	universeId uuid.UUID,
) (*fleetEvent, error) {
	maybeFleetEvent, err := db.QueryOneTx[fleetEvent](
		ctx,
		tx,
		getFirstUnresolvedFleetEventByUniverseQuery,
		timestamp,
		universeId,
	)
	if err == db.ErrNoMatchingRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &maybeFleetEvent, nil
}

func maybeLoadFleetEvent(ctx context.Context,
	tx database.Transaction,
	event *fleetEvent,
) (*models.FleetEventContext, error) {
	if event == nil {
		return nil, nil
	}

	fleet, err := loadFleetAndDetails(ctx, tx, event.Fleet)
	if err != nil {
		return nil, err
	}

	var planet *models.Planet
	switch event.EventType.ToDomain() {
	case models.ArrivalEvent:
		if fleet.Destination.Target != nil {
			var rawPlanet models.Planet
			rawPlanet, err = loadPlanetAndDetails(ctx, tx, *fleet.Destination.Target)
			planet = &rawPlanet
		}
	case models.ReturnEvent:
		var rawPlanet models.Planet
		rawPlanet, err = loadPlanetAndDetails(ctx, tx, fleet.Source)
		planet = &rawPlanet
	default:
		return nil, domainerrors.ErrUnsupportedFleetStatus
	}
	if err != nil {
		return nil, err
	}

	out := &models.FleetEventContext{
		Timestamp: event.NextEventAt,
		Fleet:     fleet,
		Planet:    planet,
	}

	return out, nil
}

func lockUniverseForUpdate(ctx context.Context, tx database.Transaction, universe uuid.UUID) error {
	actual, err := db.QueryOneTx[uuid.UUID](ctx, tx, lockUniverseForUpdateQuery, universe)
	if err != nil {
		return parseDbError(err)
	}
	if actual != universe {
		return domainerrors.ErrNotFound
	}

	return nil
}

func lockPlanetUniverseForUpdate(ctx context.Context, tx database.Transaction, planet uuid.UUID) error {
	actual, err := db.QueryOneTx[uuid.UUID](ctx, tx, lockPlanetUniverseForUpdateQuery, planet)
	if err != nil {
		return parseDbError(err)
	}
	if actual != planet {
		return domainerrors.ErrNotFound
	}

	return nil
}
