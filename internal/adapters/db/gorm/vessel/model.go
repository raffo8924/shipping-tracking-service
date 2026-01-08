package vessel

import (
	"time"

	"github.com/google/uuid"
)

type VesselModel struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name       string    `gorm:"type:text;not null"`
	Capacity   int       `gorm:"not null"`
	CurrentLat *float32  `gorm:"type:numeric(9,6)"`
	CurrentLng *float32  `gorm:"type:numeric(9,6)"`

	CreatedAt time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamptz;autoUpdateTime"`
	RemoveAt  *time.Time `gorm:"type:timestamptz"`

	CreatedBy *string `gorm:"type:varchar(255)"`
	UpdatedBy *string `gorm:"type:varchar(255)"`
	RemovedBy *string `gorm:"type:varchar(255)"`

	Removed bool `gorm:"not null;default:false"`
}

func (VesselModel) TableName() string {
	return "vessel"
}
