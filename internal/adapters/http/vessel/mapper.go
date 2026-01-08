package vessel

import (
	"net/http"

	errorHttp "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
)

func MapErrorHttp(err error) errorHttp.ErrorHttp {
	if de, ok := common.AsDomainError(err); ok {
		switch de.Code {

		case common.CodeVesselInvalidName,
			common.CodeVesselInvalidCapacity:
			return errorHttp.ErrorHttp{
				Status:  http.StatusBadRequest,
				Payload: toAPIError(de),
			}

		case common.CodeVesselNameExists,
			common.CodeVesselInUse:
			return errorHttp.ErrorHttp{
				Status:  http.StatusConflict,
				Payload: toAPIError(de),
			}

		case common.CodeVesselNotFound:
			return errorHttp.ErrorHttp{
				Status:  http.StatusNotFound,
				Payload: toAPIError(de),
			}
		}
	}

	return errorHttp.MapStatusInternalServerError()
}

func toAPIError(de *common.DomainError) api.Error {
	return api.Error{
		Code:    de.Code,
		Message: de.Message,
	}
}

func ToApiModel(v *vessel.Vessel) api.Vessel {
	return api.Vessel{
		Id:         v.ID,
		Name:       v.Name,
		Capacity:   v.Capacity,
		CurrentLat: v.CurrentLat,
		CurrentLng: v.CurrentLng,
		CreatedAt:  &v.CreatedAt,
		CreatedBy:  v.CreatedBy,
		UpdatedAt:  v.UpdatedAt,
		UpdatedBy:  v.UpdatedBy,
	}
}

func ToApiModelList(list *vessel.ResponseList) api.VesselResponseList {
	items := make([]api.Vessel, 0, len(list.Items))
	for _, v := range list.Items {
		items = append(items, ToApiModel(&v))
	}

	return api.VesselResponseList{
		Items:           items,
		Page:            list.Page,
		Total:           list.Total,
		HasNextPage:     list.HasNextPage,
		HasPreviousPage: list.HasPreviousPage,
	}
}
