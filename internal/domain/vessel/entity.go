package vessel

import (
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
)

type Vessel struct {
	ID         uuid.UUID
	Name       string
	Capacity   int
	CurrentLat *float32
	CurrentLng *float32
	CreatedAt  time.Time
	CreatedBy  *string
	UpdatedAt  *time.Time
	UpdatedBy  *string
}

type Request struct {
	Name       string
	Capacity   int
	CurrentLat *float32
	CurrentLng *float32
}

type CreateRequest struct {
	ID uuid.UUID
	Request
}

type UpdateRequest struct {
	Request
}

type Filter struct {
	ID    *uuid.UUID
	Page  *int
	Limit *int
	Sort  *string
	Name  *string
}

type ResponseList struct {
	Items []Vessel
	common.GenericResponseList
}
