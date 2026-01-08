package tracking

import (
	"context"
	"net/http"

	apptracking "github.com/raffo8924/shipping-tracking-service/internal/app/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	"github.com/rs/zerolog"
)

type TrackingHandler struct {
	service apptracking.Service
	log     zerolog.Logger
}

func NewTrackingHandler(service apptracking.Service, log zerolog.Logger) *TrackingHandler {
	return &TrackingHandler{service: service, log: log}
}

func (v TrackingHandler) ChangeCargoStatus(ctx context.Context, request api.ChangeCargoStatusRequestObject) (api.ChangeCargoStatusResponseObject, error) {
	if request.Body == nil {

		v.log.Warn().
			Str("op", "ChangeCargoStatus").
			Int("status", http.StatusBadRequest).
			Msg("request body is required")

		return api.ChangeCargoStatus400JSONResponse(api.Error{
			Code:    "BAD_REQUEST",
			Message: "request body is required",
		}), nil
	}

	id := request.CargoId

	input := tracking.CreateRequest{
		Request: tracking.Request{
			CargoId:      id,
			ToStatusCode: request.Body.ToStatusCode,
			ReasonCode:   request.Body.ReasonCode,
			Note:         request.Body.Note,
		},
	}

	created, err := v.service.Create(ctx, input)
	if err != nil {
		httpErr := MapErrorHttp(err)

		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "ChangeCargoStatus").
			Int("status", httpErr.Status).
			Str("cargo_id", id.String()).
			Str("toStatusCode", input.ToStatusCode).
			Msg("handler error")

		switch httpErr.Status {
		case http.StatusBadRequest:
			return api.ChangeCargoStatus400JSONResponse(httpErr.Payload), nil
		case http.StatusNotFound:
			return api.ChangeCargoStatus404JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.ChangeCargoStatus409JSONResponse(httpErr.Payload), nil
		default:
			return api.ChangeCargoStatus500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.ChangeCargoStatus201JSONResponse(ToApiModel(created)), nil
}

func (v TrackingHandler) GetTrackingEvent(ctx context.Context, request api.GetTrackingEventRequestObject) (api.GetTrackingEventResponseObject, error) {

	result, err := v.service.Find(ctx, request.CargoId)
	if err != nil {
		v.log.Error().
			Err(err).
			Str("op", "GetTrackingEvent").
			Msg("handler error")

		httpErr := MapErrorHttp(err)
		return api.GetTrackingEvent500JSONResponse(httpErr.Payload), nil
	}

	return api.GetTrackingEvent200JSONResponse(ToApiModelList(result)), nil
}
