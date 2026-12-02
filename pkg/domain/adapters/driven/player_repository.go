package drivenadapters

import (
	"context"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/db"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/mappers"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	"github.com/google/uuid"
)

const (
	createPlayerQuery = `
INSERT INTO
	player (id, api_user, universe, name, created_at)
	VALUES ($1, $2, $3, $4, $5)`

	getPlayerQuery = `
SELECT
	p.id,
	p.api_user,
	p.universe,
	p.name,
	p.created_at,
	p.version,
	h.planet AS homeworld
FROM
	player AS p
	INNER JOIN homeworld AS h ON h.player = p.id
WHERE
	p.id = $1`

	listPlayerPlanetForPlayerQuery = `
SELECT
	p.id,
	p.name,
	pc.galaxy,
	pc.solar_system,
	pc.position
FROM
	planet AS p
	LEFT JOIN homeworld AS h ON h.planet = p.id
	INNER JOIN planet_coordinate AS pc ON pc.planet = p.id
WHERE
	p.player = $1
ORDER BY
	h.planet IS NOT NULL DESC,
	p.created_at ASC,
	p.name`

	listPlayerForApiUserQuery = `
SELECT
	p.id,
	p.api_user,
	p.universe,
	p.name,
	p.created_at,
	p.version,
	h.planet AS homeworld
FROM
	player AS p
	INNER JOIN homeworld AS h ON h.player = p.id
WHERE
	p.api_user = $1
ORDER BY
	p.created_at,
	p.name`

	deletePlayerQuery = `DELETE FROM player WHERE id = $1`
)

type PlayerRepository struct {
	conn database.Connection
}

func NewPlayerRepository(conn database.Connection) *PlayerRepository {
	return &PlayerRepository{
		conn: conn,
	}
}

func (r *PlayerRepository) Create(
	ctx context.Context,
	player models.Player,
	homeworld models.Planet,
) error {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Close(ctx)

	_, err = tx.Exec(
		ctx,
		createPlayerQuery,
		player.Id,
		player.ApiUser,
		player.Universe,
		player.Name,
		player.CreatedAt.UTC(),
	)
	if err != nil {
		return parseDbError(err)
	}

	err = createPlanetWithDetails(ctx, tx, homeworld)
	if err != nil {
		return parseDbError(err)
	}

	return nil
}

func (r *PlayerRepository) Get(ctx context.Context, id uuid.UUID) (models.Player, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return models.Player{}, err
	}
	defer tx.Close(ctx)

	player, err := loadPlayerAndDetails(ctx, tx, id)
	if err != nil {
		return models.Player{}, parseDbError(err)
	}

	return player, nil
}

func (r *PlayerRepository) ListForApiUser(ctx context.Context, apiUser uuid.UUID) ([]models.Player, error) {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Close(ctx)

	dbPlayers, err := db.QueryAllTx[mappers.DbPlayer](ctx, tx, listPlayerForApiUserQuery, apiUser)
	if err != nil {
		return nil, err
	}

	players := make([]models.Player, 0, len(dbPlayers))
	for id := range dbPlayers {
		player, err := loadPlayerDetails(ctx, tx, dbPlayers[id])
		if err != nil {
			return nil, err
		}

		players = append(players, player)
	}

	return players, nil
}

func (r *PlayerRepository) Delete(ctx context.Context, player models.Player) error {
	tx, err := r.conn.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Close(ctx)

	err = deletePlayerAndDetails(ctx, tx, player)
	if err != nil {
		return parseDbError(err)
	}

	return nil
}

func loadPlayerAndDetails(
	ctx context.Context,
	tx database.Transaction,
	id uuid.UUID,
) (models.Player, error) {
	dbPlayer, err := db.QueryOneTx[mappers.DbPlayer](ctx, tx, getPlayerQuery, id)
	if err != nil {
		return models.Player{}, parseDbError(err)
	}

	return loadPlayerDetails(ctx, tx, dbPlayer)
}

func loadPlayerDetails(
	ctx context.Context,
	tx database.Transaction,
	dbPlayer mappers.DbPlayer,
) (models.Player, error) {
	player := dbPlayer.ToDomain()

	var err error
	dbPlanets, err := db.QueryAllTx[mappers.DbPlayerPlanet](
		ctx,
		tx,
		listPlayerPlanetForPlayerQuery,
		dbPlayer.Id,
	)
	if err != nil {
		return player, err
	}

	for _, planet := range dbPlanets {
		player.Planets = append(player.Planets, planet.ToDomain())
	}

	return player, nil
}

func deletePlayerAndDetails(
	ctx context.Context,
	tx database.Transaction,
	player models.Player,
) error {
	for _, p := range player.Planets {
		err := deletePlanetAndDetails(ctx, tx, p.Id)
		if err != nil {
			return err
		}
	}

	_, err := tx.Exec(ctx, deletePlayerQuery, player.Id)
	if err != nil {
		return err
	}

	return nil
}
