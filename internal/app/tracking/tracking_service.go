package tracking

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type trackingService struct {
	repoTracking tracking.Repository
	repoCargo    cargo.Repository
	publisher    tracking.Publisher
}

// NewTrackingService constructor
func NewTrackingService(repoTracking tracking.Repository, repoCargo cargo.Repository, publisher tracking.Publisher) Service {
	return &trackingService{repoTracking: repoTracking, repoCargo: repoCargo, publisher: publisher}
}

func (c *trackingService) Create(ctx context.Context, input tracking.CreateRequest) (*tracking.Tracking, error) {
	if input.CargoId == uuid.Nil {
		return nil, tracking.ErrCargoInvalid
	}

	cargoFound, err := c.repoCargo.FindByID(ctx, input.CargoId)
	if err != nil {
		return nil, err
	}
	if cargoFound == nil {
		return nil, tracking.ErrCargoNotFound
	}

	if cargoFound.StatusCode == nil || *cargoFound.StatusCode == "" {
		return nil, tracking.ErrTrackingNotInitialized
	}

	if *cargoFound.StatusCode == input.ToStatusCode {
		return nil, tracking.ErrTrackingNoopTransition
	}

	allowed, err := c.repoTracking.IsStatusTransitionAllowed(ctx, *cargoFound.StatusCode, input.ToStatusCode, input.ReasonCode)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, tracking.ErrTrackingInvalidStatusTransition
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	input.ID = id

	created, err := c.repoTracking.CreateTrackingAndUpdateCargoStatus(ctx, &input)
	if err != nil {
		return nil, err
	}

	evt := tracking.TrackingEvent{
		CargoID:   created.CargoId.String(),
		OldStatus: created.FromStatusCode,
		NewStatus: created.ToStatusCode,
		Timestamp: created.CreatedAt.UTC().Format(time.RFC3339),
	}

	_ = c.publisher.PublishTrackingEvent(ctx, evt)

	return created, nil
}

// Find implements Service.
func (c *trackingService) Find(ctx context.Context, cargoId uuid.UUID) (*tracking.ResponseList, error) {

	cargoFound, err := c.repoCargo.FindByID(ctx, cargoId)
	if err != nil {
		return nil, err
	}
	if cargoFound == nil {
		return nil, tracking.ErrCargoNotFound
	}

	return c.repoTracking.Query(ctx, cargoId)
}
