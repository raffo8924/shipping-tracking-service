package tracking

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrCargoInvalid = common.NewDomainError(
		common.CodeTrackingCargoInvalid,
		"cargo invalid",
	)

	ErrCargoNotFound = common.NewDomainError(
		common.CodeCargoNotFound,
		"cargo not found",
	)

	ErrTrackingInvalidStatusTransition = common.NewDomainError(
		common.CodeTrackingInvalidStatusTransition,
		"The requested status transition is not allowed for the current cargo status",
	)

	ErrTrackingAlreadyInitialized = common.NewDomainError(
		common.CodeTrackingAlreadyInitialized,
		"Tracking already initialized",
	)

	ErrTrackingNotInitialized = common.NewDomainError(
		common.CodeTrackingNotInitialized,
		"Tracking not initialized",
	)

	ErrTrackingNoopTransition = common.NewDomainError(
		common.CodeTrackingNoopTransition,
		"Tracking noop Transition",
	)
)
