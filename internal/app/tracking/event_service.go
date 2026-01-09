package tracking

import (
	"context"

	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
)

type EventService interface {
	RegisterEvent(ctx context.Context, event tracking.TrackingEvent) error
}
