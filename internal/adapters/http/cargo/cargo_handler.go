package cargo

import (
	"context"
	"net/http"
	"strings"

	appcargo "github.com/raffo8924/shipping-tracking-service/internal/app/cargo"
	domaincargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	"github.com/rs/zerolog"
)

type CargoHandler struct {
	service appcargo.Service
	log     zerolog.Logger
}

func NewCargoHandler(service appcargo.Service, log zerolog.Logger) *CargoHandler {
	return &CargoHandler{service: service, log: log}
}

func (v *CargoHandler) GetCargos(ctx context.Context, request api.GetCargosRequestObject) (api.GetCargosResponseObject, error) {
	filter := domaincargo.Filter{
		Page:       request.Params.Page,
		Limit:      request.Params.Limit,
		Sort:       request.Params.Sort,
		Reference:  request.Params.Reference,
		VesselID:   request.Params.VesselId,
		StatusCode: request.Params.StatusCode,
	}

	if request.Params.Id != nil {
		id := *request.Params.Id
		filter.ID = &id
	}

	result, err := v.service.Find(ctx, filter)
	if err != nil {
		v.log.Error().
			Err(err).
			Str("op", "GetCargos").
			Msg("handler error")

		httpErr := MapErrorHttp(err)
		return api.GetCargos500JSONResponse(httpErr.Payload), nil
	}

	return api.GetCargos200JSONResponse(ToApiModelList(result)), nil
}

func (v *CargoHandler) CreateCargo(ctx context.Context, request api.CreateCargoRequestObject) (api.CreateCargoResponseObject, error) {
	if request.Body == nil {

		v.log.Warn().
			Str("op", "CreateCargo").
			Int("status", http.StatusBadRequest).
			Msg("request body is required")

		return api.CreateCargo400JSONResponse(api.Error{
			Code:    "BAD_REQUEST",
			Message: "request body is required",
		}), nil
	}

	reference := strings.TrimSpace(request.Body.Reference)
	input := domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference:   strings.TrimSpace(request.Body.Reference),
			Description: request.Body.Description,
			VesselID:    request.Body.VesselId,
		},
	}

	created, err := v.service.Create(ctx, input)
	if err != nil {
		httpErr := MapErrorHttp(err)
		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "CreateCargo").
			Int("status", httpErr.Status).
			Str("reference", reference).
			Str("vessel_id", request.Body.VesselId.String()).
			Msg("handler error")

		switch httpErr.Status {
		case http.StatusBadRequest:
			return api.CreateCargo400JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.CreateCargo409JSONResponse(httpErr.Payload), nil
		default:
			return api.CreateCargo500JSONResponse(httpErr.Payload), nil
		}
	}
	return api.CreateCargo201JSONResponse(ToApiModel(created)), nil
}

func (v *CargoHandler) DeleteCargo(ctx context.Context, request api.DeleteCargoRequestObject) (api.DeleteCargoResponseObject, error) {
	id := request.CargoId

	if err := v.service.Remove(ctx, id); err != nil {

		v.log.Error().
			Err(err).
			Str("op", "DeleteCargo").
			Str("cargo_id", id.String()).
			Msg("handler error")

		httpErr := MapErrorHttp(err)
		switch httpErr.Status {
		case http.StatusNotFound:
			return api.DeleteCargo404JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.DeleteCargo409JSONResponse(httpErr.Payload), nil
		default:
			return api.DeleteCargo500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.DeleteCargo204Response{}, nil
}

func (v *CargoHandler) GetCargo(ctx context.Context, request api.GetCargoRequestObject) (api.GetCargoResponseObject, error) {
	id := request.CargoId

	model, err := v.service.GetByID(ctx, id)
	if err != nil {
		httpErr := MapErrorHttp(err)

		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "GetCargo").
			Int("status", httpErr.Status).
			Str("cargo_id", id.String()).
			Msg("handler error")

		if httpErr.Status == http.StatusNotFound {
			return api.GetCargo404JSONResponse(httpErr.Payload), nil
		}
		return api.GetCargo500JSONResponse(httpErr.Payload), nil
	}

	return api.GetCargo200JSONResponse(ToApiModel(model)), nil
}

func (v *CargoHandler) UpdateCargo(ctx context.Context, request api.UpdateCargoRequestObject) (api.UpdateCargoResponseObject, error) {
	if request.Body == nil {

		v.log.Warn().
			Str("op", "UpdateCargo").
			Int("status", http.StatusBadRequest).
			Msg("request body is required")

		return api.UpdateCargo400JSONResponse(api.Error{
			Code:    "BAD_REQUEST",
			Message: "request body is required",
		}), nil
	}

	id := request.CargoId
	reference := strings.TrimSpace(request.Body.Reference)

	input := domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference:   strings.TrimSpace(request.Body.Reference),
			Description: request.Body.Description,
			VesselID:    request.Body.VesselId,
		},
	}

	updated, err := v.service.Update(ctx, id, input)
	if err != nil {
		httpErr := MapErrorHttp(err)

		evt := v.log.Error()
		evt.
			Err(err).
			Str("op", "UpdateCargo").
			Int("status", httpErr.Status).
			Str("cargo_id", id.String()).
			Str("reference", reference).
			Str("vessel_id", request.Body.VesselId.String()).
			Msg("handler error")

		switch httpErr.Status {
		case http.StatusBadRequest:
			return api.UpdateCargo400JSONResponse(httpErr.Payload), nil
		case http.StatusNotFound:
			return api.UpdateCargo404JSONResponse(httpErr.Payload), nil
		case http.StatusConflict:
			return api.UpdateCargo409JSONResponse(httpErr.Payload), nil
		default:
			return api.UpdateCargo500JSONResponse(httpErr.Payload), nil
		}
	}

	return api.UpdateCargo200JSONResponse(ToApiModel(updated)), nil
}
