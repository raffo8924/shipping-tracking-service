package cargo

import (
	"net/http"

	errorHttp "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
)

func MapErrorHttp(err error) errorHttp.ErrorHttp {
	if de, ok := common.AsDomainError(err); ok {
		switch de.Code {

		case common.CodeCargoInvalidReference,
			common.CodeCargoInvalidDescription,
			common.CodeCargoInvalidVesselId,
			common.CodeCargoNotFoundVesselId:
			return errorHttp.ErrorHttp{
				Status:  http.StatusBadRequest,
				Payload: toAPIError(de),
			}

		case common.CodeCargoReferenceExists,
			common.CodeCargoStatusCodeMustBePending:
			return errorHttp.ErrorHttp{
				Status:  http.StatusConflict,
				Payload: toAPIError(de),
			}

		case common.CodeCargoNotFound:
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

func ToApiModel(v *cargo.Cargo) api.Cargo {
	return api.Cargo{
		Id:          v.ID,
		Reference:   v.Reference,
		Description: v.Description,
		VesselId:    v.VesselID,
		StatusCode:  v.StatusCode,
		CreatedAt:   &v.CreatedAt,
		CreatedBy:   v.CreatedBy,
		UpdatedAt:   v.UpdatedAt,
		UpdatedBy:   v.UpdatedBy,
	}
}

func ToApiModelList(list *cargo.ResponseList) api.CargoResponseList {
	items := make([]api.Cargo, 0, len(list.Items))
	for _, v := range list.Items {
		items = append(items, ToApiModel(&v))
	}

	return api.CargoResponseList{
		Items:           items,
		Page:            list.Page,
		Total:           list.Total,
		HasNextPage:     list.HasNextPage,
		HasPreviousPage: list.HasPreviousPage,
	}
}
