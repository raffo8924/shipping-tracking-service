package cargo

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, u *CreateRequest) (*Cargo, error)
	CreateWithInitTracking(ctx context.Context, req *CreateRequest, initStatusCode string) (*Cargo, error)
	Update(ctx context.Context, id uuid.UUID, u *UpdateRequest) (*Cargo, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Cargo, error)
	Query(ctx context.Context, filter Filter) (*ResponseList, error)
	Delete(ctx context.Context, id uuid.UUID) error
	FindByReference(ctx context.Context, name string) (*Cargo, error)
}
