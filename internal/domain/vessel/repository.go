package vessel

import "github.com/google/uuid"

type Repository interface {
	Create(u *CreateRequest) (*Vessel, error)
	Update(id uuid.UUID, u *UpdateRequest) (*Vessel, error)
	FindByID(id uuid.UUID) (*Vessel, error)
	FindByName(name string) (*Vessel, error)
	Query(filter Filter) (*ResponseList, error)
	Delete(id uuid.UUID) error
	IsUsedByCargos(id uuid.UUID) (bool, error)
}
