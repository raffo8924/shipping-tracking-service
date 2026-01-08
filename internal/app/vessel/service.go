package vessel

import (
	"github.com/google/uuid"
	vessel2 "github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
)

type Service interface {
	Create(input vessel2.CreateRequest) (*vessel2.Vessel, error)
	Update(id uuid.UUID, input vessel2.UpdateRequest) (*vessel2.Vessel, error)
	GetByID(id uuid.UUID) (*vessel2.Vessel, error)
	Find(filter vessel2.Filter) (*vessel2.ResponseList, error)
	Remove(id uuid.UUID) error
}
