package vessel

import (
	"context"
	"net/http"
	"strings"

	appvessel "github.com/raffo8924/shipping-tracking-service/internal/app/vessel"
	domainvessel "github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	"github.com/rs/zerolog"
)

type VesselHandler struct {
	service appvessel.Service
	log     zerolog.Logger
}

func NewVesselHandler(service appvessel.Service, log zerolog.Logger) *VesselHandler {
	return &VesselHandler{service: service, log: log}
}

func (v *VesselHandler) GetVessels(ctx context.Context, request api.GetVesselsRequestObject) (api.GetVesselsResponseObject, error) {
	filter := domainvessel.Filter{
		Page:  request.Params.Page,
		Limit: request.Params.Limit,
		Sort:  request.Params.Sort,
		Name:  request.Params.Name,
	}

	if request.Params.Id != nil {
		id := *request.Params.Id
		filter.ID = &id
	}

	result, err := v.service.Find(ctx, filter)
	if err != nil {
		v.log.Error().
			Err(err).
			Str("op", "GetVessels").
			Msg("handler error")

		httpErr := MapErrorHttp(err)
		return api.GetVessels500JSONResponse(httpErr.Payload), nil
	}

	return api.GetVessels200JSONResponse(ToApiModelList(result)), nil
}

func (v *VesselHandler) CreateVessel(ctx context.Context, request api.CreateVesselRequestObject) (api.CreateVesselResponseObject, error) {
	if request.Body == nil {

		v.log.Warn().
			Str("op", "CreateVessel").
			Int("status", http.StatusBadRequest).
			Msg("request body is required")

		return api.CreateVessel400JSONResponse(api.Error{
			Code:    "BAD_REQUEST",
			Message: "request body is required",
		}), nil
	}

	name := strings.TrimSpace(request.Body.Name)
	input := domainvessel.CreateRequest{
		Request: domainvessel.Request{
			Name:       strings.TrimSpace(request.Body.Name),
			Capacity:   request.Body.Capacity,
			CurrentLat: request.Body.CurrentLat,
			CurrentLng: request.Body.CurrentLng,
		},
	}

	created, err := v.service.Create(ctx, input)
	if err != nil {
		httpErr := MapErrorHttp(err)
		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "CreateVessel").
			Int("status", httpErr.Status).
			Str("name", name).
			Msg("handler error")

		switch httpErr.Status {
		case http.StatusBadRequest:
			return api.CreateVessel400JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.CreateVessel409JSONResponse(httpErr.Payload), nil
		default:
			return api.CreateVessel500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.CreateVessel201JSONResponse(ToApiModel(created)), nil
}

func (v *VesselHandler) DeleteVessel(ctx context.Context, request api.DeleteVesselRequestObject) (api.DeleteVesselResponseObject, error) {
	id := request.VesselId

	if err := v.service.Remove(ctx, id); err != nil {

		v.log.Error().
			Err(err).
			Str("op", "DeleteVessel").
			Str("vessel_id", id.String()).
			Msg("handler error")

		httpErr := MapErrorHttp(err)
		switch httpErr.Status {
		case http.StatusNotFound:
			return api.DeleteVessel404JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.DeleteVessel409JSONResponse(httpErr.Payload), nil
		default:
			return api.DeleteVessel500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.DeleteVessel204Response{}, nil
}

func (v *VesselHandler) GetVessel(ctx context.Context, request api.GetVesselRequestObject) (api.GetVesselResponseObject, error) {
	id := request.VesselId

	model, err := v.service.GetByID(ctx, id)
	if err != nil {
		httpErr := MapErrorHttp(err)

		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "GetVessel").
			Int("status", httpErr.Status).
			Str("vessel_id", id.String()).
			Msg("handler error")

		if httpErr.Status == http.StatusNotFound {
			return api.GetVessel404JSONResponse(httpErr.Payload), nil
		}
		return api.GetVessel500JSONResponse(httpErr.Payload), nil
	}

	return api.GetVessel200JSONResponse(ToApiModel(model)), nil
}

func (v *VesselHandler) UpdateVessel(ctx context.Context, request api.UpdateVesselRequestObject) (api.UpdateVesselResponseObject, error) {
	if request.Body == nil {

		v.log.Warn().
			Str("op", "UpdateVessel").
			Int("status", http.StatusBadRequest).
			Msg("request body is required")

		return api.UpdateVessel400JSONResponse(api.Error{
			Code:    "BAD_REQUEST",
			Message: "request body is required",
		}), nil
	}

	id := request.VesselId
	name := strings.TrimSpace(request.Body.Name)

	input := domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:       strings.TrimSpace(request.Body.Name),
			Capacity:   request.Body.Capacity,
			CurrentLat: request.Body.CurrentLat,
			CurrentLng: request.Body.CurrentLng,
		},
	}

	updated, err := v.service.Update(ctx, id, input)
	if err != nil {
		httpErr := MapErrorHttp(err)

		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "UpdateVessel").
			Int("status", httpErr.Status).
			Str("vessel_id", id.String()).
			Str("name", name).
			Msg("handler error")

		switch httpErr.Status {
		case http.StatusBadRequest:
			return api.UpdateVessel400JSONResponse(httpErr.Payload), nil
		case http.StatusNotFound:
			return api.UpdateVessel404JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.UpdateVessel409JSONResponse(httpErr.Payload), nil
		default:
			return api.UpdateVessel500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.UpdateVessel200JSONResponse(ToApiModel(updated)), nil
}
