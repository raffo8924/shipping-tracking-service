package vessel

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrInvalidName = common.NewDomainError(
		common.CodeVesselInvalidName,
		"vessel name must not be empty",
	)

	ErrInvalidCapacity = common.NewDomainError(
		common.CodeVesselInvalidCapacity,
		"vessel capacity must be greater than zero",
	)

	ErrNameAlreadyUsed = common.NewDomainError(
		common.CodeVesselNameExists,
		"vessel name already exists",
	)

	ErrVesselNotFound = common.NewDomainError(
		common.CodeVesselNotFound,
		"vessel not found",
	)

	ErrVesselInUse = common.NewDomainError(
		common.CodeVesselInUse,
		"vessel is used by cargos",
	)
)
