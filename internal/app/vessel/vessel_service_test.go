package vessel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	appvessel "github.com/raffo8924/shipping-tracking-service/internal/app/vessel"
	domainvessel "github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	vesselmocks "github.com/raffo8924/shipping-tracking-service/internal/mocks/vessel"
)

// TestVesselService_Create
func TestVesselService_Create_InvalidName(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	_, err := svc.Create(ctx, domainvessel.CreateRequest{
		Request: domainvessel.Request{
			Name:     "   ",
			Capacity: 99,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrInvalidName, err)

	repo.AssertNotCalled(t, "FindByName", mock.Anything)
	repo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestVesselService_Create_InvalidCapacity(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	_, err := svc.Create(ctx, domainvessel.CreateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 0,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrInvalidCapacity, err)

	repo.AssertNotCalled(t, "FindByName", mock.Anything)
	repo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestVesselService_Create_NameAlreadyUsed(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	repo.
		On("FindByName", ctx, "Acme").
		Return(&domainvessel.Vessel{ID: uuid.New()}, nil).
		Once()

	_, err := svc.Create(ctx, domainvessel.CreateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 100,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrNameAlreadyUsed, err)

	repo.AssertNotCalled(t, "Create", mock.Anything)
	repo.AssertExpectations(t)
}

func TestVesselService_Create_Success_TrimsName(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	expectedID := uuid.New()
	expected := &domainvessel.Vessel{
		ID:       expectedID,
		Name:     "Acme",
		Capacity: 100,
	}

	repo.
		On("FindByName", ctx, "Acme").
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	repo.
		On("Create", ctx, mock.MatchedBy(func(req *domainvessel.CreateRequest) bool {
			if req == nil {
				return false
			}
			return req.Name == "Acme" && req.Capacity == 100
		})).
		Return(expected, nil).
		Once()

	created, err := svc.Create(ctx, domainvessel.CreateRequest{
		Request: domainvessel.Request{
			Name:     "  Acme  ",
			Capacity: 100,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, created)
	require.Equal(t, expectedID, created.ID)
	require.Equal(t, "Acme", created.Name)
	require.Equal(t, 100, created.Capacity)

	repo.AssertExpectations(t)
}

// TestVesselService_Update
func TestVesselService_Update_InvalidName(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	_, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "   ",
			Capacity: 99,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrInvalidName, err)

	repo.AssertNotCalled(t, "FindByID", mock.Anything)
	repo.AssertNotCalled(t, "FindByName", mock.Anything)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestVesselService_Update_InvalidCapacity(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	_, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 0,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrInvalidCapacity, err)

	repo.AssertNotCalled(t, "FindByID", mock.Anything)
	repo.AssertNotCalled(t, "FindByName", mock.Anything)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestVesselService_Update_NotFound(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	_, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 77,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrVesselNotFound, err)

	repo.AssertNotCalled(t, "FindByName", mock.Anything)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestVesselService_Update_NameAlreadyUsedByAnotherVessel(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()
	otherID := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Other", Capacity: 10}, nil).
		Once()

	repo.
		On("FindByName", ctx, "Acme").
		Return(&domainvessel.Vessel{ID: otherID, Name: "Acme", Capacity: 50}, nil).
		Once()

	_, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 88,
		},
	})

	require.Error(t, err)
	require.Equal(t, domainvessel.ErrNameAlreadyUsed, err)

	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestVesselService_Update_SameNameAsItself_AllowsUpdate(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 44}, nil).
		Once()

	updatedModel := &domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 200}

	repo.
		On("Update", ctx, id, mock.MatchedBy(func(req *domainvessel.UpdateRequest) bool {
			if req == nil {
				return false
			}
			return req.Name == "Acme" && req.Capacity == 200
		})).
		Return(updatedModel, nil).
		Once()

	updated, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "Acme",
			Capacity: 200,
		},
	})

	repo.AssertNotCalled(t, "FindByName", mock.Anything)

	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, id, updated.ID)
	require.Equal(t, "Acme", updated.Name)
	require.Equal(t, 200, updated.Capacity)

	repo.AssertExpectations(t)
}

func TestVesselService_Update_Success_TrimsName(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Other", Capacity: 10}, nil).
		Once()

	repo.
		On("FindByName", ctx, "Acme").
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	updatedModel := &domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 300}

	repo.
		On("Update", ctx, id, mock.MatchedBy(func(req *domainvessel.UpdateRequest) bool {
			if req == nil {
				return false
			}
			return req.Name == "Acme" && req.Capacity == 300
		})).
		Return(updatedModel, nil).
		Once()

	updated, err := svc.Update(ctx, id, domainvessel.UpdateRequest{
		Request: domainvessel.Request{
			Name:     "  Acme  ",
			Capacity: 300,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, "Acme", updated.Name)
	require.Equal(t, 300, updated.Capacity)

	repo.AssertExpectations(t)
}

// TestVesselService_GetByID
func TestVesselService_GetByID_RepoError(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repo.
		On("FindByID", ctx, id).
		Return((*domainvessel.Vessel)(nil), expectedErr).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.Nil(t, got)
	require.ErrorIs(t, err, expectedErr)

	repo.AssertExpectations(t)
}

func TestVesselService_GetByID_NotFound(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.Nil(t, got)
	require.Equal(t, domainvessel.ErrVesselNotFound, err)

	repo.AssertExpectations(t)
}

func TestVesselService_GetByID_Success(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()
	expected := &domainvessel.Vessel{
		ID:       id,
		Name:     "Acme",
		Capacity: 100,
	}

	repo.
		On("FindByID", ctx, id).
		Return(expected, nil).
		Once()

	got, err := svc.GetByID(ctx, id)

	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, expected, got)

	repo.AssertExpectations(t)
}

// TestVesselService_Find
func TestVesselService_Find_RepoError(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	filter := domainvessel.Filter{
		Page:  ptr(1),
		Limit: ptr(10),
	}

	expectedErr := errors.New("db error")

	repo.
		On("Query", ctx, filter).
		Return((*domainvessel.ResponseList)(nil), expectedErr).
		Once()

	result, err := svc.Find(ctx, filter)

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)

	repo.AssertExpectations(t)
}

func TestVesselService_Find_Success(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	filter := domainvessel.Filter{
		Page:  ptr(1),
		Limit: ptr(10),
	}

	expected := &domainvessel.ResponseList{
		Items: []domainvessel.Vessel{
			{ID: uuid.New(), Name: "Acme", Capacity: 100},
			{ID: uuid.New(), Name: "Umbrella", Capacity: 200},
		},
		GenericResponseList: common.GenericResponseList{
			Page:            1,
			Total:           2,
			HasNextPage:     false,
			HasPreviousPage: false,
		},
	}

	repo.
		On("Query", ctx, filter).
		Return(expected, nil).
		Once()

	result, err := svc.Find(ctx, filter)

	require.NoError(t, err)
	require.Equal(t, expected, result)

	repo.AssertExpectations(t)
}

// TestVesselService_Remove
func TestVesselService_Remove_FindByIDError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repo.
		On("FindByID", ctx, id).
		Return((*domainvessel.Vessel)(nil), expectedErr).
		Once()

	err := svc.Remove(ctx, id)
	repo.AssertNotCalled(t, "Delete", mock.Anything)
	require.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestVesselService_Remove_NotFound_ReturnsDomainNotFound(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return((*domainvessel.Vessel)(nil), nil).
		Once()

	err := svc.Remove(ctx, id)
	repo.AssertNotCalled(t, "Delete", mock.Anything)
	require.Equal(t, domainvessel.ErrVesselNotFound, err)
	repo.AssertExpectations(t)
}

func TestVesselService_Remove_IsUsedByCargosError_ReturnsError(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()
	expectedErr := errors.New("db error")

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 10}, nil).
		Once()

	repo.
		On("IsUsedByCargos", ctx, id).
		Return(false, expectedErr).
		Once()

	err := svc.Remove(ctx, id)
	repo.AssertNotCalled(t, "Delete", mock.Anything)
	require.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestVesselService_Remove_InUse_ReturnsDomainConflict(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 10}, nil).
		Once()

	repo.
		On("IsUsedByCargos", ctx, id).
		Return(true, nil).
		Once()

	err := svc.Remove(ctx, id)

	repo.AssertNotCalled(t, "Delete", mock.Anything)
	require.Equal(t, domainvessel.ErrVesselInUse, err)
	repo.AssertExpectations(t)
}

func TestVesselService_Remove_Success_Deletes(t *testing.T) {

	var ctx = context.Background()

	repo := new(vesselmocks.MockRepository)
	svc := appvessel.NewVesselService(repo)

	id := uuid.New()

	repo.
		On("FindByID", ctx, id).
		Return(&domainvessel.Vessel{ID: id, Name: "Acme", Capacity: 10}, nil).
		Once()

	repo.
		On("IsUsedByCargos", ctx, id).
		Return(false, nil).
		Once()

	repo.
		On("Delete", ctx, id).
		Return(nil).
		Once()

	err := svc.Remove(ctx, id)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func ptr[T any](v T) *T {
	return &v
}
