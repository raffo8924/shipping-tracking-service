package tracking

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/cross"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type trackingRepository struct {
	db *gorm.DB
}

func NewTrackingRepository(dbConn *gorm.DB) tracking.Repository {
	return &trackingRepository{
		db: dbConn,
	}
}

func (r *trackingRepository) CreateTrackingAndUpdateCargoStatus(ctx context.Context, request *tracking.CreateRequest) (*tracking.Tracking, error) {
	if request == nil {
		return nil, errors.New("nil request")
	}

	var created *tracking.Tracking

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cargoFound cross.CargoModel
		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(common.IdCondition+" AND "+common.ActiveCondition, request.CargoId).
			First(&cargoFound).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return tracking.ErrCargoNotFound
			}
			return err
		}

		model := &cross.CargoTrackingEventModel{}
		applyCreateRequest(model, request)
		model.FromStatusCode = cargoFound.StatusCode

		if err := tx.Create(model).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		res := tx.Model(&cross.CargoModel{}).
			Where(common.IdCondition+" AND "+common.ActiveCondition, request.CargoId).
			Updates(map[string]any{
				"status_code": request.ToStatusCode,
				"updated_at":  &now,
			})

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return tracking.ErrCargoNotFound
		}

		created = toDomain(model)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *trackingRepository) Query(ctx context.Context, cargoId uuid.UUID) (*tracking.ResponseList, error) {
	if cargoId == uuid.Nil {
		return nil, tracking.ErrCargoInvalid
	}

	var records []cross.CargoTrackingEventModel
	err := r.db.WithContext(ctx).
		Model(&cross.CargoTrackingEventModel{}).
		Where("cargo_id = ? AND "+common.ActiveCondition, cargoId).
		Order("created_at desc").
		Find(&records).Error
	if err != nil {
		return nil, err
	}

	items := make([]tracking.Tracking, 0, len(records))
	for i := range records {
		d := toDomain(&records[i])
		if d != nil {
			items = append(items, *d)
		}
	}

	return &tracking.ResponseList{
		Items: items,
	}, nil
}

func (r *trackingRepository) IsStatusTransitionAllowed(ctx context.Context, fromStatusCode, toStatusCode string, reasonCode *string) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&cross.CargoStatusTransitionModel{}).
		Where(`
			from_status_code = ?
			AND to_status_code = ?
			AND removed = false
			AND (reason_code IS NULL OR reason_code = ?)
		`, fromStatusCode, toStatusCode, reasonCode).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *trackingRepository) SaveEvent(ctx context.Context, event tracking.TrackingEvent) error {

	model := &cross.CargoEventModel{
		ID:            uuid.New(),
		CargoID:       event.CargoID,
		OldStatusCode: event.OldStatus,
		NewStatusCode: event.NewStatus,
		CreatedAt:     event.Timestamp,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}

	return nil
}

func applyCreateRequest(m *cross.CargoTrackingEventModel, r *tracking.CreateRequest) {
	m.ID = r.ID
	m.CargoID = r.CargoId
	m.ToStatusCode = r.ToStatusCode
	m.ReasonCode = r.ReasonCode
	m.Note = r.Note
}

func toDomain(m *cross.CargoTrackingEventModel) *tracking.Tracking {
	if m == nil {
		return nil
	}

	return &tracking.Tracking{
		ID:             m.ID,
		CargoId:        m.CargoID,
		FromStatusCode: m.FromStatusCode,
		ToStatusCode:   m.ToStatusCode,
		ReasonCode:     m.ReasonCode,
		Note:           m.Note,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}
