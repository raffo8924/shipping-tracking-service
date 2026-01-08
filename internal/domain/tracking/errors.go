package tracking

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrCargoInvalid = &common.DomainError{
		Code:    common.CodeTrackingCargoInvalid,
		Message: "cargo invalid",
	}

	ErrCargoNotFound = &common.DomainError{
		Code:    common.CodeCargoNotFound,
		Message: "cargo not found",
	}

	ErrTrackingInvalidStatusTransition = &common.DomainError{
		Code:    common.CodeTrackingInvalidStatusTransition,
		Message: "The requested status transition is not allowed for the current cargo status",
	}

	ErrTrackingAlreadyInitialized = &common.DomainError{
		Code:    common.CodeTrackingAlreadyInitialized,
		Message: "Tracking already initialized",
	}

	ErrTrackingNotInitialized = &common.DomainError{
		Code:    common.CodeTrackingNotInitialized,
		Message: "Tracking not initialized",
	}

	ErrTrackingNoopTransition = &common.DomainError{
		Code:    common.CodeTrackingNoopTransition,
		Message: "Tracking noop Transition",
	}
)
