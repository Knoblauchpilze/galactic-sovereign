package drivenadapters

import (
	"context"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/db"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/mappers"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/google/uuid"
)

const (
	createFleetQuery = `
INSERT INTO
	fleet (id, source, mission, created_at, updated_at, version)
	VALUES ($1, $2, $3, $4, $5, $6)`

	createFleetDestinationQuery = `
INSERT INTO
	fleet_destination (fleet, galaxy, solar_system, position, planet)
	VALUES ($1, $2, $3, $4, $5)`

	createFleetFlightQuery = `
INSERT INTO
	fleet_flight (fleet, arrival_at, return_at, status)
	VALUES ($1, $2, $3, $4)`

	createFleetShipQuery = `
INSERT INTO
	fleet_ship (fleet, ship, count)
	VALUES ($1, $2, $3)`

	createFleetResourceQuery = `
INSERT INTO
	fleet_resource (fleet, resource, amount)
	VALUES ($1, $2, $3)`

	getFleetQuery = `
SELECT
	f.id,
	f.source,
	f.mission,
	fd.galaxy,
	fd.solar_system,
	fd.position,
	fd.planet AS target,
	ff.arrival_at,
	ff.return_at,
	ff.status,
	f.created_at,
	f.updated_at,
	f.version
FROM
	fleet AS f
	LEFT JOIN fleet_destination AS fd ON fd.fleet = f.id
	LEFT JOIN fleet_flight AS ff ON ff.fleet = f.id
WHERE
	f.id = $1`

	listShipForFleetQuery = `
SELECT
	ship,
	count
FROM
	fleet_ship
WHERE
	fleet = $1`

	listResourceForFleetQuery = `
SELECT
	resource,
	amount
FROM
	fleet_resource
WHERE
	fleet = $1`

	updateFleetQuery = `
UPDATE
	fleet
SET
	version = $1,
	updated_at = $2
WHERE
	id = $3
	AND version = $4
	`

	updateFleetFlightQuery = `
UPDATE
	fleet_flight
SET
	arrival_at = $1,
	return_at = $2,
	status = $3
WHERE
	fleet = $4`

	upsertFleetEventQuery = `
INSERT INTO
	fleet_event (fleet, next_event_at, event_type)
	VALUES ($1, $2, $3)
ON CONFLICT (fleet) DO UPDATE
SET
	next_event_at = excluded.next_event_at,
	event_type = excluded.event_type`

	deleteFleetEventQuery       = `DELETE FROM fleet_event WHERE fleet = $1`
	deleteFleetFlightQuery      = `DELETE FROM fleet_flight WHERE fleet = $1`
	deleteFleetDestinationQuery = `DELETE FROM fleet_destination WHERE fleet = $1`
	deleteFleetResourcesQuery   = `DELETE FROM fleet_resource WHERE fleet = $1`
	deleteFleetShipsQuery       = `DELETE FROM fleet_ship WHERE fleet = $1`
	deleteFleetQuery            = `DELETE FROM fleet WHERE id = $1`

	listFleetForPlayerQuery = `
SELECT
	f.id
FROM
	fleet AS f
	INNER JOIN planet AS psource ON psource.id = f.source
	INNER JOIN fleet_destination AS fd ON fd.fleet = f.id
	LEFT JOIN planet AS pdest ON pdest.id = fd.planet
	INNER JOIN fleet_event AS fe ON fe.fleet = f.id
	INNER JOIN fleet_flight AS ff ON ff.fleet = f.id
WHERE
	psource.player = $1
	OR (pdest.player = $1 AND ff.status = 'OUTBOUND')
ORDER BY
	fe.next_event_at,
	f.created_at,
	f.id`
)

type FleetRepository struct {
	conn database.Connection
}

func NewFleetRepository(conn database.Connection) *FleetRepository {
	return &FleetRepository{
		conn: conn,
	}
}

func (r *FleetRepository) ListForPlayer(ctx context.Context, player uuid.UUID) ([]models.Fleet, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Close(ctx)

	fleetIds, err := db.QueryAllTx[uuid.UUID](ctx, tx, listFleetForPlayerQuery, player)
	if err != nil {
		return nil, err
	}

	fleets := make([]models.Fleet, 0, len(fleetIds))
	for _, id := range fleetIds {
		fleet, err := loadFleetAndDetails(ctx, tx, id)
		if err != nil {
			return nil, err
		}

		fleets = append(fleets, fleet)
	}

	return fleets, nil
}

func createFleetWithDetails(
	ctx context.Context,
	tx database.Transaction,
	fleet models.Fleet,
) error {
	_, err := tx.Exec(
		ctx,
		createFleetQuery,
		fleet.Id,
		fleet.Source,
		fleet.Mission,
		fleet.CreatedAt,
		fleet.UpdatedAt,
		fleet.Version,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		ctx,
		createFleetDestinationQuery,
		fleet.Id,
		fleet.Destination.Coordinate.Galaxy,
		fleet.Destination.Coordinate.SolarSystem,
		fleet.Destination.Coordinate.Position,
		fleet.Destination.Target,
	)
	if err != nil {
		return parseDbError(err)
	}

	_, err = tx.Exec(
		ctx,
		createFleetFlightQuery,
		fleet.Id,
		fleet.Schedule.ArrivalAt,
		fleet.Schedule.ReturnAt,
		fleet.Schedule.Status,
	)
	if err != nil {
		return parseDbError(err)
	}

	_, err = tx.Exec(
		ctx,
		upsertFleetEventQuery,
		fleet.Id,
		fleet.Schedule.ArrivalAt,
		models.ArrivalEvent,
	)
	if err != nil {
		return parseDbError(err)
	}

	for _, s := range fleet.Ships {
		_, err := tx.Exec(
			ctx,
			createFleetShipQuery,
			fleet.Id,
			s.Ship,
			s.Count,
		)
		if err != nil {
			return err
		}
	}

	for _, r := range fleet.Resources {
		_, err := tx.Exec(
			ctx,
			createFleetResourceQuery,
			fleet.Id,
			r.Resource,
			r.Amount,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func loadFleetAndDetails(
	ctx context.Context,
	tx database.Transaction,
	id uuid.UUID,
) (models.Fleet, error) {
	dbFleet, err := db.QueryOneTx[mappers.DbFleet](ctx, tx, getFleetQuery, id)
	if err != nil {
		return models.Fleet{}, parseDbError(err)
	}

	return loadFleetDetails(ctx, tx, dbFleet)
}

func loadFleetDetails(ctx context.Context, tx database.Transaction, dbFleet mappers.DbFleet) (models.Fleet, error) {
	fleet := dbFleet.ToDomain()

	var err error
	fleet.Ships, err = db.QueryAllTx[models.FleetShip](
		ctx,
		tx,
		listShipForFleetQuery,
		dbFleet.Id,
	)
	if err != nil {
		return fleet, err
	}

	fleet.Resources, err = db.QueryAllTx[models.FleetResource](
		ctx,
		tx,
		listResourceForFleetQuery,
		dbFleet.Id,
	)
	if err != nil {
		return fleet, err
	}

	return fleet, nil
}

func saveAndReloadFleet(
	ctx context.Context,
	tx database.Transaction,
	fleet models.Fleet,
	expectedVersion int,
) (models.Fleet, error) {
	if fleet.Version == expectedVersion {
		// Voluntarily ignoring error to prioritize the domain error
		// nolint:errcheck
		tx.Rollback()
		return models.Fleet{}, domainerrors.ErrMutationWithoutVersionBump
	}

	err := updateFleetDetails(ctx, tx, fleet, expectedVersion)
	if err != nil {
		return models.Fleet{}, err
	}

	// This second load is to make sure that the returned fleet value
	// corresponds to the up to date data stored in the DB. There is
	// nothing preventing the mutation function to perform updates to
	// the fleet which are not reflected by the SQL queries (such as
	// update to the identifier, etc.).
	// A better solution would be to constrain the shape of the mutation
	// function so that it can only perform valid modifications but this
	// solution (reload the data form the DB) is acceptable.
	out, err := loadFleetAndDetails(ctx, tx, fleet.Id)
	if err != nil {
		return models.Fleet{}, err
	}

	return out, nil
}

func updateFleetDetails(
	ctx context.Context,
	tx database.Transaction,
	fleet models.Fleet,
	expectedVersion int,
) error {
	_, err := tx.Exec(
		ctx,
		updateFleetFlightQuery,
		fleet.Schedule.ArrivalAt,
		fleet.Schedule.ReturnAt,
		fleet.Schedule.Status,
		fleet.Id,
	)
	if err != nil {
		return err
	}

	event, err := fleet.NextEvent()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		ctx,
		upsertFleetEventQuery,
		fleet.Id,
		event.Timestamp,
		event.Event,
	)
	if err != nil {
		return parseDbError(err)
	}

	err = recreateFleetShips(ctx, tx, fleet)
	if err != nil {
		return err
	}

	err = recreateFleetResources(ctx, tx, fleet)
	if err != nil {
		return err
	}

	affected, err := tx.Exec(
		ctx,
		updateFleetQuery,
		fleet.Version,
		fleet.UpdatedAt,
		fleet.Id,
		expectedVersion,
	)
	if err != nil {
		return err
	}
	if affected != 1 {
		if err := tx.Rollback(); err != nil {
			return err
		}

		return domainerrors.ErrOptimisticLocking
	}

	return nil
}

// recreateFleetShips deletes the ships attached to a fleet and recreate them completely.
// It allows to handle cases where a mutator function removed some ships for example due
// to an attack which destroyed some ships.
func recreateFleetShips(ctx context.Context, tx database.Transaction, fleet models.Fleet) error {
	_, err := tx.Exec(ctx, deleteFleetShipsQuery, fleet.Id)
	if err != nil {
		return err
	}

	for _, s := range fleet.Ships {
		_, err := tx.Exec(
			ctx,
			createFleetShipQuery,
			fleet.Id,
			s.Ship,
			s.Count,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// recreateFleetResources deletes the resources attached to a fleet and recreate them completely.
// It allows to handle cases where a mutator function removed some resources for example due
// to the fleet depositing resources on the destination planet.
func recreateFleetResources(ctx context.Context, tx database.Transaction, fleet models.Fleet) error {
	_, err := tx.Exec(ctx, deleteFleetResourcesQuery, fleet.Id)
	if err != nil {
		return err
	}

	for _, r := range fleet.Resources {
		_, err := tx.Exec(
			ctx,
			createFleetResourceQuery,
			fleet.Id,
			r.Resource,
			r.Amount,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func deleteFleetAndDetails(ctx context.Context, tx database.Transaction, id uuid.UUID) error {
	_, err := tx.Exec(ctx, deleteFleetEventQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteFleetFlightQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteFleetDestinationQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteFleetResourcesQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteFleetShipsQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteFleetQuery, id)
	if err != nil {
		return err
	}

	return nil
}
