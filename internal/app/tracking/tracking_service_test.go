package tracking

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	domainCargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	domainTracking "github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	mockCargo "github.com/raffo8924/shipping-tracking-service/internal/mocks/cargo"
	mockTracking "github.com/raffo8924/shipping-tracking-service/internal/mocks/tracking"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTrackingService_Create_CargoIdInvalid(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	_, err := svc.Create(ctx, domainTracking.CreateRequest{Request: domainTracking.Request{CargoId: uuid.Nil}})
	require.ErrorIs(t, err, domainTracking.ErrCargoInvalid)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_CargoRepoError(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	expectedErr := errors.New("db down")

	repoCargo.On("FindByID", ctx, cargoID).Return((*domainCargo.Cargo)(nil), expectedErr).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: "IN_TRANSIT",
		},
	})
	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_CargoNotFound(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	repoCargo.On("FindByID", ctx, cargoID).Return((*domainCargo.Cargo)(nil), nil).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: "IN_TRANSIT",
		},
	})
	require.ErrorIs(t, err, domainTracking.ErrCargoNotFound)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_TrackingNotInitialized(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	c := &domainCargo.Cargo{
		ID:         cargoID,
		StatusCode: nil,
	}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: "IN_TRANSIT",
		},
	})
	require.ErrorIs(t, err, domainTracking.ErrTrackingNotInitialized)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_NoOpTransition(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	cur := "IN_TRANSIT"

	c := &domainCargo.Cargo{
		ID:         cargoID,
		StatusCode: &cur,
	}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: "IN_TRANSIT",
		},
	})
	require.ErrorIs(t, err, domainTracking.ErrTrackingNoopTransition)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_IsStatusTransitionAllowed_Error(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	from := "PENDING"
	to := "IN_TRANSIT"
	reason := (*string)(nil)
	expectedErr := errors.New("transition table error")

	c := &domainCargo.Cargo{ID: cargoID, StatusCode: &from}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	repoTracking.On("IsStatusTransitionAllowed", ctx, from, to, reason).Return(false, expectedErr).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: to,
			ReasonCode:   reason,
		},
	})
	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_InvalidStatusTransition(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	from := "PENDING"
	to := "DELIVERED"
	reason := (*string)(nil)

	c := &domainCargo.Cargo{ID: cargoID, StatusCode: &from}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	repoTracking.On("IsStatusTransitionAllowed", ctx, from, to, reason).Return(false, nil).Once()

	_, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: to,
			ReasonCode:   reason,
		},
	})
	require.ErrorIs(t, err, domainTracking.ErrTrackingInvalidStatusTransition)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Create_Success(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	from := "PENDING"
	to := "IN_TRANSIT"
	reason := (*string)(nil)

	c := &domainCargo.Cargo{ID: cargoID, StatusCode: &from}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	repoTracking.On("IsStatusTransitionAllowed", ctx, from, to, reason).Return(true, nil).Once()

	expected := &domainTracking.Tracking{
		ID:             uuid.New(),
		CargoId:        cargoID,
		FromStatusCode: &from,
		ToStatusCode:   to,
	}

	repoTracking.
		On("CreateTrackingAndUpdateCargoStatus",
			ctx,
			mock.MatchedBy(func(req *domainTracking.CreateRequest) bool {
				if req == nil {
					return false
				}
				if req.ID == uuid.Nil {
					return false
				}
				return req.CargoId == cargoID &&
					req.ToStatusCode == to &&
					req.ReasonCode == nil
			}),
		).
		Return(expected, nil).
		Once()

	publisher.
		On("PublishTrackingEvent", mock.Anything, mock.Anything).
		Return(nil).
		Once()

	out, err := svc.Create(ctx, domainTracking.CreateRequest{
		Request: domainTracking.Request{
			CargoId:      cargoID,
			ToStatusCode: to,
			ReasonCode:   reason,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, out)
	require.Equal(t, expected, out)

	repoCargo.AssertExpectations(t)
	repoTracking.AssertExpectations(t)
}

func TestTrackingService_Find_DelegatesToRepo(t *testing.T) {

	var ctx = context.Background()

	repoTracking := new(mockTracking.MockRepository)
	repoCargo := new(mockCargo.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := NewTrackingService(repoTracking, repoCargo, publisher)

	cargoID := uuid.New()
	expected := &domainTracking.ResponseList{}

	from := "PENDING"
	c := &domainCargo.Cargo{ID: cargoID, StatusCode: &from}
	repoCargo.On("FindByID", ctx, cargoID).Return(c, nil).Once()

	repoTracking.On("Query", ctx, cargoID).Return(expected, nil).Once()

	out, err := svc.Find(ctx, cargoID)
	require.NoError(t, err)
	require.Equal(t, expected, out)

	repoTracking.AssertExpectations(t)
	repoCargo.AssertExpectations(t)
}
