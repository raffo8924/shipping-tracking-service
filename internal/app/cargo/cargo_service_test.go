package cargo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	mockTracking "github.com/raffo8924/shipping-tracking-service/internal/mocks/tracking"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	appcargo "github.com/raffo8924/shipping-tracking-service/internal/app/cargo"
	domaincargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	domainvessel "github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	cargomocks "github.com/raffo8924/shipping-tracking-service/internal/mocks/cargo"
	vesselmocks "github.com/raffo8924/shipping-tracking-service/internal/mocks/vessel"
)

// ----------------------
// Create
// ----------------------

func TestCargoService_Create_InvalidReference(t *testing.T) {
	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	var testCtx = context.Background()
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	_, err := svc.Create(testCtx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "   ",
			VesselID:  uuid.New(),
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidReference, err)

	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestCargoService_Create_InvalidDescription(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	desc := "   "
	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference:   "REF-1",
			Description: &desc,
			VesselID:    uuid.New(),
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidDescription, err)

	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestCargoService_Create_InvalidVesselId(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  uuid.Nil,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidVesselId, err)

	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestCargoService_Create_VesselRepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	vID := uuid.New()
	expectedErr := errors.New("db error")

	repoVessel.
		On("FindByID", ctx, vID).
		Return((*domainvessel.Vessel)(nil), expectedErr).
		Once()

	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  vID,
		},
	})

	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
	repoVessel.AssertExpectations(t)
}

func TestCargoService_Create_VesselNotFound_ReturnsDomainError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	vID := uuid.New()

	repoVessel.
		On("FindByID", ctx, vID).
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  vID,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoNotFoundVesselId, err)

	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
	repoVessel.AssertExpectations(t)
}

func TestCargoService_Create_FindByReferenceRepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	vID := uuid.New()
	expectedErr := errors.New("db error")

	repoVessel.
		On("FindByID", ctx, vID).
		Return(&domainvessel.Vessel{ID: vID}, nil).
		Once()

	repoCargo.
		On("FindByReference", ctx, "REF-1").
		Return((*domaincargo.Cargo)(nil), expectedErr).
		Once()

	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  vID,
		},
	})

	require.ErrorIs(t, err, expectedErr)
	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
	repoCargo.AssertExpectations(t)
	repoVessel.AssertExpectations(t)
}

func TestCargoService_Create_ReferenceAlreadyExists(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	vID := uuid.New()

	repoVessel.
		On("FindByID", ctx, vID).
		Return(&domainvessel.Vessel{ID: vID}, nil).
		Once()

	repoCargo.
		On("FindByReference", ctx, "REF-1").
		Return(&domaincargo.Cargo{ID: uuid.New(), Reference: "REF-1"}, nil).
		Once()

	_, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  vID,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoReferenceExists, err)

	repoCargo.AssertNotCalled(t, "Create", mock.Anything)
	repoCargo.AssertExpectations(t)
	repoVessel.AssertExpectations(t)
}

func TestCargoService_Create_Success_TrimsReference_SetsStatus_WithInitStatusCode(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	vID := uuid.New()

	repoVessel.
		On("FindByID", ctx, vID).
		Return(&domainvessel.Vessel{ID: vID}, nil).
		Once()

	repoCargo.
		On("FindByReference", ctx, "REF-1").
		Return((*domaincargo.Cargo)(nil), nil).
		Once()

	expected := &domaincargo.Cargo{
		ID:         uuid.New(),
		Reference:  "REF-1",
		VesselID:   vID,
		StatusCode: ptr(common.InitStatusCode),
	}

	repoCargo.
		On("CreateWithInitTracking", ctx, mock.MatchedBy(func(req *domaincargo.CreateRequest) bool {
			if req == nil {
				return false
			}
			if req.ID == uuid.Nil {
				return false
			}
			return req.Reference == "REF-1" &&
				req.VesselID == vID
		}),
			common.InitStatusCode,
		).
		Return(expected, nil).
		Once()

	publisher.
		On("PublishTrackingEvent", mock.Anything, mock.Anything).
		Return(nil).
		Once()

	created, err := svc.Create(ctx, domaincargo.CreateRequest{
		Request: domaincargo.Request{
			Reference: "  REF-1  ",
			VesselID:  vID,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, created)
	require.NotNil(t, created.StatusCode)
	require.Equal(t, common.InitStatusCode, *created.StatusCode)

	repoCargo.AssertExpectations(t)
	repoVessel.AssertExpectations(t)
}

// ----------------------
// Update
// ----------------------

func TestCargoService_Update_InvalidReference(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "   ",
			VesselID:  uuid.New(),
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidReference, err)

	repoCargo.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestCargoService_Update_InvalidDescription(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	desc := "   "

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference:   "REF-1",
			Description: &desc,
			VesselID:    uuid.New(),
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidDescription, err)

	repoCargo.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestCargoService_Update_InvalidVesselId(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  uuid.Nil,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoInvalidVesselId, err)

	repoCargo.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestCargoService_Update_FindByIDRepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), expectedErr).
		Once()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  uuid.New(),
		},
	})

	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Update_NotFound_ReturnsDomainNotFound(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), nil).
		Once()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  uuid.New(),
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoNotFound, err)

	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Update_ReferenceAlreadyUsedByAnotherCargo_ReturnsConflict(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	otherID := uuid.New()
	vID := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, Reference: "OLD", VesselID: vID}, nil).
		Once()

	repoCargo.
		On("FindByReference", ctx, "REF-1").
		Return(&domaincargo.Cargo{ID: otherID, Reference: "REF-1"}, nil).
		Once()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  vID,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoReferenceExists, err)

	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Update_SameReferenceAsItself_DoesNotCheckUniqueness(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	vID := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, Reference: "REF-1", VesselID: vID}, nil).
		Once()

	updatedModel := &domaincargo.Cargo{ID: id, Reference: "REF-1", VesselID: vID}

	repoCargo.
		On("Update", ctx, id, mock.MatchedBy(func(req *domaincargo.UpdateRequest) bool {
			if req == nil {
				return false
			}
			return req.Reference == "REF-1" && req.VesselID == vID
		})).
		Return(updatedModel, nil).
		Once()

	updated, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "  REF-1  ",
			VesselID:  vID,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, updated)

	repoCargo.AssertNotCalled(t, "FindByReference", mock.Anything)
	repoVessel.AssertNotCalled(t, "FindByID", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Update_ChangesVessel_VesselNotFound_ReturnsDomainError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	oldVID := uuid.New()
	newVID := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, Reference: "REF-1", VesselID: oldVID}, nil).
		Once()

	repoVessel.
		On("FindByID", ctx, newVID).
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	_, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "REF-1",
			VesselID:  newVID,
		},
	})

	require.Error(t, err)
	require.Equal(t, domaincargo.ErrCargoNotFoundVesselId, err)

	repoCargo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repoCargo.AssertExpectations(t)
	repoVessel.AssertExpectations(t)
}

func TestCargoService_Update_Success_TrimsReference_AllowsUpdate(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	vID := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, Reference: "OLD", VesselID: vID}, nil).
		Once()

	repoCargo.
		On("FindByReference", ctx, "REF-1").
		Return((*domaincargo.Cargo)(nil), nil).
		Once()

	updatedModel := &domaincargo.Cargo{ID: id, Reference: "REF-1", VesselID: vID}

	repoCargo.
		On("Update", ctx, id, mock.MatchedBy(func(req *domaincargo.UpdateRequest) bool {
			if req == nil {
				return false
			}
			return req.Reference == "REF-1" && req.VesselID == vID
		})).
		Return(updatedModel, nil).
		Once()

	updated, err := svc.Update(ctx, id, domaincargo.UpdateRequest{
		Request: domaincargo.Request{
			Reference: "  REF-1  ",
			VesselID:  vID,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, "REF-1", updated.Reference)

	repoCargo.AssertExpectations(t)
	repoVessel.AssertExpectations(t)
}

// ----------------------
// GetByID
// ----------------------

func TestCargoService_GetByID_RepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), expectedErr).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.Nil(t, got)
	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertExpectations(t)
}

func TestCargoService_GetByID_NotFound_ReturnsDomainNotFound(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), nil).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.Nil(t, got)
	require.Equal(t, domaincargo.ErrCargoNotFound, err)

	repoCargo.AssertExpectations(t)
}

func TestCargoService_GetByID_Success(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	expected := &domaincargo.Cargo{
		ID:        id,
		Reference: "REF-1",
		VesselID:  uuid.New(),
	}

	repoCargo.
		On("FindByID", ctx, id).
		Return(expected, nil).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.NoError(t, err)
	require.Equal(t, expected, got)

	repoCargo.AssertExpectations(t)
}

// ----------------------
// Find
// ----------------------

func TestCargoService_Find_RepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	filter := domaincargo.Filter{Page: ptr(1), Limit: ptr(10)}
	expectedErr := errors.New("db error")

	repoCargo.
		On("Query", ctx, filter).
		Return((*domaincargo.ResponseList)(nil), expectedErr).
		Once()

	res, err := svc.Find(ctx, filter)

	require.Nil(t, res)
	require.ErrorIs(t, err, expectedErr)

	repoCargo.AssertExpectations(t)
}

func TestCargoService_Find_Success(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	filter := domaincargo.Filter{Page: ptr(1), Limit: ptr(10)}

	expected := &domaincargo.ResponseList{
		Items: []domaincargo.Cargo{
			{ID: uuid.New(), Reference: "REF-1", VesselID: uuid.New(), StatusCode: ptr(common.InitStatusCode)},
			{ID: uuid.New(), Reference: "REF-2", VesselID: uuid.New(), StatusCode: ptr("IN_TRANSIT")},
		},
		GenericResponseList: common.GenericResponseList{
			Page:            1,
			Total:           2,
			HasNextPage:     false,
			HasPreviousPage: false,
		},
	}

	repoCargo.
		On("Query", ctx, filter).
		Return(expected, nil).
		Once()

	res, err := svc.Find(ctx, filter)

	require.NoError(t, err)
	require.Equal(t, expected, res)

	repoCargo.AssertExpectations(t)
}

// ----------------------
// Remove
// ----------------------

func TestCargoService_Remove_FindByIDError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), expectedErr).
		Once()

	err := svc.Remove(ctx, id)

	require.ErrorIs(t, err, expectedErr)
	repoCargo.AssertNotCalled(t, "Delete", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Remove_NotFound_ReturnsDomainNotFound(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return((*domaincargo.Cargo)(nil), nil).
		Once()

	err := svc.Remove(ctx, id)

	require.Equal(t, domaincargo.ErrCargoNotFound, err)
	repoCargo.AssertNotCalled(t, "Delete", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Remove_StatusNotPending_ReturnsDomainConflict(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, StatusCode: ptr("IN_TRANSIT")}, nil).
		Once()

	err := svc.Remove(ctx, id)

	require.Equal(t, domaincargo.ErrCargoStatusCodeMustBePending, err)
	repoCargo.AssertNotCalled(t, "Delete", mock.Anything)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Remove_DeleteRepoError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, StatusCode: ptr(common.InitStatusCode)}, nil).
		Once()

	repoCargo.
		On("Delete", ctx, id).
		Return(expectedErr).
		Once()

	err := svc.Remove(ctx, id)

	require.ErrorIs(t, err, expectedErr)
	repoCargo.AssertExpectations(t)
}

func TestCargoService_Remove_Success_Deletes(t *testing.T) {

	var ctx = context.Background()

	repoCargo := new(cargomocks.MockRepository)
	repoVessel := new(vesselmocks.MockRepository)
	publisher := new(mockTracking.MockPublisher)
	svc := appcargo.NewCargoService(repoCargo, repoVessel, publisher)

	id := uuid.New()

	repoCargo.
		On("FindByID", ctx, id).
		Return(&domaincargo.Cargo{ID: id, StatusCode: ptr(common.InitStatusCode)}, nil).
		Once()

	repoCargo.
		On("Delete", ctx, id).
		Return(nil).
		Once()

	err := svc.Remove(ctx, id)

	require.NoError(t, err)
	repoCargo.AssertExpectations(t)
}

// helper
func ptr[T any](v T) *T { return &v }
