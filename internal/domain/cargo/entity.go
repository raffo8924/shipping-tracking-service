package cargo

import (
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
)

type Cargo struct {
	ID          uuid.UUID
	Reference   string
	Description *string
	VesselID    uuid.UUID
	StatusCode  *string
	CreatedAt   time.Time
	CreatedBy   *string
	UpdatedAt   *time.Time
	UpdatedBy   *string
}

type Request struct {
	Reference   string
	Description *string
	VesselID    uuid.UUID
}

type CreateRequest struct {
	ID uuid.UUID
	Request
}

type UpdateRequest struct {
	Request
}

type Filter struct {
	ID         *uuid.UUID
	Page       *int
	Limit      *int
	Sort       *string
	Reference  *string
	VesselID   *uuid.UUID
	StatusCode *string
}

type ResponseList struct {
	Items []Cargo
	common.GenericResponseList
}
