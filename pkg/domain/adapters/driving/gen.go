//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_checking_service_health.go -destination=drivingportstest/health_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_creating_building_action.go -destination=drivingportstest/create_building_action_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_creating_fleet.go -destination=drivingportstest/create_fleet_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_creating_player.go -destination=drivingportstest/create_player_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_creating_ship_action.go -destination=drivingportstest/create_ship_action_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_deleting_building_action.go -destination=drivingportstest/deleting_building_action_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_deleting_fleet.go -destination=drivingportstest/delete_fleet_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_deleting_planet.go -destination=drivingportstest/delete_planet_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_deleting_player.go -destination=drivingportstest/delete_player_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_fetching_fleets.go -destination=drivingportstest/fetch_fleets_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_fetching_planets.go -destination=drivingportstest/fetch_planets_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_fetching_players.go -destination=drivingportstest/fetch_players_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_fetching_solar_system.go -destination=drivingportstest/fetching_solar_system_mocks.go -package=drivingportstest
//go:generate go run go.uber.org/mock/mockgen -source=../../app/ports/driving/for_managing_universe.go -destination=drivingportstest/universe_mocks.go -package=drivingportstest

package drivingadapters
