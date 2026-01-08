package tracking

import (
	"github.com/google/uuid"
)

type Repository interface {
	CreateTrackingAndUpdateCargoStatus(u *CreateRequest) (*Tracking, error)
	Query(cargoId uuid.UUID) (*ResponseList, error)
	IsStatusTransitionAllowed(fromStatusCode, toStatusCode string, reasonCode *string) (bool, error)
}
