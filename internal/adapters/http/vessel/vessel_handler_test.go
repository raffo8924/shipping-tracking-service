package vessel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	httpadapter "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/vessel"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	domaincommon "github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	domainvessel "github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	vesselmocks "github.com/raffo8924/shipping-tracking-service/internal/mocks/app/vessel"
)

func TestVesselHandler_CreateVessel_BodyNil_Returns400(t *testing.T) {
	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	resp, err := h.CreateVessel(context.Background(), api.CreateVesselRequestObject{Body: nil})
	require.NoError(t, err)

	r, ok := resp.(api.CreateVessel400JSONResponse)
	require.True(t, ok)
	require.Equal(t, "BAD_REQUEST", r.Code)
}

func TestVesselHandler_CreateVessel_Success_Returns201(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()
	now := time.Now()

	svc.
		EXPECT().
		Create(ctx, domainvessel.CreateRequest{
			Request: domainvessel.Request{
				Name:     "Madrigal",
				Capacity: 100,
			},
		}).
		Return(&domainvessel.Vessel{
			ID:        id,
			Name:      "Madrigal",
			Capacity:  100,
			CreatedAt: now,
		}, nil).
		Once()

	body := api.VesselRequest{
		Name:     "  Madrigal  ", // valida TrimSpace
		Capacity: 100,
	}

	resp, err := h.CreateVessel(context.Background(), api.CreateVesselRequestObject{Body: &body})
	require.NoError(t, err)

	r, ok := resp.(api.CreateVessel201JSONResponse)
	require.True(t, ok)
	require.Equal(t, id, r.Id)
	require.Equal(t, "Madrigal", r.Name)
	require.Equal(t, 100, r.Capacity)
}

func TestVesselHandler_CreateVessel_DomainValidation_Returns400(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	svc.
		EXPECT().
		Create(ctx, domainvessel.CreateRequest{
			Request: domainvessel.Request{
				Name:     "",
				Capacity: 10,
			},
		}).
		Return((*domainvessel.Vessel)(nil), domainvessel.ErrInvalidName).
		Once()

	body := api.VesselRequest{Name: "   ", Capacity: 10}

	resp, err := h.CreateVessel(context.Background(), api.CreateVesselRequestObject{Body: &body})
	require.NoError(t, err)

	r, ok := resp.(api.CreateVessel400JSONResponse)
	require.True(t, ok)
	require.Equal(t, "VESSEL_INVALID_NAME", r.Code)
}

func TestVesselHandler_GetVessel_NotFound_Returns404(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		GetByID(ctx, id).
		Return((*domainvessel.Vessel)(nil), domainvessel.ErrVesselNotFound).
		Once()

	resp, err := h.GetVessel(context.Background(), api.GetVesselRequestObject{VesselId: id})
	require.NoError(t, err)

	r, ok := resp.(api.GetVessel404JSONResponse)
	require.True(t, ok)
	require.Equal(t, "VESSEL_NOT_FOUND", r.Code)
}

func TestVesselHandler_GetVessel_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()
	now := time.Now()

	svc.
		EXPECT().
		GetByID(ctx, id).
		Return(&domainvessel.Vessel{
			ID:        id,
			Name:      "Madrigal",
			Capacity:  10,
			CreatedAt: now,
		}, nil).
		Once()

	resp, err := h.GetVessel(context.Background(), api.GetVesselRequestObject{VesselId: id})
	require.NoError(t, err)

	r, ok := resp.(api.GetVessel200JSONResponse)
	require.True(t, ok)
	require.Equal(t, id, r.Id)
	require.Equal(t, "Madrigal", r.Name)
	require.Equal(t, 10, r.Capacity)
}

func TestVesselHandler_UpdateVessel_BodyNil_Returns400(t *testing.T) {
	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	resp, err := h.UpdateVessel(context.Background(), api.UpdateVesselRequestObject{Body: nil})
	require.NoError(t, err)

	_, ok := resp.(api.UpdateVessel400JSONResponse)
	require.True(t, ok)
}

func TestVesselHandler_UpdateVessel_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()
	now := time.Now()

	svc.
		EXPECT().
		Update(ctx, id, domainvessel.UpdateRequest{
			Request: domainvessel.Request{
				Name:     "Madrigal",
				Capacity: 200,
			},
		}).
		Return(&domainvessel.Vessel{
			ID:        id,
			Name:      "Madrigal",
			Capacity:  200,
			CreatedAt: now,
		}, nil).
		Once()

	body := api.VesselRequest{Name: "  Madrigal ", Capacity: 200}

	resp, err := h.UpdateVessel(context.Background(), api.UpdateVesselRequestObject{
		VesselId: id,
		Body:     &body,
	})
	require.NoError(t, err)

	r, ok := resp.(api.UpdateVessel200JSONResponse)
	require.True(t, ok)
	require.Equal(t, 200, r.Capacity)
}

func TestVesselHandler_DeleteVessel_NotFound_Returns404(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(domainvessel.ErrVesselNotFound).
		Once()

	resp, err := h.DeleteVessel(context.Background(), api.DeleteVesselRequestObject{VesselId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteVessel404JSONResponse)
	require.True(t, ok)
}

func TestVesselHandler_DeleteVessel_InUse_Returns409(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(domainvessel.ErrVesselInUse).
		Once()

	resp, err := h.DeleteVessel(context.Background(), api.DeleteVesselRequestObject{VesselId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteVessel409JSONResponse)
	require.True(t, ok)
}

func TestVesselHandler_DeleteVessel_Success_Returns204(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	id := uuid.New()

	svc.
		EXPECT().
		Remove(ctx, id).
		Return(nil).
		Once()

	resp, err := h.DeleteVessel(context.Background(), api.DeleteVesselRequestObject{VesselId: id})
	require.NoError(t, err)

	_, ok := resp.(api.DeleteVessel204Response)
	require.True(t, ok)
}

func TestVesselHandler_GetVessels_Success_Returns200(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	page := 1
	limit := 20
	sort := "name|asc"
	name := "ever"
	id := uuid.New()

	result := &domainvessel.ResponseList{
		Items: []domainvessel.Vessel{
			{ID: uuid.New(), Name: "Madrigal", Capacity: 10, CreatedAt: time.Now()},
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
		Find(ctx, domainvessel.Filter{
			Page:  &page,
			Limit: &limit,
			Sort:  &sort,
			Name:  &name,
			ID:    &id,
		}).
		Return(result, nil).
		Once()

	resp, err := h.GetVessels(context.Background(), api.GetVesselsRequestObject{
		Params: api.GetVesselsParams{
			Page:  &page,
			Limit: &limit,
			Sort:  &sort,
			Name:  &name,
			Id:    &id,
		},
	})
	require.NoError(t, err)

	r, ok := resp.(api.GetVessels200JSONResponse)
	require.True(t, ok)
	require.Equal(t, int64(1), r.Total)
	require.Len(t, r.Items, 1)
}

func TestVesselHandler_GetVessels_Error_Returns500(t *testing.T) {

	var ctx = context.Background()

	log := zerolog.Nop()
	svc := vesselmocks.NewMockService(t)
	h := httpadapter.NewVesselHandler(svc, log)

	svc.
		EXPECT().
		Find(ctx, domainvessel.Filter{}).
		Return((*domainvessel.ResponseList)(nil), errors.New("Umbrella")).
		Once()

	resp, err := h.GetVessels(context.Background(), api.GetVesselsRequestObject{
		Params: api.GetVesselsParams{},
	})
	require.NoError(t, err)

	_, ok := resp.(api.GetVessels500JSONResponse)
	require.True(t, ok)
}
