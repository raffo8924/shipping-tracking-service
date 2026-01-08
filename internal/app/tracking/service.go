package tracking

import (
	"context"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type Service interface {
	Create(ctx context.Context, input tracking.CreateRequest) (*tracking.Tracking, error)
	Find(ctx context.Context, cargoId uuid.UUID) (*tracking.ResponseList, error)
}
