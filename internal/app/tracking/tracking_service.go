package tracking

import (
	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type trackingService struct {
	repoTracking tracking.Repository
	repoCargo    cargo.Repository
}

// NewTrackingService constructor
func NewTrackingService(repoTracking tracking.Repository, repoCargo cargo.Repository) Service {
	return &trackingService{repoTracking: repoTracking, repoCargo: repoCargo}
}

func (c *trackingService) Create(input tracking.CreateRequest) (*tracking.Tracking, error) {
	if input.CargoId == uuid.Nil {
		return nil, tracking.ErrCargoInvalid
	}

	cargoFound, err := c.repoCargo.FindByID(input.CargoId)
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

	allowed, err := c.repoTracking.IsStatusTransitionAllowed(*cargoFound.StatusCode, input.ToStatusCode, input.ReasonCode)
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

	return c.repoTracking.CreateTrackingAndUpdateCargoStatus(&input)
}

// Find implements Service.
func (c *trackingService) Find(cargoId uuid.UUID) (*tracking.ResponseList, error) {

	cargoFound, err := c.repoCargo.FindByID(cargoId)
	if err != nil {
		return nil, err
	}
	if cargoFound == nil {
		return nil, tracking.ErrCargoNotFound
	}

	return c.repoTracking.Query(cargoId)
}
