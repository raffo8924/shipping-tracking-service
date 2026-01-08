package vessel

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, u *CreateRequest) (*Vessel, error)
	Update(ctx context.Context, id uuid.UUID, u *UpdateRequest) (*Vessel, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Vessel, error)
	FindByName(ctx context.Context, name string) (*Vessel, error)
	Query(ctx context.Context, filter Filter) (*ResponseList, error)
	Delete(ctx context.Context, id uuid.UUID) error
	IsUsedByCargos(ctx context.Context, id uuid.UUID) (bool, error)
}
