package vessel

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	"gorm.io/gorm"
)

type vesselRepository struct {
	db *gorm.DB
}

func NewVesselRepository(dbConn *gorm.DB) vessel.Repository {
	return &vesselRepository{db: dbConn}
}

func (r *vesselRepository) Create(ctx context.Context, req *vessel.CreateRequest) (*vessel.Vessel, error) {
	model := &VesselModel{}
	applyCreateRequest(model, req)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, err
	}
	return toDomain(model), nil
}

func (r *vesselRepository) Update(ctx context.Context, id uuid.UUID, req *vessel.UpdateRequest) (*vessel.Vessel, error) {
	var model VesselModel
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

func (r *vesselRepository) FindByID(ctx context.Context, id uuid.UUID) (*vessel.Vessel, error) {
	var model VesselModel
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

func (r *vesselRepository) FindByName(ctx context.Context, name string) (*vessel.Vessel, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		return nil, nil
	}

	var model VesselModel
	if err := r.db.WithContext(ctx).
		Where(common.ActiveCondition+" AND lower(name) = lower(?)", n).
		First(&model).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(&model), nil
}

func (r *vesselRepository) Query(ctx context.Context, filter vessel.Filter) (*vessel.ResponseList, error) {
	query := r.db.WithContext(ctx).
		Model(&VesselModel{}).
		Where(common.ActiveCondition)

	if filter.ID != nil {
		query = query.Where(common.IdCondition, *filter.ID)
	}
	if filter.Name != nil && strings.TrimSpace(*filter.Name) != "" {
		query = query.Where("lower(name) like lower(?)", "%"+strings.TrimSpace(*filter.Name)+"%")
	}

	allowedSortFields := map[string]string{
		"name":      "name",
		"createdAt": "created_at",
		"capacity":  "capacity",
	}

	order := common.BuildOrderClause(filter.Sort, allowedSortFields, "created_at desc")
	query = query.Order(order)

	pagination := common.BuildPagination(filter.Page, filter.Limit)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []VesselModel
	if err := query.Limit(pagination.Limit).Offset(pagination.Offset).Find(&records).Error; err != nil {
		return nil, err
	}

	items := make([]vessel.Vessel, 0, len(records))
	for i := range records {
		item := toDomain(&records[i])
		if item != nil {
			items = append(items, *item)
		}
	}

	hasNext, hasPrev := common.BuildPageInfo(pagination.Page, pagination.Limit, int(total))

	return &vessel.ResponseList{
		Items: items,
		GenericResponseList: common.GenericResponseList{
			Page:            pagination.Page,
			Total:           total,
			HasNextPage:     hasNext,
			HasPreviousPage: hasPrev,
		},
	}, nil
}

func (r *vesselRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	res := r.db.WithContext(ctx).
		Model(&VesselModel{}).
		Where(common.IdCondition+" AND "+common.ActiveCondition, id).
		Updates(map[string]any{
			"removed":    true,
			"remove_at":  &now,
			"updated_at": &now,
		})
	return res.Error
}

func (r *vesselRepository) IsUsedByCargos(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Table("cargo").
		Where("vessel_id = ? AND "+common.ActiveCondition, id).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func toDomain(model *VesselModel) *vessel.Vessel {
	if model == nil {
		return nil
	}
	return &vessel.Vessel{
		ID:         model.ID,
		Name:       model.Name,
		Capacity:   model.Capacity,
		CurrentLat: model.CurrentLat,
		CurrentLng: model.CurrentLng,
		CreatedAt:  model.CreatedAt,
		CreatedBy:  model.CreatedBy,
		UpdatedAt:  model.UpdatedAt,
		UpdatedBy:  model.UpdatedBy,
	}
}

func applyCreateRequest(model *VesselModel, req *vessel.CreateRequest) {
	model.ID = req.ID
	applyRequest(model, &req.Request)
}

func applyUpdateRequest(model *VesselModel, req *vessel.UpdateRequest) {
	applyRequest(model, &req.Request)
}

func applyRequest(model *VesselModel, req *vessel.Request) {
	model.Name = req.Name
	model.Capacity = req.Capacity
	model.CurrentLat = req.CurrentLat
	model.CurrentLng = req.CurrentLng
}
