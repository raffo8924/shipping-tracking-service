package cargo

import (
	"strings"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
)

type cargoService struct {
	repoCargo  cargo.Repository
	repoVessel vessel.Repository
}

// NewCargoService constructor
func NewCargoService(r cargo.Repository, repoVessel vessel.Repository) Service {
	return &cargoService{repoCargo: r, repoVessel: repoVessel}
}

// Create implements Service.
func (c *cargoService) Create(input cargo.CreateRequest) (*cargo.Cargo, error) {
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

	vesselFound, err := c.repoVessel.FindByID(input.VesselID)
	if err != nil {
		return nil, err
	}

	if vesselFound == nil {
		return nil, cargo.ErrCargoNotFoundVesselId
	}

	existing, err := c.repoCargo.FindByReference(reference)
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
	return c.repoCargo.CreateWithInitTracking(&input, common.InitStatusCode)
}

// Update implements Service.
func (c *cargoService) Update(id uuid.UUID, input cargo.UpdateRequest) (*cargo.Cargo, error) {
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

	current, err := c.repoCargo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, cargo.ErrCargoNotFound
	}

	if !strings.EqualFold(strings.TrimSpace(current.Reference), reference) {
		var existing *cargo.Cargo
		existing, err = c.repoCargo.FindByReference(reference)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, cargo.ErrCargoReferenceExists
		}
	}

	if input.VesselID != current.VesselID {
		vesselFound, err := c.repoVessel.FindByID(input.VesselID)
		if err != nil {
			return nil, err
		}
		if vesselFound == nil {
			return nil, cargo.ErrCargoNotFoundVesselId
		}
	}

	input.Reference = reference
	return c.repoCargo.Update(id, &input)
}

// GetByID implements Service.
func (c *cargoService) GetByID(id uuid.UUID) (*cargo.Cargo, error) {
	model, err := c.repoCargo.FindByID(id)

	if err != nil {
		return nil, err
	}

	if model == nil {
		return nil, cargo.ErrCargoNotFound
	}
	return model, nil
}

// Find implements Service.
func (c *cargoService) Find(filter cargo.Filter) (*cargo.ResponseList, error) {
	return c.repoCargo.Query(filter)
}

func (c *cargoService) Remove(id uuid.UUID) error {
	current, err := c.repoCargo.FindByID(id)
	if err != nil {
		return err
	}
	if current == nil {
		return cargo.ErrCargoNotFound
	}

	if current.StatusCode != nil && *current.StatusCode != common.InitStatusCode {
		return cargo.ErrCargoStatusCodeMustBePending
	}

	return c.repoCargo.Delete(id)
}
