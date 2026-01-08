package vessel

import (
	"strings"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
)

type vesselService struct {
	repo vessel.Repository
}

// NewVesselService constructor
func NewVesselService(r vessel.Repository) Service {
	return &vesselService{repo: r}
}

// Create implements Service.
func (c *vesselService) Create(input vessel.CreateRequest) (*vessel.Vessel, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, vessel.ErrInvalidName
	}

	if input.Capacity <= 0 {
		return nil, vessel.ErrInvalidCapacity
	}

	existing, err := c.repo.FindByName(name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, vessel.ErrNameAlreadyUsed
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	input.Name = name
	input.ID = id
	return c.repo.Create(&input)
}

// Update implements Service.
func (c *vesselService) Update(id uuid.UUID, input vessel.UpdateRequest) (*vessel.Vessel, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, vessel.ErrInvalidName
	}
	if input.Capacity <= 0 {
		return nil, vessel.ErrInvalidCapacity
	}

	current, err := c.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, vessel.ErrVesselNotFound
	}

	if !strings.EqualFold(strings.TrimSpace(current.Name), name) {
		existing, err := c.repo.FindByName(name)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, vessel.ErrNameAlreadyUsed
		}
	}

	input.Name = name
	return c.repo.Update(id, &input)
}

// GetByID implements Service.
func (c *vesselService) GetByID(id uuid.UUID) (*vessel.Vessel, error) {
	var model, err = c.repo.FindByID(id)

	if err != nil {
		return nil, err
	}

	if model == nil {
		return nil, vessel.ErrVesselNotFound
	}
	return model, nil
}

// Find implements Service.
func (c *vesselService) Find(filter vessel.Filter) (*vessel.ResponseList, error) {
	return c.repo.Query(filter)
}

func (c *vesselService) Remove(id uuid.UUID) error {
	current, err := c.repo.FindByID(id)
	if err != nil {
		return err
	}
	if current == nil {
		return vessel.ErrVesselNotFound
	}

	used, err := c.repo.IsUsedByCargos(id)
	if err != nil {
		return err
	}
	if used {
		return vessel.ErrVesselInUse
	}

	return c.repo.Delete(id)
}
