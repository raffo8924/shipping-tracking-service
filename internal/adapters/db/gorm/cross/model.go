package cross

import (
	"time"

	"github.com/google/uuid"
)

type CargoModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Reference   string    `gorm:"type:text;not null"`
	Description *string   `gorm:"type:text"`
	VesselID    uuid.UUID `gorm:"type:uuid;not null"`
	StatusCode  *string   `gorm:"type:text"`

	CreatedAt time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamptz;autoUpdateTime"`
	RemoveAt  *time.Time `gorm:"type:timestamptz"`

	CreatedBy *string `gorm:"type:varchar(255)"`
	UpdatedBy *string `gorm:"type:varchar(255)"`
	RemovedBy *string `gorm:"type:varchar(255)"`

	Removed bool `gorm:"not null;default:false"`
}

func (CargoModel) TableName() string {
	return "cargo"
}

type CargoStatusTransitionModel struct {
	FromStatusCode string  `gorm:"type:text;not null"`
	ToStatusCode   string  `gorm:"type:text;not null"`
	ReasonCode     *string `gorm:"type:text"`

	CreatedAt time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamptz;autoUpdateTime"`
	RemoveAt  *time.Time `gorm:"type:timestamptz"`

	CreatedBy *string `gorm:"type:varchar(255)"`
	UpdatedBy *string `gorm:"type:varchar(255)"`
	RemovedBy *string `gorm:"type:varchar(255)"`

	Removed bool `gorm:"not null;default:false"`
}

func (CargoStatusTransitionModel) TableName() string {
	return "cargo_status_transition"
}

type CargoTrackingEventModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	CargoID uuid.UUID `gorm:"type:uuid;not null"`

	FromStatusCode *string `gorm:"type:text"`
	ToStatusCode   string  `gorm:"type:text;not null"`
	ReasonCode     *string `gorm:"type:text"`

	Note *string `gorm:"type:text"`

	CreatedAt time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamptz;autoUpdateTime"`
	RemoveAt  *time.Time `gorm:"type:timestamptz"`

	CreatedBy *string `gorm:"type:varchar(255)"`
	UpdatedBy *string `gorm:"type:varchar(255)"`
	RemovedBy *string `gorm:"type:varchar(255)"`

	Removed bool `gorm:"not null;default:false"`
}

func (CargoTrackingEventModel) TableName() string {
	return "cargo_tracking_event"
}

type CargoEventModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	CargoID uuid.UUID `gorm:"type:uuid;not null"`

	OldStatusCode *string `gorm:"type:text"`
	NewStatusCode string  `gorm:"type:text;not null"`

	CreatedAt time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamptz;autoUpdateTime"`
	RemoveAt  *time.Time `gorm:"type:timestamptz"`

	CreatedBy *string `gorm:"type:varchar(255)"`
	UpdatedBy *string `gorm:"type:varchar(255)"`
	RemovedBy *string `gorm:"type:varchar(255)"`

	Removed bool `gorm:"not null;default:false"`
}

func (CargoEventModel) TableName() string {
	return "cargo_events"
}
