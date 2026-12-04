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
	createUniverseQuery = `
INSERT INTO
	universe (id, name, created_at)
	VALUES ($1, $2, $3)`

	createUniverseTopologyQuery = `
INSERT INTO
	universe_topology (universe, galaxies, solar_systems, orbits)
	VALUES ($1, $2, $3, $4)`

	getUniverseQuery = `
SELECT
	u.id,
	u.name,
	u.created_at,
	u.version,
	ut.galaxies,
	ut.solar_systems,
	ut.orbits
FROM
	universe AS u
	INNER JOIN universe_topology AS ut ON ut.universe = u.id
WHERE
	u.id = $1`

	getUniverseByPlanetQuery = `
SELECT
	u.id,
	u.name,
	u.created_at,
	u.version,
	ut.galaxies,
	ut.solar_systems,
	ut.orbits
FROM
	planet AS p
	LEFT JOIN player AS pl ON pl.id = p.player
	LEFT JOIN universe AS u ON u.id = pl.universe
	INNER JOIN universe_topology AS ut ON ut.universe = u.id
WHERE
	p.id = $1`

	getUniverseByPlayerQuery = `
SELECT
	p.universe
FROM
	player AS p
WHERE
	p.id = $1`

	getUniverseByApiUserQuery = `
SELECT
	p.universe
FROM
	player AS p
WHERE
	p.api_user = $1
ORDER BY
	p.created_at ASC`

	listResourceQuery = `
SELECT
	r.id,
	r.name,
	r.start_amount,
	r.start_production,
	r.start_storage,
	mb.hours_per_unit AS building_build_time_hours_per_unit,
	ms.hours_per_unit AS shipyard_build_time_hours_per_unit,
	r.created_at
FROM
	resource AS r
	INNER JOIN resource_metabolization_rate_building AS mb ON mb.resource = r.id
	INNER JOIN resource_metabolization_rate_shipyard AS ms ON ms.resource = r.id
ORDER BY
	r.created_at,
	r.name`

	listUsedCoordinateQuery = `
SELECT
	planet,
	galaxy,
	solar_system,
	position
FROM
	planet_coordinate
WHERE
	universe = $1`

	listUniverseQuery = `
SELECT
	u.id,
	u.name,
	u.created_at,
	u.version,
	ut.galaxies,
	ut.solar_systems,
	ut.orbits
FROM
	universe AS u
	INNER JOIN universe_topology AS ut ON ut.universe = u.id
ORDER BY
	u.created_at,
	u.name`

	deleteUniverseTopologyQuery = `DELETE FROM universe_topology WHERE universe = $1`
	deleteUniverseQuery         = `DELETE FROM universe WHERE id = $1`
)

type UniverseRepository struct {
	conn database.Connection
}

func NewUniverseRepository(conn database.Connection) *UniverseRepository {
	return &UniverseRepository{
		conn: conn,
	}
}

func (r *UniverseRepository) Create(ctx context.Context, universe models.Universe) error {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Close(ctx)

	_, err = r.conn.Exec(ctx, createUniverseQuery, universe.Id, universe.Name, universe.CreatedAt.UTC())
	if err != nil {
		return parseDbError(err)
	}

	_, err = r.conn.Exec(
		ctx,
		createUniverseTopologyQuery,
		universe.Id,
		universe.Topology.Galaxies,
		universe.Topology.SolarSystems,
		universe.Topology.Orbits,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *UniverseRepository) Get(ctx context.Context, id uuid.UUID) (models.Universe, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return models.Universe{}, err
	}
	defer tx.Close(ctx)

	dbUniverse, err := db.QueryOneTx[mappers.DbUniverse](ctx, tx, getUniverseQuery, id)
	if err != nil {
		return models.Universe{}, parseDbError(err)
	}

	return loadUniverseDetails(ctx, tx, dbUniverse)
}

func (r *UniverseRepository) GetByPlanetId(ctx context.Context, planet uuid.UUID) (models.Universe, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return models.Universe{}, err
	}
	defer tx.Close(ctx)

	dbUniverse, err := db.QueryOneTx[mappers.DbUniverse](ctx, tx, getUniverseByPlanetQuery, planet)
	if err != nil {
		return models.Universe{}, parseDbError(err)
	}

	return loadUniverseDetails(ctx, tx, dbUniverse)
}

func (r *UniverseRepository) GetByPlayerId(ctx context.Context, player uuid.UUID) (uuid.UUID, error) {
	id, err := db.QueryOne[uuid.UUID](ctx, r.conn, getUniverseByPlayerQuery, player)
	if err != nil {
		return uuid.UUID{}, parseDbError(err)
	}

	return id, nil
}

func (r *UniverseRepository) GetByApiUser(ctx context.Context, apiUser uuid.UUID) ([]uuid.UUID, error) {
	ids, err := db.QueryAll[uuid.UUID](ctx, r.conn, getUniverseByApiUserQuery, apiUser)
	if err != nil {
		return []uuid.UUID{}, parseDbError(err)
	}

	return ids, nil
}

func (r *UniverseRepository) List(ctx context.Context) ([]models.Universe, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Close(ctx)

	dbUniverses, err := db.QueryAllTx[mappers.DbUniverse](ctx, tx, listUniverseQuery)
	if err != nil {
		return nil, err
	}

	universes := make([]models.Universe, 0, len(dbUniverses))
	for id := range dbUniverses {
		universe, err := loadUniverseDetails(ctx, tx, dbUniverses[id])
		if err != nil {
			return nil, err
		}

		universes = append(universes, universe)
	}

	return universes, nil
}

func (r *UniverseRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Close(ctx)

	_, err = tx.Exec(ctx, deleteUniverseTopologyQuery, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, deleteUniverseQuery, id)
	if err != nil {
		outErr := parseDbError(err)
		// This error is returned when a player is still registered in a universe.
		// As removing a universe is most likely a destructive operation, no cascade
		// is implemented and so the error is returned as 'universe not empty'.
		if outErr == domainerrors.ErrUniverseNotFound {
			return domainerrors.ErrUniverseIsNotEmpty
		}

		return outErr
	}

	return nil
}

func loadUniverseDetails(
	ctx context.Context,
	tx database.Transaction,
	dbUniverse mappers.DbUniverse,
) (models.Universe, error) {
	universe := dbUniverse.ToDomain()

	var err error
	universe.Resources, err = db.QueryAllTx[models.Resource](
		ctx,
		tx,
		listResourceQuery,
	)
	if err != nil {
		return universe, err
	}

	universe.Buildings, err = loadBuildings(ctx, tx)
	if err != nil {
		return universe, err
	}

	universe.Ships, err = loadShips(ctx, tx)
	if err != nil {
		return universe, err
	}

	universe.OccupancyMap, err = loadOccupancyMap(ctx, tx, universe.Id, universe.Topology)
	if err != nil {
		return universe, err
	}

	return universe, nil
}

func loadOccupancyMap(
	ctx context.Context,
	tx database.Transaction,
	universe uuid.UUID,
	topology models.UniverseTopology,
) (models.OccupancyMap, error) {
	occupancy := models.OccupancyMap{
		Topology:  topology,
		UsedSlots: make(map[models.Coordinate]uuid.UUID),
	}

	slots, err := db.QueryAllTx[mappers.DbUsedSlot](ctx, tx, listUsedCoordinateQuery, universe)
	if err != nil {
		return models.OccupancyMap{}, nil
	}

	for _, s := range slots {
		planet, coord := s.ToDomain()

		occupancy.UsedSlots[coord] = planet
	}

	return occupancy, nil
}
