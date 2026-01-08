package tracking

import (
	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type Service interface {
	Create(input tracking.CreateRequest) (*tracking.Tracking, error)
	Find(cargoId uuid.UUID) (*tracking.ResponseList, error)
}
