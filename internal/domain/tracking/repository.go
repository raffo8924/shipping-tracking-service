package tracking

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	CreateTrackingAndUpdateCargoStatus(ctx context.Context, u *CreateRequest) (*Tracking, error)
	Query(ctx context.Context, cargoId uuid.UUID) (*ResponseList, error)
	IsStatusTransitionAllowed(ctx context.Context, fromStatusCode, toStatusCode string, reasonCode *string) (bool, error)
	SaveEvent(ctx context.Context, event TrackingEvent) error
}
