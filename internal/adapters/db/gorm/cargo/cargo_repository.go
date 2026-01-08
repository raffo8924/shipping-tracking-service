package cargo

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/cross"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"gorm.io/gorm"
)

type cargoRepository struct {
	db *gorm.DB
}

func NewCargoRepository(dbConn *gorm.DB) cargo.Repository {
	return &cargoRepository{db: dbConn}
}

func (r *cargoRepository) Create(ctx context.Context, req *cargo.CreateRequest) (*cargo.Cargo, error) {
	model := &cross.CargoModel{}
	applyCreateRequest(model, req)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, err
	}
	return toDomain(model), nil
}

func (r *cargoRepository) CreateWithInitTracking(ctx context.Context, req *cargo.CreateRequest, initStatusCode string) (*cargo.Cargo, error) {
	model := &cross.CargoModel{}
	applyCreateRequest(model, req)

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(model).Error; err != nil {
			return err
		}

		now := time.Now().UTC()

		evtID, err := uuid.NewV7()
		if err != nil {
			return err
		}

		evt := &cross.CargoTrackingEventModel{
			ID:           evtID,
			CargoID:      model.ID,
			ToStatusCode: initStatusCode,
			CreatedAt:    now,
		}

		if err := tx.Create(evt).Error; err != nil {
			return err
		}

		res := tx.Model(&cross.CargoModel{}).
			Where("id = ? AND removed = false", model.ID).
			Updates(map[string]any{
				"status_code": initStatusCode,
				"updated_at":  &now,
			})

		if res.Error != nil {
			return res.Error
		}

		if res.RowsAffected == 0 {
			return errors.New("cargo not found after create")
		}

		model.StatusCode = &initStatusCode
		model.UpdatedAt = &now

		return nil
	})

	if err != nil {
		return nil, err
	}

	return toDomain(model), nil
}

func (r *cargoRepository) Update(ctx context.Context, id uuid.UUID, req *cargo.UpdateRequest) (*cargo.Cargo, error) {
	var model cross.CargoModel
	if err := r.db.WithContext(ctx).
		Where(common.IdCondition+" AND "+common.ActiveCondition, id).
		First(&model).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	applyUpdateRequest(&model, req)

	now := time.Now()
	model.UpdatedAt = &now

	if err := r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return nil, err
	}

	return toDomain(&model), nil
}

func (r *cargoRepository) FindByID(ctx context.Context, id uuid.UUID) (*cargo.Cargo, error) {
	var model cross.CargoModel
	if err := r.db.WithContext(ctx).
		Where(common.IdCondition+" AND "+common.ActiveCondition, id).
		First(&model).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return toDomain(&model), nil
}

func (r *cargoRepository) FindByReference(ctx context.Context, reference string) (*cargo.Cargo, error) {
	ref := strings.TrimSpace(reference)
	if ref == "" {
		return nil, nil
	}

	var model cross.CargoModel
	if err := r.db.WithContext(ctx).
		Where(common.ActiveCondition+" AND lower(reference) = lower(?)", ref).
		First(&model).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(&model), nil
}

func (r *cargoRepository) Query(ctx context.Context, filter cargo.Filter) (*cargo.ResponseList, error) {
	query := r.db.WithContext(ctx).
		Model(&cross.CargoModel{}).
		Where(common.ActiveCondition)

	if filter.ID != nil {
		query = query.Where(common.IdCondition, *filter.ID)
	}

	if filter.Reference != nil && strings.TrimSpace(*filter.Reference) != "" {
		query = query.Where("lower(reference) like lower(?)", "%"+strings.TrimSpace(*filter.Reference)+"%")
	}

	if filter.VesselID != nil && *filter.VesselID != uuid.Nil {
		query = query.Where("vessel_id = ?", *filter.VesselID)
	}

	if filter.StatusCode != nil && strings.TrimSpace(*filter.StatusCode) != "" {
		query = query.Where("status_code = ?", strings.TrimSpace(*filter.StatusCode))
	}

	allowedSortFields := map[string]string{
		"reference":   "reference",
		"description": "description",
		"vesselId":    "vessel_id",
		"statusCode":  "status_code",
		"createdAt":   "created_at",
	}

	order := common.BuildOrderClause(filter.Sort, allowedSortFields, "created_at desc")
	query = query.Order(order)

	pagination := common.BuildPagination(filter.Page, filter.Limit)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []cross.CargoModel
	if err := query.Limit(pagination.Limit).Offset(pagination.Offset).Find(&records).Error; err != nil {
		return nil, err
	}

	items := make([]cargo.Cargo, 0, len(records))
	for i := range records {
		item := toDomain(&records[i])
		if item != nil {
			items = append(items, *item)
		}
	}

	hasNext, hasPrev := common.BuildPageInfo(pagination.Page, pagination.Limit, int(total))

	return &cargo.ResponseList{
		Items: items,
		GenericResponseList: common.GenericResponseList{
			Page:            pagination.Page,
			Total:           total,
			HasNextPage:     hasNext,
			HasPreviousPage: hasPrev,
		},
	}, nil
}

func (r *cargoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	res := r.db.WithContext(ctx).
		Model(&cross.CargoModel{}).
		Where(common.IdCondition+" AND "+common.ActiveCondition, id).
		Updates(map[string]any{
			"removed":    true,
			"remove_at":  &now,
			"updated_at": &now,
		})
	return res.Error
}

func toDomain(model *cross.CargoModel) *cargo.Cargo {
	if model == nil {
		return nil
	}
	return &cargo.Cargo{
		ID:          model.ID,
		Reference:   model.Reference,
		Description: model.Description,
		VesselID:    model.VesselID,
		StatusCode:  model.StatusCode,
		CreatedAt:   model.CreatedAt,
		CreatedBy:   model.CreatedBy,
		UpdatedAt:   model.UpdatedAt,
		UpdatedBy:   model.UpdatedBy,
	}
}

func applyCreateRequest(model *cross.CargoModel, req *cargo.CreateRequest) {
	model.ID = req.ID
	applyRequest(model, &req.Request)
}

func applyUpdateRequest(model *cross.CargoModel, req *cargo.UpdateRequest) {
	applyRequest(model, &req.Request)
}

func applyRequest(model *cross.CargoModel, req *cargo.Request) {
	model.Reference = req.Reference
	model.Description = req.Description
	model.VesselID = req.VesselID
}
