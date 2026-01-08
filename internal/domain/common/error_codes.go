package common

const (
	CodeVesselInvalidName     = "VESSEL_INVALID_NAME"
	CodeVesselInvalidCapacity = "VESSEL_INVALID_CAPACITY"
	CodeVesselNameExists      = "VESSEL_NAME_ALREADY_EXISTS"
	CodeVesselNotFound        = "VESSEL_NOT_FOUND"
	CodeVesselInUse           = "VESSEL_IN_USE"

	CodeCargoInvalidReference        = "CARGO_INVALID_REFERENCE"
	CodeCargoInvalidDescription      = "CARGO_INVALID_DESCRIPTION"
	CodeCargoNotFoundVesselId        = "CARGO_NOT_FOUND_VESSEL_ID"
	CodeCargoInvalidVesselId         = "CARGO_INVALID_VESSEL_ID"
	CodeCargoReferenceExists         = "CARGO_REFERENCE_ALREADY_EXISTS"
	CodeCargoNotFound                = "CARGO_NOT_FOUND"
	CodeCargoStatusCodeMustBePending = "CARGO_STATUS_CODE_MUST_BE_PENDING"

	CodeTrackingCargoInvalid            = "TRACKING_INVALID_CARGO"
	CodeTrackingInvalidStatusTransition = "TRACKING_INVALID_STATUS_TRANSITION"
	CodeTrackingAlreadyInitialized      = "TRACKING_ALREADY_INITIALIZED"
	CodeTrackingNotInitialized          = "TRACKING_NOT_INITIALIZED"
	CodeTrackingNoopTransition          = "TRACKING_NOOP_TRANSITION"
)
