package tracking

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type trackingEventService struct {
	RepoTracking tracking.Repository
	RepoCargo    cargo.Repository
}

// NewTrackingEventService constructor
func NewTrackingEventService(repoTracking tracking.Repository, repoCargo cargo.Repository) EventService {
	return &trackingEventService{RepoTracking: repoTracking, RepoCargo: repoCargo}
}

func (c *trackingEventService) RegisterEvent(ctx context.Context, event tracking.TrackingEvent) error {
	if event.CargoID == uuid.Nil {
		return tracking.ErrCargoInvalid
	}
	if event.NewStatus == "" {
		return errors.New("new status is required")
	}

	cargoFound, err := c.RepoCargo.FindByID(ctx, event.CargoID)
	if err != nil {
		return err
	}
	if cargoFound == nil {
		return tracking.ErrCargoNotFound
	}

	return c.RepoTracking.SaveEvent(ctx, event)
}
