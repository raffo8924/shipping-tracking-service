package tracking

import (
	"net/http"

	errorHttp "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
)

func MapErrorHttp(err error) errorHttp.ErrorHttp {
	if de, ok := common.AsDomainError(err); ok {
		switch de.Code {

		case common.CodeTrackingAlreadyInitialized,
			common.CodeTrackingCargoInvalid,
			common.CodeTrackingNotInitialized,
			common.CodeTrackingNoopTransition:
			return errorHttp.ErrorHttp{
				Status:  http.StatusBadRequest,
				Payload: toAPIError(de),
			}

		case common.CodeTrackingInvalidStatusTransition:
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

func ToApiModel(v *tracking.Tracking) api.TrackingEvent {
	return api.TrackingEvent{
		Id:             v.ID,
		FromStatusCode: v.FromStatusCode,
		ToStatusCode:   v.ToStatusCode,
		ReasonCode:     v.ReasonCode,
		Note:           v.Note,
		CreatedAt:      &v.CreatedAt,
		CreatedBy:      v.CreatedBy,
		UpdatedAt:      v.UpdatedAt,
		UpdatedBy:      v.UpdatedBy,
	}
}

func ToApiModelList(list *tracking.ResponseList) []api.TrackingEvent {
	items := make([]api.TrackingEvent, 0, len(list.Items))
	for _, v := range list.Items {
		items = append(items, ToApiModel(&v))
	}
	return items
}
