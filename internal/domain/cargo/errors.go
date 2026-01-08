package cargo

import "github.com/raffo8924/shipping-tracking-service/internal/domain/common"

var (
	ErrCargoInvalidReference = common.NewDomainError(
		common.CodeCargoInvalidReference,
		"cargo reference must not be empty",
	)

	ErrCargoInvalidDescription = common.NewDomainError(
		common.CodeCargoInvalidDescription,
		"cargo description must not be empty",
	)

	ErrCargoNotFoundVesselId = common.NewDomainError(
		common.CodeCargoNotFoundVesselId,
		"vesselId not found",
	)

	ErrCargoInvalidVesselId = common.NewDomainError(
		common.CodeCargoInvalidVesselId,
		"vesselId invalid",
	)

	ErrCargoReferenceExists = common.NewDomainError(
		common.CodeCargoReferenceExists,
		"reference already exists",
	)

	ErrCargoNotFound = common.NewDomainError(
		common.CodeCargoNotFound,
		"cargo not found",
	)

	ErrCargoStatusCodeMustBePending = common.NewDomainError(
		common.CodeCargoStatusCodeMustBePending,
		"Status code must be PENDING",
	)
)
