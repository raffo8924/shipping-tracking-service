package vessel

import (
	"context"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
)

type Service interface {
	Create(ctx context.Context, input vessel.CreateRequest) (*vessel.Vessel, error)
	Update(ctx context.Context, id uuid.UUID, input vessel.UpdateRequest) (*vessel.Vessel, error)
	GetByID(ctx context.Context, id uuid.UUID) (*vessel.Vessel, error)
	Find(ctx context.Context, filter vessel.Filter) (*vessel.ResponseList, error)
	Remove(ctx context.Context, id uuid.UUID) error
}
