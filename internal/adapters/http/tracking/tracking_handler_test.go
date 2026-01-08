package tracking

import (
	"context"
	"testing"

	"github.com/google/uuid"
	domainTracking "github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	mockAppTracking "github.com/raffo8924/shipping-tracking-service/internal/mocks/app/tracking"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestChangeCargoStatus_BodyNil_Returns400(t *testing.T) {
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    nil,
	})
	require.NoError(t, err)

	r400, ok := resp.(api.ChangeCargoStatus400JSONResponse)
	require.True(t, ok)
	require.Equal(t, "BAD_REQUEST", r400.Code)
	require.NotEmpty(t, r400.Message)

	svc.AssertExpectations(t)
}

func TestChangeCargoStatus_ServiceSuccess_Returns201(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	to := "IN_TRANSIT"
	reason := (*string)(nil)
	note := (*string)(nil)

	expectedCreated := &domainTracking.Tracking{
		ID:             uuid.New(),
		CargoId:        cargoID,
		FromStatusCode: strptr("PENDING"),
		ToStatusCode:   to,
		ReasonCode:     reason,
		Note:           note,
	}

	svc.On("Create", ctx, mock.MatchedBy(func(req domainTracking.CreateRequest) bool {
		return req.CargoId == cargoID &&
			req.ToStatusCode == to &&
			req.ReasonCode == nil &&
			req.Note == nil
	})).Return(expectedCreated, nil).Once()

	body := api.ChangeCargoStatusJSONRequestBody{
		ToStatusCode: to,
		ReasonCode:   reason,
		Note:         note,
	}

	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    &body,
	})
	require.NoError(t, err)

	_, ok := resp.(api.ChangeCargoStatus201JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

func TestChangeCargoStatus_ServiceBadRequest_Returns400(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	to := "IN_TRANSIT"

	svc.On("Create", ctx, mock.Anything).Return((*domainTracking.Tracking)(nil), domainTracking.ErrCargoInvalid).Once()

	body := api.ChangeCargoStatusJSONRequestBody{ToStatusCode: to}
	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    &body,
	})
	require.NoError(t, err)

	r400, ok := resp.(api.ChangeCargoStatus400JSONResponse)
	require.True(t, ok)
	require.NotEmpty(t, r400.Code)

	svc.AssertExpectations(t)
}

func TestChangeCargoStatus_ServiceNotFound_Returns404(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	to := "IN_TRANSIT"

	svc.On("Create", ctx, mock.Anything).Return((*domainTracking.Tracking)(nil), domainTracking.ErrCargoNotFound).Once()

	body := api.ChangeCargoStatusJSONRequestBody{ToStatusCode: to}
	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    &body,
	})
	require.NoError(t, err)

	_, ok := resp.(api.ChangeCargoStatus404JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

func TestChangeCargoStatus_ServiceConflict_Returns409(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	to := "DELIVERED"

	svc.On("Create", ctx, mock.Anything).Return((*domainTracking.Tracking)(nil), domainTracking.ErrTrackingInvalidStatusTransition).Once()

	body := api.ChangeCargoStatusJSONRequestBody{ToStatusCode: to}
	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    &body,
	})
	require.NoError(t, err)

	_, ok := resp.(api.ChangeCargoStatus409JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

func TestChangeCargoStatus_ServiceInternal_Returns500(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	to := "IN_TRANSIT"

	svc.On("Create", ctx, mock.Anything).Return((*domainTracking.Tracking)(nil), assertErr("boom")).Once()

	body := api.ChangeCargoStatusJSONRequestBody{ToStatusCode: to}
	resp, err := h.ChangeCargoStatus(context.Background(), api.ChangeCargoStatusRequestObject{
		CargoId: cargoID,
		Body:    &body,
	})
	require.NoError(t, err)

	_, ok := resp.(api.ChangeCargoStatus500JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

func TestGetTrackingEvent_Success_Returns200(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	expected := &domainTracking.ResponseList{
		Items: []domainTracking.Tracking{
			{
				ID:           uuid.New(),
				CargoId:      cargoID,
				ToStatusCode: "PENDING",
			},
		},
	}

	svc.On("Find", ctx, cargoID).Return(expected, nil).Once()

	resp, err := h.GetTrackingEvent(context.Background(), api.GetTrackingEventRequestObject{CargoId: cargoID})
	require.NoError(t, err)

	_, ok := resp.(api.GetTrackingEvent200JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

func TestGetTrackingEvent_Error_Returns500(t *testing.T) {
	var ctx = context.Background()
	svc := new(mockAppTracking.MockService)
	h := NewTrackingHandler(svc, zerolog.Nop())

	cargoID := uuid.New()
	svc.On("Find", ctx, cargoID).Return((*domainTracking.ResponseList)(nil), assertErr("db down")).Once()

	resp, err := h.GetTrackingEvent(context.Background(), api.GetTrackingEventRequestObject{CargoId: cargoID})
	require.NoError(t, err)

	_, ok := resp.(api.GetTrackingEvent500JSONResponse)
	require.True(t, ok)

	svc.AssertExpectations(t)
}

// ---- helpers ----

func strptr(s string) *string { return &s }

type assertErr string

func (e assertErr) Error() string { return string(e) }
