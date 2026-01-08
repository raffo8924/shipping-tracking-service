package http

import (
	"context"

	"github.com/raffo8924/shipping-tracking-service/internal/adapters/http/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/http/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/http/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
)

type RootHandler struct {
	Vessel   *vessel.VesselHandler
	Cargo    *cargo.CargoHandler
	Tracking *tracking.TrackingHandler
}

func NewRootHandler(vessel *vessel.VesselHandler, cargo *cargo.CargoHandler, tracking *tracking.TrackingHandler) *RootHandler {
	return &RootHandler{Vessel: vessel, Cargo: cargo, Tracking: tracking}
}

var _ api.StrictServerInterface = (*RootHandler)(nil)

func (r RootHandler) GetCargos(ctx context.Context, request api.GetCargosRequestObject) (api.GetCargosResponseObject, error) {
	return r.Cargo.GetCargos(ctx, request)
}

func (r RootHandler) CreateCargo(ctx context.Context, request api.CreateCargoRequestObject) (api.CreateCargoResponseObject, error) {
	return r.Cargo.CreateCargo(ctx, request)
}

func (r RootHandler) DeleteCargo(ctx context.Context, request api.DeleteCargoRequestObject) (api.DeleteCargoResponseObject, error) {
	return r.Cargo.DeleteCargo(ctx, request)
}

func (r RootHandler) GetCargo(ctx context.Context, request api.GetCargoRequestObject) (api.GetCargoResponseObject, error) {
	return r.Cargo.GetCargo(ctx, request)
}

func (r RootHandler) UpdateCargo(ctx context.Context, request api.UpdateCargoRequestObject) (api.UpdateCargoResponseObject, error) {
	return r.Cargo.UpdateCargo(ctx, request)
}

func (r RootHandler) ChangeCargoStatus(ctx context.Context, request api.ChangeCargoStatusRequestObject) (api.ChangeCargoStatusResponseObject, error) {
	return r.Tracking.ChangeCargoStatus(ctx, request)
}

func (r RootHandler) GetTrackingEvent(ctx context.Context, request api.GetTrackingEventRequestObject) (api.GetTrackingEventResponseObject, error) {
	return r.Tracking.GetTrackingEvent(ctx, request)
}

func (r RootHandler) GetVessels(ctx context.Context, request api.GetVesselsRequestObject) (api.GetVesselsResponseObject, error) {
	return r.Vessel.GetVessels(ctx, request)
}

func (r RootHandler) CreateVessel(ctx context.Context, request api.CreateVesselRequestObject) (api.CreateVesselResponseObject, error) {
	return r.Vessel.CreateVessel(ctx, request)
}

func (r RootHandler) DeleteVessel(ctx context.Context, request api.DeleteVesselRequestObject) (api.DeleteVesselResponseObject, error) {
	return r.Vessel.DeleteVessel(ctx, request)
}

func (r RootHandler) GetVessel(ctx context.Context, request api.GetVesselRequestObject) (api.GetVesselResponseObject, error) {
	return r.Vessel.GetVessel(ctx, request)
}

func (r RootHandler) UpdateVessel(ctx context.Context, request api.UpdateVesselRequestObject) (api.UpdateVesselResponseObject, error) {
	return r.Vessel.UpdateVessel(ctx, request)
}
