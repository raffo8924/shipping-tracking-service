package cargo

import "github.com/google/uuid"

type Repository interface {
	Create(u *CreateRequest) (*Cargo, error)
	CreateWithInitTracking(req *CreateRequest, initStatusCode string) (*Cargo, error)
	Update(id uuid.UUID, u *UpdateRequest) (*Cargo, error)
	FindByID(id uuid.UUID) (*Cargo, error)
	Query(filter Filter) (*ResponseList, error)
	Delete(id uuid.UUID) error
	FindByReference(name string) (*Cargo, error)
}
