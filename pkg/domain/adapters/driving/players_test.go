package drivingadapters

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Knoblauchpilze/backend-toolkit/pkg/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driving/drivingportstest"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/adapters/driving/dtos"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models"
	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/request"
	drivingports "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/ports/driving"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUnit_Players_CreatePlayer(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsecase := drivingportstest.NewMockForCreatingPlayer(ctrl)

	dto := dtos.PlayerDtoRequest{
		ApiUser:  uuid.New(),
		Universe: uuid.New(),
		Name:     "my-player",
	}

	t.Run("returns 400 when body is invalid", func(t *testing.T) {
		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, "not-a-dto-request")
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "invalid player syntax", actual)
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		playerDto := dto
		playerDto.Name = ""

		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, playerDto)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "invalid player syntax", actual)
	})

	t.Run("returns 409 whan name already exists", func(t *testing.T) {
		mockUsecase.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Player{}, domainerrors.ErrNameAlreadyTaken)

		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, dto)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusConflict, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "name already used", actual)
	})

	t.Run("forwards creation to use case", func(t *testing.T) {
		expectedRequest := request.PlayerCreationRequest{
			ApiUser:  dto.ApiUser,
			Universe: dto.Universe,
			Name:     dto.Name,
		}
		mockUsecase.EXPECT().
			Create(gomock.Any(), expectedRequest).
			Times(1).
			Return(models.Player{
				Id:        sampleUuid,
				ApiUser:   dto.ApiUser,
				Universe:  dto.Universe,
				Name:      dto.Name,
				CreatedAt: someTime,
				Version:   0,
			}, nil)

		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, dto)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusCreated, rw.Code)
		actual := decodeResponseBody[dtos.PlayerDtoResponse](t, rw)
		expected := dtos.PlayerDtoResponse{
			Id:        sampleUuid,
			ApiUser:   dto.ApiUser,
			Universe:  dto.Universe,
			Name:      dto.Name,
			CreatedAt: someTime,
			Planets:   []dtos.PlayerPlanetDtoResponse{},
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("returns 400 when universe is not found", func(t *testing.T) {
		mockUsecase.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Player{}, domainerrors.ErrUniverseNotFound)

		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, dto)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "no such universe", actual)
	})

	t.Run("returns 500 when use case fails", func(t *testing.T) {
		mockUsecase.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Player{}, errors.New("stubbed error"))

		handler := generateHandler[drivingports.ForCreatingPlayer](
			createPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodPost, "/", handler)

		req := generateTestRequestWithJsonBody(t, http.MethodPost, dto)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusInternalServerError, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "failed to create player", actual)
	})
}

func TestUnit_Players_GetPlayer(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsecase := drivingportstest.NewMockForFetchingPlayers(ctrl)

	t.Run("returns 400 when id is invalid", func(t *testing.T) {
		handler := generateHandler[drivingports.ForFetchingPlayers](
			getPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/:id", handler)

		req := generateTestRequest(t, http.MethodGet, addInvalidUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "invalid id syntax", actual)
	})

	t.Run("forwards fetching to use case", func(t *testing.T) {
		player := models.Player{
			Id:        uuid.New(),
			ApiUser:   uuid.New(),
			Universe:  uuid.New(),
			Name:      "player-1",
			CreatedAt: someTime,
			Homeworld: uuid.New(),
			Planets: []models.PlayerPlanet{
				{
					Id:   uuid.New(),
					Name: "best planet",
					Coordinate: models.Coordinate{
						Galaxy:      2,
						SolarSystem: 32,
						Position:    8,
					},
				},
			},
		}
		mockUsecase.EXPECT().
			Get(gomock.Any(), sampleUuid).
			Times(1).
			Return(player, nil)

		handler := generateHandler[drivingports.ForFetchingPlayers](
			getPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/:id", handler)

		req := generateTestRequest(t, http.MethodGet, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusOK, rw.Code)
		actual := decodeResponseBody[dtos.PlayerDtoResponse](t, rw)
		expected := dtos.PlayerDtoResponse{
			Id:        player.Id,
			ApiUser:   player.ApiUser,
			Universe:  player.Universe,
			Name:      player.Name,
			CreatedAt: player.CreatedAt,
			Homeworld: player.Homeworld,
			Planets: []dtos.PlayerPlanetDtoResponse{
				{
					Id:   player.Planets[0].Id,
					Name: player.Planets[0].Name,
					Coordinate: dtos.CoordinateDtoResponse{
						Galaxy:      player.Planets[0].Coordinate.Galaxy,
						SolarSystem: player.Planets[0].Coordinate.SolarSystem,
						Position:    player.Planets[0].Coordinate.Position,
					},
				},
			},
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("returns 404 when player does not exist", func(t *testing.T) {
		mockUsecase.EXPECT().
			Get(gomock.Any(), sampleUuid).
			Times(1).
			Return(models.Player{}, domainerrors.ErrNotFound)

		handler := generateHandler[drivingports.ForFetchingPlayers](
			getPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/:id", handler)

		req := generateTestRequest(t, http.MethodGet, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusNotFound, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "no such player", actual)
	})

	t.Run("returns 500 when use case fails", func(t *testing.T) {
		mockUsecase.EXPECT().
			Get(gomock.Any(), gomock.Any()).
			Times(1).
			Return(models.Player{}, errors.New("stubbed error"))

		handler := generateHandler[drivingports.ForFetchingPlayers](
			getPlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/:id", handler)

		req := generateTestRequest(t, http.MethodGet, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusInternalServerError, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "failed to get player", actual)
	})
}

func TestUnit_Players_ListPlayersForApiUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsecase := drivingportstest.NewMockForFetchingPlayers(ctrl)

	t.Run("returns 400 when api user id is invalid", func(t *testing.T) {
		handler := generateHandler[drivingports.ForFetchingPlayers](
			listPlayersForApiUser,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/users/:id/players", handler)

		req := generateTestRequest(t, http.MethodGet)
		addRequestPath(t, req, "/users/not-a-uuid/players")
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "invalid id syntax", actual)
	})

	t.Run("forwards listing to use case", func(t *testing.T) {
		players := []models.Player{
			{
				Id:        uuid.New(),
				ApiUser:   sampleUuid,
				Name:      "player-1",
				CreatedAt: someTime,
				Planets: []models.PlayerPlanet{
					{
						Id:   uuid.New(),
						Name: "colony",
						Coordinate: models.Coordinate{
							Galaxy:      36,
							SolarSystem: 498,
							Position:    5,
						},
					},
				},
			},
			{
				Id:        uuid.New(),
				ApiUser:   sampleUuid,
				Name:      "player-2",
				CreatedAt: someOtherTime,
			},
		}
		mockUsecase.EXPECT().
			ListForApiUser(gomock.Any(), sampleUuid).
			Times(1).
			Return(players, nil)

		handler := generateHandler[drivingports.ForFetchingPlayers](
			listPlayersForApiUser,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/users/:id/players", handler)

		req := generateTestRequest(t, http.MethodGet)
		addRequestPath(t, req, "/users/%s/players", sampleUuid)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusOK, rw.Code)
		actual := decodeResponseBody[[]dtos.PlayerDtoResponse](t, rw)
		expected := []dtos.PlayerDtoResponse{
			{
				Id:        players[0].Id,
				ApiUser:   players[0].ApiUser,
				Name:      players[0].Name,
				CreatedAt: players[0].CreatedAt,
				Planets: []dtos.PlayerPlanetDtoResponse{
					{
						Id:   players[0].Planets[0].Id,
						Name: players[0].Planets[0].Name,
						Coordinate: dtos.CoordinateDtoResponse{
							Galaxy:      players[0].Planets[0].Coordinate.Galaxy,
							SolarSystem: players[0].Planets[0].Coordinate.SolarSystem,
							Position:    players[0].Planets[0].Coordinate.Position,
						},
					},
				},
			},
			{
				Id:        players[1].Id,
				ApiUser:   players[1].ApiUser,
				Name:      players[1].Name,
				CreatedAt: players[1].CreatedAt,
				Planets:   []dtos.PlayerPlanetDtoResponse{},
			},
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("return empty slice when use case returns no player", func(t *testing.T) {
		mockUsecase.EXPECT().
			ListForApiUser(gomock.Any(), sampleUuid).
			Times(1).
			Return([]models.Player{}, nil)

		handler := generateHandler[drivingports.ForFetchingPlayers](
			listPlayersForApiUser,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/users/:id/players", handler)

		req := generateTestRequest(t, http.MethodGet)
		addRequestPath(t, req, "/users/%s/players", sampleUuid)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusOK, rw.Code)
		actual := decodeResponseBody[[]dtos.PlayerDtoResponse](t, rw)
		assert.Equal(t, []dtos.PlayerDtoResponse{}, actual)
	})

	t.Run("return empty slice when use case returns nil response", func(t *testing.T) {
		mockUsecase.EXPECT().
			ListForApiUser(gomock.Any(), sampleUuid).
			Times(1).
			Return(nil, nil)

		handler := generateHandler[drivingports.ForFetchingPlayers](
			listPlayersForApiUser,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/users/:id/players", handler)

		req := generateTestRequest(t, http.MethodGet)
		addRequestPath(t, req, "/users/%s/players", sampleUuid)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusOK, rw.Code)
		actual := decodeResponseBody[[]dtos.PlayerDtoResponse](t, rw)
		assert.Equal(t, []dtos.PlayerDtoResponse{}, actual)
	})

	t.Run("returns 500 when use cas fails", func(t *testing.T) {
		mockUsecase.EXPECT().
			ListForApiUser(gomock.Any(), sampleUuid).
			Times(1).
			Return([]models.Player{}, errors.New("stubbed error"))

		handler := generateHandler[drivingports.ForFetchingPlayers](
			listPlayersForApiUser,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodGet, "/users/:id/players", handler)

		req := generateTestRequest(t, http.MethodGet)
		addRequestPath(t, req, "/users/%s/players", sampleUuid)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusInternalServerError, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "failed to list players", actual)
	})
}

func TestUnit_Players_DeletePlayer(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsecase := drivingportstest.NewMockForDeletingPlayer(ctrl)

	t.Run("returns 400 when id is invalid", func(t *testing.T) {
		handler := generateHandler[drivingports.ForDeletingPlayer](
			deletePlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodDelete, "/:id", handler)

		req := generateTestRequest(t, http.MethodDelete, addInvalidUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusBadRequest, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "invalid id syntax", actual)
	})

	t.Run("forwards deletion to use case", func(t *testing.T) {
		mockUsecase.EXPECT().
			Delete(gomock.Any(), sampleUuid).
			Times(1).
			Return(nil)

		handler := generateHandler[drivingports.ForDeletingPlayer](
			deletePlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodDelete, "/:id", handler)

		req := generateTestRequest(t, http.MethodDelete, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusNoContent, rw.Code)
	})

	t.Run("returns 409 when use case returns that fleets are in flight", func(t *testing.T) {
		mockUsecase.EXPECT().
			Delete(gomock.Any(), sampleUuid).
			Times(1).
			Return(domainerrors.ErrFleetInFlight)

		handler := generateHandler[drivingports.ForDeletingPlayer](
			deletePlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodDelete, "/:id", handler)

		req := generateTestRequest(t, http.MethodDelete, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusConflict, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "fleet in flight from or to the planet", actual)
	})

	t.Run("returns 500 when use case fails", func(t *testing.T) {
		mockUsecase.EXPECT().
			Delete(gomock.Any(), gomock.Any()).
			Times(1).
			Return(errors.New("stubbed error"))

		handler := generateHandler[drivingports.ForDeletingPlayer](
			deletePlayer,
			mockUsecase,
		)
		r := createTestGinRouter(t, http.MethodDelete, "/:id", handler)

		req := generateTestRequest(t, http.MethodDelete, addSampleUuidPathParam)
		rw := httptest.NewRecorder()
		r.ServeHTTP(rw, req)

		assert.Equal(t, http.StatusInternalServerError, rw.Code)
		actual := decodeResponseBody[string](t, rw)
		assert.Equal(t, "failed to delete player", actual)
	})
}
