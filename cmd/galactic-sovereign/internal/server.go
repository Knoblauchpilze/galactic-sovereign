package internal

import (
	"context"
	"log/slog"
	"net"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/rest"
	"github.com/Knoblauchpilze/backend-toolkit/pkg/server"
	drivenadapters "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driven/database"
	drivingadapters "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driving"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/usecases"
)

type HttpServer interface {
	AddRoute(route *rest.Route) error
	Bind(port uint16) (net.Listener, error)
	Serve(ctx context.Context, listener net.Listener) error
}

func CreateGameServer(
	conf server.Config,
	conn database.Connection,
	log *slog.Logger,
) HttpServer {
	s := server.NewWithLogger(conf, log)

	registerUniversesRoutes(conn, s, log)
	registerPlayersRoutes(conn, s, log)
	registerPlanetsRoutes(conn, s, log)
	registerBuildingActionsRoutes(conn, s, log)
	registerShipsRoutes(conn, s, log)
	registerFleetsRoutes(conn, s, log)
	registerHealthRoutes(conn, s, log)

	return s
}

func registerUniversesRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	universeRepo := drivenadapters.NewUniverseRepository(conn)
	solarSystemRepo := drivenadapters.NewSolarSystemRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	universeUsecase := usecases.NewUniverseUseCase(universeRepo, universeRepo)
	listSolarSystemUsecase := usecases.NewFetchSolarSystemUseCase(simulator, solarSystemRepo, clock)

	for _, route := range drivingadapters.UniverseEndpoints(universeUsecase, listSolarSystemUsecase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerPlayersRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	playerRepo := drivenadapters.NewPlayerRepository(conn)
	playerDeleter := drivenadapters.NewPlayerDeleter(conn)
	universeRepo := drivenadapters.NewUniverseRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	createUsecase := usecases.NewCreatePlayerUseCase(playerRepo, universeRepo, simulator, clock)
	fetchUsecase := usecases.NewFetchPlayersUseCase(playerRepo, universeRepo, simulator, clock)
	deleteUsecase := usecases.NewDeletePlayerUseCase(universeRepo, simulator, clock, playerDeleter)

	for _, route := range drivingadapters.PlayerEndpoints(createUsecase, fetchUsecase, deleteUsecase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerPlanetsRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	planetRepo := drivenadapters.NewPlanetRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	fetchUsecase := usecases.NewFetchPlanetsUseCase(planetRepo, simulator, clock)
	deleteUsecase := usecases.NewDeletePlanetUseCase(simulator, clock)

	for _, route := range drivingadapters.PlanetEndpoints(fetchUsecase, deleteUsecase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerBuildingActionsRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	buildingRepo := drivenadapters.NewBuildingRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	createUseCase := usecases.NewCreateBuildingActionUseCase(buildingRepo, simulator, clock)
	deleteUsecase := usecases.NewDeleteBuildingActionUseCase(simulator, clock)

	for _, route := range drivingadapters.BuildingActionEndpoints(createUseCase, deleteUsecase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerShipsRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	shipRepo := drivenadapters.NewShipRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	createUseCase := usecases.NewCreateShipActionUseCase(shipRepo, simulator, clock)

	for _, route := range drivingadapters.ShipActionEndpoints(createUseCase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerFleetsRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	playerRepo := drivenadapters.NewPlayerRepository(conn)
	universeRepo := drivenadapters.NewUniverseRepository(conn)
	fleetRepo := drivenadapters.NewFleetRepository(conn)
	simulator := drivenadapters.NewSimulationStepExecutor(conn)
	clock := drivenadapters.NewTimeAdapter()

	fetchUsecase := usecases.NewFetchFleetsUseCase(playerRepo, simulator, fleetRepo, clock)
	createUseCase := usecases.NewCreateFleetUseCase(universeRepo, simulator, clock)
	deleteUseCase := usecases.NewDeleteFleetUseCase(simulator, clock)

	for _, route := range drivingadapters.FleetEndpoints(createUseCase, fetchUsecase, deleteUseCase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}

func registerHealthRoutes(
	conn database.Connection,
	s HttpServer,
	log *slog.Logger,
) {
	checker := drivenadapters.NewDatabaseChecker(conn)
	usecase := usecases.NewCheckHealthUseCase(checker)

	for _, route := range drivingadapters.HealthcheckEndpoints(usecase) {
		if err := s.AddRoute(route); err != nil {
			log.Error("Failed to register route", slog.String("route", route.Path()), slog.Any("error", err))
		}
	}
}
