package domainerrors

import "github.com/Knoblauchpilze/backend-toolkit/pkg/errors"

const (
	resourceNotFound errors.ErrorCode = 600

	buildingNotFound       errors.ErrorCode = 602
	shipNotFound           errors.ErrorCode = 603
	universeNotFound       errors.ErrorCode = 604
	playerNotFound         errors.ErrorCode = 605
	planetResourceNotFound errors.ErrorCode = 606
	planetNotFound         errors.ErrorCode = 607

	nameAlreadyTaken             errors.ErrorCode = 610
	actionAlreadyInProgress      errors.ErrorCode = 611
	noActionInProgress           errors.ErrorCode = 612
	notEnoughResources           errors.ErrorCode = 613
	optimisticLockingException   errors.ErrorCode = 614
	planetNotUpToDate            errors.ErrorCode = 615
	buildingActionNotCompleted   errors.ErrorCode = 616
	mutationWithoutVersionBump   errors.ErrorCode = 617
	planetDeletionFailed         errors.ErrorCode = 618
	resourceCreationFailed       errors.ErrorCode = 619
	homeworldCannotBeDeleted     errors.ErrorCode = 620
	universeIsNotEmpty           errors.ErrorCode = 621
	coordinateAlreadyUsed        errors.ErrorCode = 622
	allFieldsUsed                errors.ErrorCode = 623
	shipActionNotCompleted       errors.ErrorCode = 624
	shipActionAlreadyCompleted   errors.ErrorCode = 625
	unsupportedDatabaseEnumValue errors.ErrorCode = 626
	requirementsNotMet           errors.ErrorCode = 627
	coordinatesOutOfBound        errors.ErrorCode = 628
	noShipInFleet                errors.ErrorCode = 629
	notEnoughShips               errors.ErrorCode = 630
	fleetDestinationInvalid      errors.ErrorCode = 631
	fleetInFlight                errors.ErrorCode = 632
	invalidFleetConfiguration    errors.ErrorCode = 633
	fleetNotUpToDate             errors.ErrorCode = 634
	unsupportedFleetStatus       errors.ErrorCode = 635
	fleetAlreadyArrived          errors.ErrorCode = 636
	wrongFleetTarget             errors.ErrorCode = 637
	unsupportedFleetEventType    errors.ErrorCode = 638
	invalidSimulationStepResult  errors.ErrorCode = 639
	noFleetEvent                 errors.ErrorCode = 640
	invalidFleetCargo            errors.ErrorCode = 641
)

var (
	ErrUnsupportedDatabaseEnumValue = errors.FromCode(unsupportedDatabaseEnumValue)

	ErrNotFound         = errors.FromCode(resourceNotFound)
	ErrBuildingNotFound = errors.FromCode(buildingNotFound)
	ErrShipNotFound     = errors.FromCode(shipNotFound)
	ErrUniverseNotFound = errors.FromCode(universeNotFound)
	ErrPlayerNotFound   = errors.FromCode(playerNotFound)
	ErrResourceNotFound = errors.FromCode(planetResourceNotFound)
	ErrPlanetNotFound   = errors.FromCode(planetNotFound)

	ErrNameAlreadyTaken            = errors.FromCode(nameAlreadyTaken)
	ErrActionAlreadyInProgress     = errors.FromCode(actionAlreadyInProgress)
	ErrNoActionInProgress          = errors.FromCode(noActionInProgress)
	ErrNotEnoughResources          = errors.FromCode(notEnoughResources)
	ErrOptimisticLocking           = errors.FromCode(optimisticLockingException)
	ErrPlanetNotUpToDate           = errors.FromCode(planetNotUpToDate)
	ErrBuildingActionNotCompleted  = errors.FromCode(buildingActionNotCompleted)
	ErrMutationWithoutVersionBump  = errors.FromCode(mutationWithoutVersionBump)
	ErrPlanetDeletionFailed        = errors.FromCode(planetDeletionFailed)
	ErrResourceCreationFailed      = errors.FromCode(resourceCreationFailed)
	ErrHomeworldCannotBeDeleted    = errors.FromCode(homeworldCannotBeDeleted)
	ErrUniverseIsNotEmpty          = errors.FromCode(universeIsNotEmpty)
	ErrCoordinateAlreadyUsed       = errors.FromCode(coordinateAlreadyUsed)
	ErrAllFieldsUsed               = errors.FromCode(allFieldsUsed)
	ErrShipActionNotCompleted      = errors.FromCode(shipActionNotCompleted)
	ErrShipActionAlreadyCompleted  = errors.FromCode(shipActionAlreadyCompleted)
	ErrRequirementsNotMet          = errors.FromCode(requirementsNotMet)
	ErrCoordinatesOutOfBound       = errors.FromCode(coordinatesOutOfBound)
	ErrNoShipInFleet               = errors.FromCode(noShipInFleet)
	ErrNotEnoughShips              = errors.FromCode(notEnoughShips)
	ErrFleetDestinationInvalid     = errors.FromCode(fleetDestinationInvalid)
	ErrFleetInFlight               = errors.FromCode(fleetInFlight)
	ErrInvalidFleetConfiguration   = errors.FromCode(invalidFleetConfiguration)
	ErrFleetNotUpToDate            = errors.FromCode(fleetNotUpToDate)
	ErrUnsupportedFleetStatus      = errors.FromCode(unsupportedFleetStatus)
	ErrFleetAlreadyArrived         = errors.FromCode(fleetAlreadyArrived)
	ErrWrongFleetTarget            = errors.FromCode(wrongFleetTarget)
	ErrUnsupportedFleetEventType   = errors.FromCode(unsupportedFleetEventType)
	ErrInvalidSimulationStepResult = errors.FromCode(invalidSimulationStepResult)
	ErrNoFleetEvent                = errors.FromCode(noFleetEvent)
	ErrInvalidFleetCargo           = errors.FromCode(invalidFleetCargo)
)
