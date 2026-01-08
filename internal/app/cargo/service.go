package cargo

import (
	"github.com/google/uuid"
	cargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
)

type Service interface {
	Create(input cargo.CreateRequest) (*cargo.Cargo, error)
	Update(id uuid.UUID, input cargo.UpdateRequest) (*cargo.Cargo, error)
	GetByID(id uuid.UUID) (*cargo.Cargo, error)
	Find(filter cargo.Filter) (*cargo.ResponseList, error)
	Remove(id uuid.UUID) error
}
