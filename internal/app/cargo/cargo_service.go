package cargo

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
)

type cargoService struct {
	RepoCargo  cargo.Repository
	RepoVessel vessel.Repository
	Publisher  tracking.Publisher
}

// NewCargoService constructor
func NewCargoService(r cargo.Repository, repoVessel vessel.Repository, publisher tracking.Publisher) Service {
	return &cargoService{RepoCargo: r, RepoVessel: repoVessel, Publisher: publisher}
}

// Create implements Service.
func (c *cargoService) Create(ctx context.Context, input cargo.CreateRequest) (*cargo.Cargo, error) {
	reference := strings.TrimSpace(input.Reference)
	if reference == "" {
		return nil, cargo.ErrCargoInvalidReference
	}

	if input.Description != nil && strings.TrimSpace(*input.Description) == "" {
		return nil, cargo.ErrCargoInvalidDescription
	}

	if input.VesselID == uuid.Nil {
		return nil, cargo.ErrCargoInvalidVesselId
	}

	vesselFound, err := c.RepoVessel.FindByID(ctx, input.VesselID)
	if err != nil {
		return nil, err
	}

	if vesselFound == nil {
		return nil, cargo.ErrCargoNotFoundVesselId
	}

	existing, err := c.RepoCargo.FindByReference(ctx, reference)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, cargo.ErrCargoReferenceExists
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	input.Reference = reference
	input.ID = id

	created, err := c.RepoCargo.CreateWithInitTracking(ctx, &input, common.InitStatusCode)
	if err != nil {
		return nil, err
	}

	evt := tracking.TrackingEvent{
		CargoID:   created.ID.String(),
		NewStatus: *created.StatusCode,
		Timestamp: created.CreatedAt.UTC().Format(time.RFC3339),
	}

	_ = c.Publisher.PublishTrackingEvent(ctx, evt)

	return created, nil

}

// Update implements Service.
func (c *cargoService) Update(ctx context.Context, id uuid.UUID, input cargo.UpdateRequest) (*cargo.Cargo, error) {
	reference := strings.TrimSpace(input.Reference)

	if reference == "" {
		return nil, cargo.ErrCargoInvalidReference
	}
	if input.Description != nil && strings.TrimSpace(*input.Description) == "" {
		return nil, cargo.ErrCargoInvalidDescription
	}
	if input.VesselID == uuid.Nil {
		return nil, cargo.ErrCargoInvalidVesselId
	}

	current, err := c.RepoCargo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, cargo.ErrCargoNotFound
	}

	if !strings.EqualFold(strings.TrimSpace(current.Reference), reference) {
		var existing *cargo.Cargo
		existing, err = c.RepoCargo.FindByReference(ctx, reference)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, cargo.ErrCargoReferenceExists
		}
	}

	if input.VesselID != current.VesselID {
		vesselFound, err := c.RepoVessel.FindByID(ctx, input.VesselID)
		if err != nil {
			return nil, err
		}
		if vesselFound == nil {
			return nil, cargo.ErrCargoNotFoundVesselId
		}
	}

	input.Reference = reference
	return c.RepoCargo.Update(ctx, id, &input)
}

// GetByID implements Service.
func (c *cargoService) GetByID(ctx context.Context, id uuid.UUID) (*cargo.Cargo, error) {
	model, err := c.RepoCargo.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	if model == nil {
		return nil, cargo.ErrCargoNotFound
	}
	return model, nil
}

// Find implements Service.
func (c *cargoService) Find(ctx context.Context, filter cargo.Filter) (*cargo.ResponseList, error) {
	return c.RepoCargo.Query(ctx, filter)
}

func (c *cargoService) Remove(ctx context.Context, id uuid.UUID) error {
	current, err := c.RepoCargo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if current == nil {
		return cargo.ErrCargoNotFound
	}

	if current.StatusCode != nil && *current.StatusCode != common.InitStatusCode {
		return cargo.ErrCargoStatusCodeMustBePending
	}

	return c.RepoCargo.Delete(ctx, id)
}
