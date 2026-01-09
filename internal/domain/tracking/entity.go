package tracking

import (
	"time"

	"github.com/google/uuid"
)

type Tracking struct {
	ID             uuid.UUID
	CargoId        uuid.UUID
	FromStatusCode *string
	ToStatusCode   string
	ReasonCode     *string
	Note           *string

	CreatedAt time.Time
	CreatedBy *string
	UpdatedAt *time.Time
	UpdatedBy *string
}

type CreateRequest struct {
	ID uuid.UUID
	Request
}

type Request struct {
	CargoId      uuid.UUID
	ToStatusCode string
	ReasonCode   *string
	Note         *string
}

type ResponseList struct {
	Items []Tracking
}

type TrackingEvent struct {
	CargoID   uuid.UUID `json:"cargo_id"`
	OldStatus *string   `json:"old_status,omitempty"`
	NewStatus string    `json:"new_status"`
	Timestamp time.Time `json:"timestamp"`
}
