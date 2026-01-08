package cargo

import (
	"context"

	"github.com/google/uuid"
	cargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
)

type Service interface {
	Create(ctx context.Context, input cargo.CreateRequest) (*cargo.Cargo, error)
	Update(ctx context.Context, id uuid.UUID, input cargo.UpdateRequest) (*cargo.Cargo, error)
	GetByID(ctx context.Context, id uuid.UUID) (*cargo.Cargo, error)
	Find(ctx context.Context, filter cargo.Filter) (*cargo.ResponseList, error)
	Remove(ctx context.Context, id uuid.UUID) error
}
