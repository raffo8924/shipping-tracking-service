package common

import (
	"net/http"

	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
)

type ErrorHttp struct {
	Status  int
	Payload api.Error
}

func MapStatusInternalServerError() ErrorHttp {
	return ErrorHttp{
		Status: http.StatusInternalServerError,
		Payload: api.Error{
			Code:    "INTERNAL_ERROR",
			Message: "unexpected error",
		},
	}
}
