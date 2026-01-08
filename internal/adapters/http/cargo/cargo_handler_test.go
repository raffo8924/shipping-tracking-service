package cargo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	httpadapter "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/cargo"
	domaincargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	domaincommon "github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	cargomocks "github.com/raffo8924/shipping-tracking-service/internal/mocks/app/cargo"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestCargoHandler_CreateCargo_BodyNil_Returns400(t *testing.T) {
	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	resp, err := h.CreateCargo(context.Background(), api.CreateCargoRequestObject{Body: nil})
	require.NoError(t, err)

	r, ok := resp.(api.CreateCargo400JSONResponse)
	require.True(t, ok)
	require.Equal(t, "BAD_REQUEST", r.Code)
}

func TestCargoHandler_CreateCargo_Success_Returns201(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()
	vesselID := uuid.New()
	now := time.Now()

	desc := "Package"

	svc.
		EXPECT().
		Create(ctx, domaincargo.CreateRequest{
			Request: domaincargo.Request{
				Reference:   "REF-001",
				Description: &desc,
				VesselID:    vesselID,
			},
		}).
		Return(&domaincargo.Cargo{
			ID:          id,
			Reference:   "REF-001",
			Description: &desc,
			VesselID:    vesselID,
			CreatedAt:   now,
		}, nil).
		Once()

	body := api.CargoRequest{
		Reference:   "  REF-001  ",
		Description: &desc,
		VesselId:    vesselID,
	}

	resp, err := h.CreateCargo(context.Background(), api.CreateCargoRequestObject{Body: &body})
	require.NoError(t, err)

	r, ok := resp.(api.CreateCargo201JSONResponse)
	require.True(t, ok)
	require.Equal(t, id, r.Id)
	require.Equal(t, "REF-001", r.Reference)
	require.Equal(t, vesselID, r.VesselId)
}

func TestCargoHandler_CreateCargo_DomainValidation_Returns400(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	svc.
		EXPECT().
		Create(ctx, domaincargo.CreateRequest{
			Request: domaincargo.Request{
				Reference:   "",
				Description: nil,
				VesselID:    uuid.Nil,
			},
		}).
		Return((*domaincargo.Cargo)(nil), domaincargo.ErrCargoInvalidReference).
		Once()

	body := api.CargoRequest{
		Reference: "   ",
		VesselId:  uuid.Nil,
	}

	resp, err := h.CreateCargo(context.Background(), api.CreateCargoRequestObject{Body: &body})
	require.NoError(t, err)

	r, ok := resp.(api.CreateCargo400JSONResponse)
	require.True(t, ok)
	require.NotEmpty(t, r.Code)
}

func TestCargoHandler_GetCargo_NotFound_Returns404(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		GetByID(ctx, id).
		Return((*domaincargo.Cargo)(nil), domaincargo.ErrCargoNotFound).
		Once()

	resp, err := h.GetCargo(context.Background(), api.GetCargoRequestObject{CargoId: id})
	require.NoError(t, err)

	r, ok := resp.(api.GetCargo404JSONResponse)
	require.True(t, ok)
	require.NotEmpty(t, r.Code)
}

func TestCargoHandler_GetCargo_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()
	vesselID := uuid.New()
	now := time.Now()
	desc := "Documents"

	svc.
		EXPECT().
		GetByID(ctx, id).
		Return(&domaincargo.Cargo{
			ID:          id,
			Reference:   "REF-ABC",
			Description: &desc,
			VesselID:    vesselID,
			CreatedAt:   now,
		}, nil).
		Once()

	resp, err := h.GetCargo(context.Background(), api.GetCargoRequestObject{CargoId: id})
	require.NoError(t, err)

	r, ok := resp.(api.GetCargo200JSONResponse)
	require.True(t, ok)
	require.Equal(t, id, r.Id)
	require.Equal(t, "REF-ABC", r.Reference)
	require.Equal(t, vesselID, r.VesselId)
}

func TestCargoHandler_UpdateCargo_BodyNil_Returns400(t *testing.T) {
	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	resp, err := h.UpdateCargo(context.Background(), api.UpdateCargoRequestObject{Body: nil})
	require.NoError(t, err)

	_, ok := resp.(api.UpdateCargo400JSONResponse)
	require.True(t, ok)
}

func TestCargoHandler_UpdateCargo_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()
	vesselID := uuid.New()
	now := time.Now()
	desc := "Updated desc"

	svc.
		EXPECT().
		Update(ctx, id, domaincargo.UpdateRequest{
			Request: domaincargo.Request{
				Reference:   "REF-999",
				Description: &desc,
				VesselID:    vesselID,
			},
		}).
		Return(&domaincargo.Cargo{
			ID:          id,
			Reference:   "REF-999",
			Description: &desc,
			VesselID:    vesselID,
			CreatedAt:   now,
		}, nil).
		Once()

	body := api.CargoRequest{
		Reference:   "  REF-999 ",
		Description: &desc,
		VesselId:    vesselID,
	}

	resp, err := h.UpdateCargo(context.Background(), api.UpdateCargoRequestObject{
		CargoId: id,
		Body:    &body,
	})
	require.NoError(t, err)

	r, ok := resp.(api.UpdateCargo200JSONResponse)
	require.True(t, ok)
	require.Equal(t, "REF-999", r.Reference)
}

func TestCargoHandler_DeleteCargo_NotFound_Returns404(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(domaincargo.ErrCargoNotFound).
		Once()

	resp, err := h.DeleteCargo(context.Background(), api.DeleteCargoRequestObject{CargoId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteCargo404JSONResponse)
	require.True(t, ok)
}

func TestCargoHandler_DeleteCargo_Conflict_Returns409(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(domaincargo.ErrCargoStatusCodeMustBePending).
		Once()

	resp, err := h.DeleteCargo(context.Background(), api.DeleteCargoRequestObject{CargoId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteCargo409JSONResponse)
	require.True(t, ok)
}

func TestCargoHandler_DeleteCargo_Success_Returns204(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(nil).
		Once()

	resp, err := h.DeleteCargo(context.Background(), api.DeleteCargoRequestObject{CargoId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteCargo204Response)
	require.True(t, ok)
}

func TestCargoHandler_GetCargos_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	page := 1
	limit := 20
	sort := "createdAt|desc"
	reference := "REF"
	id := uuid.New()
	vesselID := uuid.New()

	result := &domaincargo.ResponseList{
		Items: []domaincargo.Cargo{
			{ID: uuid.New(), Reference: "REF-001", VesselID: vesselID, CreatedAt: time.Now()},
		},
		GenericResponseList: domaincommon.GenericResponseList{
			Page:            1,
			Total:           1,
			HasNextPage:     false,
			HasPreviousPage: false,
		},
	}

	svc.
		EXPECT().
		Find(ctx, domaincargo.Filter{
			Page:      &page,
			Limit:     &limit,
			Sort:      &sort,
			Reference: &reference,
			ID:        &id,
			VesselID:  &vesselID,
		}).
		Return(result, nil).
		Once()

	resp, err := h.GetCargos(context.Background(), api.GetCargosRequestObject{
		Params: api.GetCargosParams{
			Page:      &page,
			Limit:     &limit,
			Sort:      &sort,
			Reference: &reference,
			Id:        &id,
			VesselId:  &vesselID,
		},
	})
	require.NoError(t, err)

	r, ok := resp.(api.GetCargos200JSONResponse)
	require.True(t, ok)
	require.Equal(t, int64(1), r.Total)
	require.Len(t, r.Items, 1)
}

func TestCargoHandler_GetCargos_Error_Returns500(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := cargomocks.NewMockService(t)
	h := httpadapter.NewCargoHandler(svc, log)

	svc.
		EXPECT().
		Find(ctx, domaincargo.Filter{}).
		Return((*domaincargo.ResponseList)(nil), errors.New("Umbrella")).
		Once()

	resp, err := h.GetCargos(context.Background(), api.GetCargosRequestObject{
		Params: api.GetCargosParams{},
	})
	require.NoError(t, err)

	_, ok := resp.(api.GetCargos500JSONResponse)
	require.True(t, ok)
}
