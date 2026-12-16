package models

import (
	"slices"
	"testing"
	"time"

	domainerrors "github.com/Knoblauchpilze/galactic-sovereign/pkg/domain/app/models/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	crystalMineId  = uuid.MustParse("3904d34d-9a7e-47d4-a332-091700e2c5c3")
	metalMineId    = uuid.MustParse("d176e82d-f2ca-4611-996b-c4804096caef")
	lightFighterId = uuid.MustParse("a31de13b-5905-4468-99c5-d1d1e529b36e")
	smallCargoId   = uuid.MustParse("c0978950-601e-4d35-9c7c-28df69d2cd0e")
)

func TestUnit_Planet_AddBuildingAction(t *testing.T) {
	t.Run("returns error when planet already has an action", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		actionId := uuid.New()
		p.BuildingAction = &BuildingAction{Id: actionId}

		b := generateTestBuilding(t)

		err := p.AddBuildingAction(b)

		assert.ErrorIs(t, err, domainerrors.ErrActionAlreadyInProgress, "Actual err: %v", err)
		require.NotNil(t, p.BuildingAction)
		assert.Equal(t, actionId, p.BuildingAction.Id)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when planet does not have enough resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding)
		p.Resources = []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   189,
			},
			{
				Resource: crystalResourceId,
				// Needed value: 651
				Amount: 650,
			},
		}

		b := generateTestBuilding(t, withBuildingCost)

		err := p.AddBuildingAction(b)

		assert.ErrorIs(t, err, domainerrors.ErrNotEnoughResources, "Actual err: %v", err)
		assert.Nil(t, p.BuildingAction)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when planet has no field available", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding)
		p.Fields = p.Buildings[0].Level

		b := generateTestBuilding(t)

		err := p.AddBuildingAction(b)

		assert.ErrorIs(t, err, domainerrors.ErrAllFieldsUsed, "Actual err: %v", err)
		assert.Nil(t, p.BuildingAction)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when building does not exist on planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding)

		b := Building{Id: uuid.New()}

		err := p.AddBuildingAction(b)

		assert.ErrorIs(t, err, domainerrors.ErrBuildingNotFound, "Actual err: %v", err)
		assert.Nil(t, p.BuildingAction)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when planet has ship action and building affects ship production", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withPlanetShipAction)
		b := generateTestBuilding(t, withBuildingShipSpeedup)

		err := p.AddBuildingAction(b)

		assert.ErrorIs(t, err, domainerrors.ErrShipActionNotCompleted, "Actual err: %v", err)
		assert.Nil(t, p.BuildingAction)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("assigns building action to planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		b := generateTestBuilding(t, withBuildingCost, withBuildingProduction, withBuildingStorage)

		err := p.AddBuildingAction(b)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotNil(t, p.BuildingAction)

		completionTime := 1199520 * time.Millisecond
		expectedAction := &BuildingAction{
			Id:           p.BuildingAction.Id,
			Building:     b.Id,
			DesiredLevel: p.Buildings[0].Level + 1,
			CreatedAt:    someTime,
			CompletedAt:  someTime.Add(completionTime),
			Costs: []BuildingActionCost{
				{
					Resource: metalResourceId,
					Amount:   182,
				},
				{
					Resource: crystalResourceId,
					Amount:   651,
				},
			},
			Storages: []BuildingActionResourceStorage{
				{
					Resource: metalResourceId,
					Storage:  917112,
				},
				{
					Resource: crystalResourceId,
					Storage:  312,
				},
			},
			Productions: []BuildingActionResourceProduction{
				{
					Resource:   metalResourceId,
					Production: 682754,
				},
				{
					Resource:   crystalResourceId,
					Production: 39016,
				},
			},
		}
		assert.Equal(t, expectedAction, p.BuildingAction)
	})

	t.Run("assigns building action when planet has ship action and building does not affect ship production", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withPlanetShipAction)
		b := generateTestBuilding(t)

		err := p.AddBuildingAction(b)
		require.NoError(t, err, "Actual err: %v", err)

		require.NotNil(t, p.BuildingAction)
		assert.Equal(t, p.BuildingAction.Building, b.Id)
	})

	t.Run("deducts action costs from the available planet resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		b := generateTestBuilding(t, withBuildingCost, withBuildingProduction, withBuildingStorage)

		initialResources := slices.Clone(p.Resources)

		err := p.AddBuildingAction(b)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotNil(t, p.BuildingAction)

		expectedMetalAmount := initialResources[0].Amount - float64(p.BuildingAction.Costs[0].Amount)
		expectedCrystalAmount := initialResources[1].Amount - float64(p.BuildingAction.Costs[1].Amount)
		expectedResources := []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   expectedMetalAmount,
			},
			{
				Resource: crystalResourceId,
				Amount:   expectedCrystalAmount,
			},
		}
		assert.Equal(t, expectedResources, p.Resources)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		p.UpdatedAt = someTime
		b := generateTestBuilding(t, withBuildingCost, withBuildingProduction, withBuildingStorage)

		initialVersion := p.Version

		err := p.AddBuildingAction(b)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotNil(t, p.BuildingAction)

		assert.Equal(t, initialVersion+1, p.Version)
	})

	t.Run("does not bump updated at field", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		p.UpdatedAt = someTime
		b := generateTestBuilding(t, withBuildingCost, withBuildingProduction, withBuildingStorage)

		err := p.AddBuildingAction(b)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotNil(t, p.BuildingAction)

		assert.Equal(t, someTime, p.UpdatedAt)
	})
}

func TestUnit_Planet_CancelBuildingAction(t *testing.T) {
	t.Run("returns error when planet does not have an action", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)

		err := p.CancelBuildingAction()

		assert.ErrorIs(t, err, domainerrors.ErrNoActionInProgress, "Actual err: %v", err)
	})

	t.Run("resets building action in planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		p.BuildingAction = &BuildingAction{Id: uuid.New()}

		err := p.CancelBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Nil(t, p.BuildingAction)
	})

	t.Run("adds back action costs to the available planet resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding)
		p.Resources = []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   1000,
			},
			{
				Resource: crystalResourceId,
				Amount:   2000,
			},
		}

		p.BuildingAction = &BuildingAction{
			Id: uuid.New(),
			Costs: []BuildingActionCost{
				{
					Resource: metalResourceId,
					Amount:   36,
				},
				{
					Resource: crystalResourceId,
					Amount:   178,
				},
			},
		}

		err := p.CancelBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   1036,
			},
			{
				Resource: crystalResourceId,
				Amount:   2178,
			},
		}
		assert.Equal(t, expected, p.Resources)
	})

	t.Run("adds back action costs when resources are not present on the planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding)
		p.Resources = []PlanetResource{}
		p.BuildingAction = &BuildingAction{
			Id: uuid.New(),
			Costs: []BuildingActionCost{
				{
					Resource: metalResourceId,
					Amount:   36,
				},
				{
					Resource: crystalResourceId,
					Amount:   178,
				},
			},
		}

		err := p.CancelBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   36,
			},
			{
				Resource: crystalResourceId,
				Amount:   178,
			},
		}
		assert.Equal(t, expected, p.Resources)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		p.BuildingAction = &BuildingAction{Id: uuid.New()}

		initialVersion := p.Version

		err := p.CancelBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, initialVersion+1, p.Version)
	})

	t.Run("does not bump updated at field", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetBuilding, withManyResources)
		p.BuildingAction = &BuildingAction{Id: uuid.New()}

		err := p.CancelBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, someTime, p.UpdatedAt)
	})
}

func TestUnit_Planet_AddShipAction(t *testing.T) {
	t.Run("returns error when planet does not have enough resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)
		p.Resources = []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   189,
			},
			{
				Resource: crystalResourceId,
				// Needed value: 234
				Amount: 233,
			},
		}

		s := generateTestShip(t, withShipCost)

		err := p.AddShipAction(s, 3)

		assert.ErrorIs(t, err, domainerrors.ErrNotEnoughResources, "Actual err: %v", err)
		assert.Empty(t, p.ShipActions)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when ship does not exist on planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		s := Ship{Id: uuid.New()}

		err := p.AddShipAction(s, 1)

		assert.ErrorIs(t, err, domainerrors.ErrShipNotFound, "Actual err: %v", err)
		assert.Empty(t, p.ShipActions)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when building requirements are not met", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withPlanetBuilding)
		p.Buildings[0].Level = 3
		s := generateTestShip(t, withShipBuildingRequirement)
		s.BuildingRequirements[0].Level = 4

		err := p.AddShipAction(s, 3)

		assert.ErrorIs(t, err, domainerrors.ErrRequirementsNotMet, "Actual err: %v", err)
		assert.Empty(t, p.ShipActions)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("assigns ship action to planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		s := generateTestShip(t, withShipCost)

		err := p.AddShipAction(s, 3)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		completionTime := 28131840 * time.Millisecond
		expectedAction := ShipAction{
			Id:                 p.ShipActions[0].Id,
			Ship:               s.Id,
			Count:              3,
			CreatedAt:          someTime,
			NextCompletionAt:   someTime.Add(completionTime),
			UnitCompletionTime: completionTime,
			Costs: []ShipActionCost{
				{
					Resource: metalResourceId,
					Amount:   108,
				},
				{
					Resource: crystalResourceId,
					Amount:   234,
				},
			},
		}
		assert.Equal(t, []ShipAction{expectedAction}, p.ShipActions)
	})

	t.Run("assigns ship action using planet building ship speedup", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		p.Buildings = []PlanetBuilding{
			{
				Building: uuid.New(),
				Level:    4,
				ShipSpeedup: &BuildingShipSpeedup{
					Scaling:  GeometricScaling,
					Base:     0.0,
					Progress: 2.0,
				},
			},
		}
		s := generateTestShip(t, withShipCost)

		err := p.AddShipAction(s, 3)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		completionTime := 1758240 * time.Millisecond
		expectedAction := ShipAction{
			Id:                 p.ShipActions[0].Id,
			Ship:               s.Id,
			Count:              3,
			CreatedAt:          someTime,
			NextCompletionAt:   someTime.Add(completionTime),
			UnitCompletionTime: completionTime,
			Costs: []ShipActionCost{
				{
					Resource: metalResourceId,
					Amount:   108,
				},
				{
					Resource: crystalResourceId,
					Amount:   234,
				},
			},
		}
		assert.Equal(t, []ShipAction{expectedAction}, p.ShipActions)
	})

	t.Run("creates new ship action when one already exists", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		action1 := ShipAction{
			Id:                 uuid.New(),
			Ship:               smallCargoId,
			Count:              2,
			CreatedAt:          someTime,
			NextCompletionAt:   someTime.Add(1 * time.Hour),
			UnitCompletionTime: 1 * time.Hour,
		}
		p.ShipActions = []ShipAction{action1}

		s := generateTestShip(t, withShipCost)

		err := p.AddShipAction(s, 3)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		completionTime := 28131840 * time.Millisecond
		expectedAction := ShipAction{
			Id:                 p.ShipActions[1].Id,
			Ship:               s.Id,
			Count:              3,
			CreatedAt:          action1.CompletionTime(),
			NextCompletionAt:   action1.CompletionTime().Add(completionTime),
			UnitCompletionTime: completionTime,
			Costs: []ShipActionCost{
				{
					Resource: metalResourceId,
					Amount:   108,
				},
				{
					Resource: crystalResourceId,
					Amount:   234,
				},
			},
		}
		assert.Equal(t, []ShipAction{action1, expectedAction}, p.ShipActions)
	})

	t.Run("deducts action costs from the available planet resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		s := generateTestShip(t, withShipCost)

		initialResources := slices.Clone(p.Resources)

		err := p.AddShipAction(s, 2)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		expectedMetalAmount := initialResources[0].Amount - float64(p.ShipActions[0].Costs[0].Amount)
		expectedCrystalAmount := initialResources[1].Amount - float64(p.ShipActions[0].Costs[1].Amount)
		expectedResources := []PlanetResource{
			{
				Resource: metalResourceId,
				Amount:   expectedMetalAmount,
			},
			{
				Resource: crystalResourceId,
				Amount:   expectedCrystalAmount,
			},
		}
		assert.Equal(t, expectedResources, p.Resources)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		p.UpdatedAt = someTime
		s := generateTestShip(t, withShipCost)

		initialVersion := p.Version

		err := p.AddShipAction(s, 1)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		assert.Equal(t, initialVersion+1, p.Version)
	})

	t.Run("does not bump updated at field", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip, withManyResources)
		p.UpdatedAt = someTime
		s := generateTestShip(t, withShipCost)

		err := p.AddShipAction(s, 1)
		require.NoError(t, err, "Actual err: %v", err)
		require.NotEmpty(t, p.ShipActions)

		assert.Equal(t, someTime, p.UpdatedAt)
	})
}

func TestUnit_Planet_UpdateToTime(t *testing.T) {
	someTime := time.Date(2026, time.June, 25, 20, 19, 37, 0, time.UTC)
	someTimeLater := someTime.Add(1*time.Hour + 2*time.Minute + 3*time.Second)

	t.Run("does not update resource when no production is defined", func(t *testing.T) {
		p := Planet{
			Resources: []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			UpdatedAt: someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 36.0, p.Resources[0].Amount)
	})

	t.Run("does not change resource value when already over the storage capacity", func(t *testing.T) {
		p := Planet{
			Resources:   []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:    []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 30}},
			Productions: []PlanetResourceProduction{{Resource: crystalResourceId, Production: 30}},
			UpdatedAt:   someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 36.0, p.Resources[0].Amount)
	})

	t.Run("does not change resource when update time is before already computed time", func(t *testing.T) {
		p := Planet{
			Resources:   []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:    []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 300}},
			Productions: []PlanetResourceProduction{{Resource: crystalResourceId, Production: 30}},
			UpdatedAt:   someTimeLater,
		}

		err := p.UpdateToTime(someTime)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 36.0, p.Resources[0].Amount)
	})

	t.Run("caps resource at storage capacity", func(t *testing.T) {
		p := Planet{
			Resources:   []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:    []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 45}},
			Productions: []PlanetResourceProduction{{Resource: crystalResourceId, Production: 30}},
			UpdatedAt:   someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 45.0, p.Resources[0].Amount)
	})

	t.Run("adds full production value when storage is sufficient", func(t *testing.T) {
		p := Planet{
			Resources:   []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:    []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 300}},
			Productions: []PlanetResourceProduction{{Resource: crystalResourceId, Production: 30}},
			UpdatedAt:   someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 67.025, p.Resources[0].Amount)
	})

	t.Run("adds all production for a resource", func(t *testing.T) {
		p := Planet{
			Resources: []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:  []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 300}},
			Productions: []PlanetResourceProduction{
				{Resource: crystalResourceId, Production: 30},
				{Resource: crystalResourceId, Production: 45, Building: &crystalMineId},
			},
			UpdatedAt: someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 113.5625, p.Resources[0].Amount)
	})

	t.Run("keeps resource at 0 when no storage is defined for it", func(t *testing.T) {
		p := Planet{
			Resources: []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:  nil,
			Productions: []PlanetResourceProduction{
				{Resource: crystalResourceId, Production: 30},
				{Resource: crystalResourceId, Production: 45, Building: &crystalMineId},
			},
			UpdatedAt: someTime,
		}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 36.0, p.Resources[0].Amount)
	})

	t.Run("bumps updated at field", func(t *testing.T) {
		p := Planet{UpdatedAt: someTime}

		err := p.UpdateToTime(someTimeLater)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, someTimeLater, p.UpdatedAt)
	})

	t.Run("does not bump updated at field when update time is in the past", func(t *testing.T) {
		p := Planet{UpdatedAt: someTimeLater}

		err := p.UpdateToTime(someTime)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, someTimeLater, p.UpdatedAt)
	})

	t.Run("returns error when building action finishes before update time", func(t *testing.T) {
		t1 := time.Date(2026, time.June, 26, 8, 30, 50, 0, time.UTC)
		t2 := time.Date(2026, time.June, 26, 8, 31, 50, 0, time.UTC)
		t3 := time.Date(2026, time.June, 26, 8, 32, 50, 0, time.UTC)

		p := Planet{
			BuildingAction: &BuildingAction{
				CompletedAt: t2,
			},
			UpdatedAt: t1,
		}

		err := p.UpdateToTime(t3)

		assert.ErrorIs(t, err, domainerrors.ErrPlanetNotUpToDate, "Actual err is: %v", err)
	})

	t.Run("leaves building action unchanged when completion is after update time", func(t *testing.T) {
		t1 := time.Date(2026, time.September, 4, 18, 21, 17, 0, time.UTC)
		t2 := time.Date(2026, time.September, 4, 18, 22, 17, 0, time.UTC)
		t3 := time.Date(2026, time.September, 4, 18, 23, 17, 0, time.UTC)

		p := Planet{
			Resources: []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:  []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 300}},
			Productions: []PlanetResourceProduction{
				{Resource: crystalResourceId, Production: 30},
				{Resource: crystalResourceId, Production: 45, Building: &crystalMineId},
			},
			BuildingAction: &BuildingAction{
				CompletedAt: t3,
			},
			UpdatedAt: t1,
		}

		err := p.UpdateToTime(t2)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 37.25, p.Resources[0].Amount)
		assert.Equal(t, t3, p.BuildingAction.CompletedAt)
	})

	t.Run("returns error when ship action finishes before update time", func(t *testing.T) {
		t1 := time.Date(2026, time.June, 26, 8, 30, 50, 0, time.UTC)
		t2 := time.Date(2026, time.June, 26, 8, 31, 50, 0, time.UTC)
		t3 := time.Date(2026, time.June, 26, 8, 32, 50, 0, time.UTC)

		p := Planet{
			ShipActions: []ShipAction{
				{
					Id:                 uuid.New(),
					Count:              3,
					CreatedAt:          t1,
					NextCompletionAt:   t2,
					UnitCompletionTime: t2.Sub(t1),
				},
			},
			UpdatedAt: t1,
		}

		err := p.UpdateToTime(t3)

		assert.ErrorIs(t, err, domainerrors.ErrPlanetNotUpToDate, "Actual err is: %v", err)
	})

	t.Run("leaves ship action unchanged when completion is after update time", func(t *testing.T) {
		t1 := time.Date(2026, time.September, 4, 18, 21, 17, 0, time.UTC)
		t2 := time.Date(2026, time.September, 4, 18, 22, 17, 0, time.UTC)
		t3 := time.Date(2026, time.September, 4, 18, 23, 17, 0, time.UTC)

		p := Planet{
			Resources: []PlanetResource{{Resource: crystalResourceId, Amount: 36}},
			Storages:  []PlanetResourceStorage{{Resource: crystalResourceId, Storage: 300}},
			Productions: []PlanetResourceProduction{
				{Resource: crystalResourceId, Production: 30},
				{Resource: crystalResourceId, Production: 45, Building: &crystalMineId},
			},
			ShipActions: []ShipAction{
				{
					Count:            2,
					NextCompletionAt: t3,
				},
			},
			UpdatedAt: t1,
		}

		err := p.UpdateToTime(t2)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Len(t, p.Resources, 1)
		assert.Equal(t, 37.25, p.Resources[0].Amount)
		assert.Equal(t, t3, p.ShipActions[0].NextCompletionAt)
	})
}

func TestUnit_Planet_ApplyBuildingAction(t *testing.T) {
	t1 := time.Date(2026, time.June, 26, 8, 41, 30, 0, time.UTC)
	t2 := time.Date(2026, time.June, 26, 8, 42, 30, 0, time.UTC)

	t.Run("returns error when no action is in progress", func(t *testing.T) {
		p := Planet{BuildingAction: nil}

		err := p.ApplyBuildingAction()

		assert.ErrorIs(t, err, domainerrors.ErrNoActionInProgress, "Actual err: %v", err)
	})

	t.Run("returns error when planet update time is not matching action completion time", func(t *testing.T) {
		p := Planet{
			BuildingAction: &BuildingAction{
				CompletedAt: t2,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()

		assert.ErrorIs(t, err, domainerrors.ErrBuildingActionNotCompleted, "Actual err: %v", err)
	})

	t.Run("applies resource production changes when applicable", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: metalMineId, Level: 1},
			},
			Productions: []PlanetResourceProduction{
				{Resource: metalResourceId, Production: 50},
				{Resource: metalResourceId, Production: 30, Building: &metalMineId},
			},
			BuildingAction: &BuildingAction{
				Building:     metalMineId,
				DesiredLevel: 2,
				Productions: []BuildingActionResourceProduction{
					{Resource: metalResourceId, Production: 45},
				},
				CompletedAt: t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResourceProduction{
			{Resource: metalResourceId, Production: 50},
			{Resource: metalResourceId, Production: 45, Building: &metalMineId},
		}
		assert.Equal(t, expected, p.Productions)
	})

	t.Run("registers new resource production for building when applicable", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: metalMineId, Level: 1},
			},
			Productions: []PlanetResourceProduction{
				{Resource: metalResourceId, Production: 30},
			},
			BuildingAction: &BuildingAction{
				Building:     metalMineId,
				DesiredLevel: 2,
				Productions: []BuildingActionResourceProduction{
					{Resource: metalResourceId, Production: 45},
				},
				CompletedAt: t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResourceProduction{
			{Resource: metalResourceId, Production: 30},
			{Resource: metalResourceId, Production: 45, Building: &metalMineId},
		}
		assert.Equal(t, expected, p.Productions)
	})

	t.Run("does not change resource production when action has no effect", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: metalMineId, Level: 1},
			},
			Productions: []PlanetResourceProduction{
				{Resource: metalResourceId, Production: 30},
			},
			BuildingAction: &BuildingAction{
				Building:     metalMineId,
				DesiredLevel: 2,
				Productions:  []BuildingActionResourceProduction{},
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResourceProduction{
			{Resource: metalResourceId, Production: 30},
		}
		assert.Equal(t, expected, p.Productions)
	})

	t.Run("applies resource storage changes when applicable", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: metalMineId, Level: 1},
			},
			Storages: []PlanetResourceStorage{
				{Resource: metalResourceId, Storage: 1000},
			},
			BuildingAction: &BuildingAction{
				Building:     metalMineId,
				DesiredLevel: 2,
				Storages: []BuildingActionResourceStorage{
					{Resource: metalResourceId, Storage: 2000},
				},
				CompletedAt: t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResourceStorage{
			{Resource: metalResourceId, Storage: 2000},
		}
		assert.Equal(t, expected, p.Storages)
	})

	t.Run("does not change resource storage when action has no effect", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: metalMineId, Level: 1},
			},
			Storages: []PlanetResourceStorage{
				{Resource: metalResourceId, Storage: 1000},
			},
			BuildingAction: &BuildingAction{
				Building:     metalMineId,
				DesiredLevel: 2,
				Storages:     []BuildingActionResourceStorage{},
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetResourceStorage{
			{Resource: metalResourceId, Storage: 1000},
		}
		assert.Equal(t, expected, p.Storages)
	})

	t.Run("updates building to desired level", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: crystalMineId, Level: 1},
			},
			BuildingAction: &BuildingAction{
				Building:     crystalMineId,
				DesiredLevel: 2,
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetBuilding{
			{Building: crystalMineId, Level: 2},
		}
		assert.Equal(t, expected, p.Buildings)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: crystalMineId, Level: 1},
			},
			Version: 0,
			BuildingAction: &BuildingAction{
				Building:     crystalMineId,
				DesiredLevel: 2,
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, 1, p.Version)
	})

	t.Run("does not change updated at field", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: crystalMineId, Level: 1},
			},
			Version: 0,
			BuildingAction: &BuildingAction{
				Building:     crystalMineId,
				DesiredLevel: 2,
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, t1, p.UpdatedAt)
	})

	t.Run("removes building action from planet", func(t *testing.T) {
		p := Planet{
			Buildings: []PlanetBuilding{
				{Building: crystalMineId, Level: 1},
			},
			Version: 0,
			BuildingAction: &BuildingAction{
				Building:     crystalMineId,
				DesiredLevel: 2,
				CompletedAt:  t1,
			},
			UpdatedAt: t1,
		}

		err := p.ApplyBuildingAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Nil(t, p.BuildingAction)
	})
}

func TestUnit_Planet_ApplyShipAction(t *testing.T) {
	t1 := time.Date(2026, time.September, 3, 8, 17, 30, 0, time.UTC)
	t2 := time.Date(2026, time.September, 3, 8, 18, 30, 0, time.UTC)
	duration := 1 * time.Hour

	t.Run("returns error when no action is in progress", func(t *testing.T) {
		p := Planet{ShipActions: nil}
		err := p.ApplyShipAction()
		assert.ErrorIs(t, err, domainerrors.ErrNoActionInProgress, "Actual err: %v", err)

		p = Planet{ShipActions: []ShipAction{}}
		err = p.ApplyShipAction()
		assert.ErrorIs(t, err, domainerrors.ErrNoActionInProgress, "Actual err: %v", err)
	})

	t.Run("returns error when planet update time is not matching action completion time", func(t *testing.T) {
		p := Planet{
			ShipActions: []ShipAction{
				{
					NextCompletionAt:   t2,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()

		assert.ErrorIs(t, err, domainerrors.ErrShipActionNotCompleted, "Actual err: %v", err)
	})

	t.Run("registers new ships when completion succeeds", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: smallCargoId, Count: 1},
			},
			ShipActions: []ShipAction{
				{
					Ship:               smallCargoId,
					Count:              2,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []PlanetShip{{Ship: smallCargoId, Count: 2}}
		assert.Equal(t, expected, p.Ships)
	})

	t.Run("prepares the ship action for the next completion when not completed", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: smallCargoId, Count: 1},
			},
			ShipActions: []ShipAction{
				{
					Ship:               smallCargoId,
					Count:              2,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []ShipAction{
			{
				Ship:               smallCargoId,
				Count:              1,
				NextCompletionAt:   t1.Add(duration),
				UnitCompletionTime: duration,
			},
		}
		assert.Equal(t, expected, p.ShipActions)
	})

	t.Run("removes ship action from planet when fully completed", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: lightFighterId, Count: 1},
			},
			Version: 0,
			ShipActions: []ShipAction{
				{
					Ship:               lightFighterId,
					Count:              1,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Empty(t, p.ShipActions)
	})

	t.Run("leaves other ship actions unchanged when one is removed", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: lightFighterId, Count: 1},
			},
			Version: 0,
			ShipActions: []ShipAction{
				{
					Ship:               lightFighterId,
					Count:              1,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
				{
					Ship:               smallCargoId,
					Count:              1,
					NextCompletionAt:   t2,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		expected := []ShipAction{
			{
				Ship:               smallCargoId,
				Count:              1,
				NextCompletionAt:   t2,
				UnitCompletionTime: duration,
			},
		}
		assert.Equal(t, expected, p.ShipActions)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: lightFighterId, Count: 1},
			},
			Version: 0,
			ShipActions: []ShipAction{
				{
					Ship:               lightFighterId,
					Count:              2,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, 1, p.Version)
	})

	t.Run("does not change updated at field", func(t *testing.T) {
		p := Planet{
			Ships: []PlanetShip{
				{Ship: lightFighterId, Count: 1},
			},
			Version: 0,
			ShipActions: []ShipAction{
				{
					Ship:               lightFighterId,
					Count:              2,
					NextCompletionAt:   t1,
					UnitCompletionTime: duration,
				},
			},
			UpdatedAt: t1,
		}

		err := p.ApplyShipAction()
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, t1, p.UpdatedAt)
	})
}

func TestUnit_Planet_CreateFleet(t *testing.T) {
	t.Run("returns error when planet does not have enough ships", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{
					Ship:  p.Ships[0].Ship,
					Count: p.Ships[0].Count + 1,
				},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		_, err := p.CreateFleet(order, flight)

		assert.ErrorIs(t, err, domainerrors.ErrNotEnoughShips, "Actual err: %v", err)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("returns error when planet does not have enough resources", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)
		p.Resources = []PlanetResource{
			{Resource: metalResourceId, Amount: 14},
			{Resource: uuid.New(), Amount: 65},
			{Resource: crystalResourceId, Amount: 874},
		}

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{Ship: p.Ships[0].Ship, Count: p.Ships[0].Count},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 14},
				{Resource: p.Resources[1].Resource, Amount: 65},
				{Resource: crystalResourceId, Amount: 875},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		_, err := p.CreateFleet(order, flight)

		assert.ErrorIs(t, err, domainerrors.ErrNotEnoughResources, "Actual err: %v", err)
		assert.Equal(t, 3, p.Version)
	})

	t.Run("deducts fleet ships from the available planet ships", func(t *testing.T) {
		p := generateTestPlanet(t)
		p.Ships = []PlanetShip{
			{Ship: lightFighterId, Count: 4},
			{Ship: smallCargoId, Count: 5},
			{Ship: uuid.New(), Count: 13},
		}

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{Ship: smallCargoId, Count: 5},
				{Ship: lightFighterId, Count: 1},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		_, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		expectedShips := []PlanetShip{
			{Ship: lightFighterId, Count: 3},
			{Ship: smallCargoId, Count: 0},
			{Ship: p.Ships[2].Ship, Count: 13},
		}
		assert.Equal(t, expectedShips, p.Ships)
	})

	t.Run("deducts fleet cargo from the available planet resources", func(t *testing.T) {
		p := generateTestPlanet(t)
		p.Ships = []PlanetShip{
			{Ship: lightFighterId, Count: 4},
			{Ship: smallCargoId, Count: 5},
		}
		p.Resources = []PlanetResource{
			{Resource: metalResourceId, Amount: 87},
			{Resource: crystalResourceId, Amount: 145},
			{Resource: uuid.New(), Amount: 568},
		}

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{Ship: smallCargoId, Count: 5},
				{Ship: lightFighterId, Count: 1},
			},
			Cargo: []FleetResource{
				{Resource: metalResourceId, Amount: 87},
				{Resource: crystalResourceId, Amount: 48},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		_, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		expectedResources := []PlanetResource{
			{Resource: metalResourceId, Amount: 0},
			{Resource: crystalResourceId, Amount: 97},
			{Resource: p.Resources[2].Resource, Amount: 568},
		}
		assert.Equal(t, expectedResources, p.Resources)
	})

	t.Run("returns fleet with expected arrival and return times", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem + 5,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{
					Ship:  lightFighterId,
					Count: 1,
				},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       2500,
		}

		actual, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		flightDuration := 12482 * time.Second
		expected := Fleet{
			Id:      actual.Id,
			Source:  p.Id,
			Mission: order.Mission,
			Destination: FleetDestination{
				Coordinate: order.Destination,
				Target:     nil,
			},
			Ships: order.Ships,
			Schedule: FleetFlightSchedule{
				ArrivalAt: p.UpdatedAt.Add(flightDuration),
				ReturnAt:  p.UpdatedAt.Add(2 * flightDuration),
				Status:    StatusOutbound,
			},
			CreatedAt: p.UpdatedAt,
			UpdatedAt: p.UpdatedAt,
			Version:   0,
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("returns fleet with expected arrival and return times when target is a planet", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		order := FleetOrder{
			Mission: MissionTransport,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem + 5,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{
					Ship:  lightFighterId,
					Count: 1,
				},
			},
		}
		targetId := uuid.New()
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Target:      &targetId,
			Speed:       2500,
		}

		actual, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		flightDuration := 12482 * time.Second
		expected := Fleet{
			Id:      actual.Id,
			Source:  p.Id,
			Mission: order.Mission,
			Destination: FleetDestination{
				Coordinate: order.Destination,
				Target:     &targetId,
			},
			Ships: order.Ships,
			Schedule: FleetFlightSchedule{
				ArrivalAt: p.UpdatedAt.Add(flightDuration),
				ReturnAt:  p.UpdatedAt.Add(2 * flightDuration),
				Status:    StatusOutbound,
			},
			CreatedAt: p.UpdatedAt,
			UpdatedAt: p.UpdatedAt,
			Version:   0,
		}
		assert.Equal(t, expected, actual)
	})

	t.Run("bumps version by one", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{
					Ship:  p.Ships[0].Ship,
					Count: 1,
				},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		initialVersion := p.Version

		_, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, initialVersion+1, p.Version)
	})

	t.Run("does not bump updated at field", func(t *testing.T) {
		p := generateTestPlanet(t, withPlanetShip)

		order := FleetOrder{
			Mission: MissionColonize,
			Destination: Coordinate{
				Galaxy:      p.Coordinate.Galaxy,
				SolarSystem: p.Coordinate.SolarSystem,
				Position:    p.Coordinate.Position + 1,
			},
			Ships: []FleetShip{
				{
					Ship:  p.Ships[0].Ship,
					Count: 1,
				},
			},
		}
		flight := FleetFlight{
			StartTime:   p.UpdatedAt,
			Source:      p.Coordinate,
			Destination: order.Destination,
			Speed:       1000,
		}

		_, err := p.CreateFleet(order, flight)
		require.NoError(t, err, "Actual err: %v", err)

		assert.Equal(t, someTime, p.UpdatedAt)
	})
}

func TestUnit_Planet_AddShips(t *testing.T) {
	t.Run("adds fleet ship count to matching ship", func(t *testing.T) {
		p := generateTestPlanet(t)

		p.Ships = []PlanetShip{
			{Ship: lightFighterId, Count: 10},
			{Ship: smallCargoId, Count: 5},
		}
		initialVersion := p.Version
		initialUpdatedAt := p.UpdatedAt

		ships := []FleetShip{{Ship: smallCargoId, Count: 4}}
		p.AddShips(ships)

		expected := []PlanetShip{
			{Ship: lightFighterId, Count: 10},
			{Ship: smallCargoId, Count: 9},
		}
		assert.Equal(t, expected, p.Ships)
		assert.Equal(t, initialVersion+1, p.Version)
		assert.Equal(t, initialUpdatedAt, p.UpdatedAt)
	})

	t.Run("does not add unknown resource to planet", func(t *testing.T) {
		p := generateTestPlanet(t)

		p.Ships = []PlanetShip{
			{Ship: lightFighterId, Count: 10},
		}
		initialVersion := p.Version
		initialUpdatedAt := p.UpdatedAt

		ships := []FleetShip{{Ship: smallCargoId, Count: 4}}
		p.AddShips(ships)

		expected := []PlanetShip{
			{Ship: lightFighterId, Count: 10},
		}
		assert.Equal(t, expected, p.Ships)
		assert.Equal(t, initialVersion+1, p.Version)
		assert.Equal(t, initialUpdatedAt, p.UpdatedAt)
	})
}

func TestUnit_Planet_AddResources(t *testing.T) {
	t.Run("adds fleet resource amount to matching resource", func(t *testing.T) {
		p := generateTestPlanet(t)

		p.Resources = []PlanetResource{
			{Resource: metalResourceId, Amount: 10.1},
			{Resource: crystalResourceId, Amount: 5.2},
		}
		initialVersion := p.Version
		initialUpdatedAt := p.UpdatedAt

		resources := []FleetResource{{Resource: crystalResourceId, Amount: 4.1}}
		p.AddResources(resources)

		expected := []PlanetResource{
			{Resource: metalResourceId, Amount: 10.1},
			{Resource: crystalResourceId, Amount: 9.3},
		}
		assert.Equal(t, expected, p.Resources)
		assert.Equal(t, initialVersion+1, p.Version)
		assert.Equal(t, initialUpdatedAt, p.UpdatedAt)
	})

	t.Run("does not add unknown resource to planet", func(t *testing.T) {
		p := generateTestPlanet(t)

		p.Resources = []PlanetResource{
			{Resource: metalResourceId, Amount: 10.1},
		}
		initialVersion := p.Version
		initialUpdatedAt := p.UpdatedAt

		resources := []FleetResource{{Resource: crystalResourceId, Amount: 4.1}}
		p.AddResources(resources)

		expected := []PlanetResource{
			{Resource: metalResourceId, Amount: 10.1},
		}
		assert.Equal(t, expected, p.Resources)
		assert.Equal(t, initialVersion+1, p.Version)
		assert.Equal(t, initialUpdatedAt, p.UpdatedAt)
	})
}

func generateTestPlanet(
	t *testing.T,
	modifiers ...func(*testing.T, *Planet),
) Planet {
	t.Helper()

	p := Planet{
		Id:        uuid.New(),
		Fields:    100,
		UpdatedAt: someTime,
		Version:   3,
	}

	for _, modifier := range modifiers {
		modifier(t, &p)
	}

	return p
}

func withManyResources(t *testing.T, p *Planet) {
	t.Helper()

	// High enough values to not have to worry about costs
	p.Resources = []PlanetResource{
		{
			Resource: metalResourceId,
			Amount:   999999,
		},
		{
			Resource: crystalResourceId,
			Amount:   999999,
		},
	}
}

func withPlanetBuilding(t *testing.T, p *Planet) {
	p.Buildings = []PlanetBuilding{
		{
			Building: buildingId,
			Level:    4,
		},
	}
}

func withPlanetShip(t *testing.T, p *Planet) {
	p.Ships = []PlanetShip{
		{
			Ship:  lightFighterId,
			Count: 4,
		},
	}
}

func withPlanetShipAction(t *testing.T, p *Planet) {
	p.ShipActions = []ShipAction{
		{
			Id:    uuid.New(),
			Ship:  lightFighterId,
			Count: 4,
		},
	}
}
