package cargo

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrCargoInvalidReference = &common.DomainError{
		Code:    common.CodeCargoInvalidReference,
		Message: "cargo reference must not be empty",
	}

	ErrCargoInvalidDescription = &common.DomainError{
		Code:    common.CodeCargoInvalidDescription,
		Message: "cargo description must not be empty",
	}

	ErrCargoNotFoundVesselId = &common.DomainError{
		Code:    common.CodeCargoNotFoundVesselId,
		Message: "vesselId not found",
	}

	ErrCargoInvalidVesselId = &common.DomainError{
		Code:    common.CodeCargoInvalidVesselId,
		Message: "vesselId invalid",
	}

	ErrCargoReferenceExists = &common.DomainError{
		Code:    common.CodeCargoReferenceExists,
		Message: "reference already exists",
	}

	ErrCargoNotFound = &common.DomainError{
		Code:    common.CodeCargoNotFound,
		Message: "cargo not found",
	}

	ErrCargoStatusCodeMustBePending = &common.DomainError{
		Code:    common.CodeCargoStatusCodeMustBePending,
		Message: "Status code must be PENDING",
	}
)
