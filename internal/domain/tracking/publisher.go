package tracking

import (
	"context"
)

type Publisher interface {
	PublishTrackingEvent(ctx context.Context, trackingEvent TrackingEvent) error
}
