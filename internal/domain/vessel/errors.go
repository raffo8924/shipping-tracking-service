package vessel

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrInvalidName = &common.DomainError{
		Code:    common.CodeVesselInvalidName,
		Message: "vessel name must not be empty",
	}

	ErrInvalidCapacity = &common.DomainError{
		Code:    common.CodeVesselInvalidCapacity,
		Message: "vessel capacity must be greater than zero",
	}

	ErrNameAlreadyUsed = &common.DomainError{
		Code:    common.CodeVesselNameExists,
		Message: "vessel name already exists",
	}

	ErrVesselNotFound = &common.DomainError{
		Code:    common.CodeVesselNotFound,
		Message: "vessel not found",
	}

	ErrVesselInUse = &common.DomainError{
		Code:    common.CodeVesselInUse,
		Message: "vessel is used by cargos",
	}
)
