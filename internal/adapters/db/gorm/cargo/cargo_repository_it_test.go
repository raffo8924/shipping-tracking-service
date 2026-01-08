//go:build integration
// +build integration

package cargo

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	testcommon "github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/common"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/tracking"
	domainCargo "github.com/raffo8924/shipping-tracking-service/internal/domain/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/common"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCargoRepository_Create_And_FindByID(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	repoTracking := tracking.NewTrackingRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Vandelay Industries", 1000)

	id := uuid.New()
	created, err := repo.CreateWithInitTracking(ctx, &domainCargo.CreateRequest{
		ID: id,
		Request: domainCargo.Request{
			Reference:   "REF-1000",
			Description: ptr("Cargo test"),
			VesselID:    vesselID,
		},
	}, common.InitStatusCode)
	require.NoError(t, err)
	require.NotNil(t, created)

	found, err := repo.FindByID(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, found)
	require.NotNil(t, found.StatusCode)
	require.Equal(t, found.StatusCode, ptr(common.InitStatusCode))
	require.Equal(t, "REF-1000", found.Reference)

	responseList, err := repoTracking.Query(ctx, id)
	require.NoError(t, err)
	require.Len(t, responseList.Items, 1)
	require.Equal(t, responseList.Items[0].ToStatusCode, common.InitStatusCode)
}

func TestCargoRepository_FindByReference_IsCaseInsensitive_AndTrimmed(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Hooli Shipping", 2000)

	id := uuid.New()
	_, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: id,
		Request: domainCargo.Request{
			Reference:   "REF-POLLOS-001",
			Description: ptr("Test cargo"),
			VesselID:    vesselID,
		},
	})
	require.NoError(t, err)

	found, err := repo.FindByReference(ctx, "  ref-poLLoS-001  ")
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, id, found.ID)

	empty, err := repo.FindByReference(ctx, "   ")
	require.NoError(t, err)
	require.Nil(t, empty)
}

func TestCargoRepository_Update_UpdatesFields_AndUpdatedAt(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)

	vesselOld := createVesselFixture(t, dbConn, "Old Vessel Co.", 10)
	vesselNew := createVesselFixture(t, dbConn, "New Vessel Co.", 20)

	id := uuid.New()
	created, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: id,
		Request: domainCargo.Request{
			Reference:   "REF-OLD",
			Description: ptr("Old description"),
			VesselID:    vesselOld,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	prevUpdated := created.UpdatedAt

	time.Sleep(2 * time.Millisecond)

	updated, err := repo.Update(ctx, id, &domainCargo.UpdateRequest{
		Request: domainCargo.Request{
			Reference:   "REF-NEW",
			Description: ptr("New description"),
			VesselID:    vesselNew,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.NotNil(t, updated.UpdatedAt)

	if prevUpdated != nil {
		require.True(t, updated.UpdatedAt.After(*prevUpdated) || updated.UpdatedAt.Equal(*prevUpdated))
	}

	require.Equal(t, "REF-NEW", updated.Reference)
	require.NotNil(t, updated.Description)
	require.Equal(t, "New description", *updated.Description)
	require.Equal(t, vesselNew, updated.VesselID)
}

func TestCargoRepository_Update_NotFound_ReturnsNil(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Ghost Vessel Inc.", 1)

	res, err := repo.Update(ctx, uuid.New(), &domainCargo.UpdateRequest{
		Request: domainCargo.Request{
			Reference:   "X",
			Description: ptr("Does not matter"),
			VesselID:    vesselID,
		},
	})
	require.NoError(t, err)
	require.Nil(t, res)
}

func TestCargoRepository_Delete_IsSoftDelete(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Delete Vessel LLC", 5)

	id := uuid.New()
	_, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: id,
		Request: domainCargo.Request{
			Reference:   "REF-DEL",
			Description: ptr("To delete"),
			VesselID:    vesselID,
		},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, id))

	byID, err := repo.FindByID(ctx, id)
	require.NoError(t, err)
	require.Nil(t, byID)

	byRef, err := repo.FindByReference(ctx, "REF-DEL")
	require.NoError(t, err)
	require.Nil(t, byRef)
}

func TestCargoRepository_Query_FilterByID(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)

	vesselA := createVesselFixture(t, dbConn, "Hooli", 10)
	vesselB := createVesselFixture(t, dbConn, "Pied Piper", 20)

	idA := uuid.New()
	idB := uuid.New()

	_, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: idA,
		Request: domainCargo.Request{
			Reference:   "REF-HOOLI",
			Description: ptr("A"),
			VesselID:    vesselA,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &domainCargo.CreateRequest{
		ID: idB,
		Request: domainCargo.Request{
			Reference:   "REF-PIED-PIPER",
			Description: ptr("B"),
			VesselID:    vesselB,
		},
	})
	require.NoError(t, err)

	filter := domainCargo.Filter{ID: &idB}
	res, err := repo.Query(ctx, filter)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, int64(1), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, idB, res.Items[0].ID)
}

func TestCargoRepository_Query_FilterByReference_CaseInsensitiveLike_AndTrim(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Madrigal Shipping", 99)

	_, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: uuid.New(),
		Request: domainCargo.Request{
			Reference:   "REF-LOS-POLLOS-001",
			Description: ptr("A"),
			VesselID:    vesselID,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &domainCargo.CreateRequest{
		ID: uuid.New(),
		Request: domainCargo.Request{
			Reference:   "REF-MADRIGAL-999",
			Description: ptr("B"),
			VesselID:    vesselID,
		},
	})
	require.NoError(t, err)

	ref := "  poLLoS  "
	filter := domainCargo.Filter{Reference: &ref}

	res, err := repo.Query(ctx, filter)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, int64(1), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, "REF-LOS-POLLOS-001", res.Items[0].Reference)
}

func TestCargoRepository_Query_FilterByVesselID(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)

	vesselA := createVesselFixture(t, dbConn, "Wayne Enterprises", 1)
	vesselB := createVesselFixture(t, dbConn, "Stark Industries", 2)

	_, err := repo.Create(ctx, &domainCargo.CreateRequest{
		ID: uuid.New(),
		Request: domainCargo.Request{
			Reference:   "REF-A1",
			Description: ptr("A1"),
			VesselID:    vesselA,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &domainCargo.CreateRequest{
		ID: uuid.New(),
		Request: domainCargo.Request{
			Reference:   "REF-B1",
			Description: ptr("B1"),
			VesselID:    vesselB,
		},
	})
	require.NoError(t, err)

	filter := domainCargo.Filter{VesselID: &vesselA}
	res, err := repo.Query(ctx, filter)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, int64(1), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, vesselA, res.Items[0].VesselID)
}

func TestCargoRepository_Query_Pagination_DefaultCreatedAtDesc(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Globex Corporation", 999)

	refs := []string{"REF-SHEIN-001", "REF-AMAZON-002", "REF-TESLA-003", "REF-ACME-004", "REF-WAYNE-005"}

	for i, r := range refs {
		_, err := repo.Create(ctx, &domainCargo.CreateRequest{
			ID: uuid.New(),
			Request: domainCargo.Request{
				Reference:   r,
				Description: ptr("Cargo"),
				VesselID:    vesselID,
			},
		})
		require.NoError(t, err)
		time.Sleep(time.Duration(2+i) * time.Millisecond)
	}

	limit := 2
	p1 := 1

	res1, err := repo.Query(ctx, domainCargo.Filter{Page: &p1, Limit: &limit})
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.Equal(t, int64(5), res1.Total)
	require.Len(t, res1.Items, 2)
	require.Equal(t, "REF-WAYNE-005", res1.Items[0].Reference)
}

func TestCargoRepository_Query_Pagination_SortByReferenceAsc(t *testing.T) {

	var ctx = context.Background()

	dbConn := testcommon.OpenTestDB(t)
	testcommon.CleanDatabase(t, dbConn)

	repo := NewCargoRepository(dbConn)
	vesselID := createVesselFixture(t, dbConn, "Dunder Mifflin", 123)

	refs := []string{"REF-ZZZ", "REF-AAA", "REF-MMM", "REF-BBB", "REF-CCC"}

	for i, r := range refs {
		_, err := repo.Create(ctx, &domainCargo.CreateRequest{
			ID: uuid.New(),
			Request: domainCargo.Request{
				Reference:   r,
				Description: ptr("Cargo"),
				VesselID:    vesselID,
			},
		})
		require.NoError(t, err)
		time.Sleep(time.Duration(2+i) * time.Millisecond)
	}

	limit := 2
	p1 := 1
	sort := "reference|asc"

	res1, err := repo.Query(ctx, domainCargo.Filter{Page: &p1, Limit: &limit, Sort: &sort})
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.Len(t, res1.Items, 2)
	require.Equal(t, "REF-AAA", res1.Items[0].Reference)
	require.Equal(t, "REF-BBB", res1.Items[1].Reference)
}

// ---- helpers ----

func createVesselFixture(t *testing.T, db *gorm.DB, name string, capacity int) uuid.UUID {
	t.Helper()

	id := uuid.New()
	now := time.Now().UTC()

	err := db.Exec(`
		INSERT INTO vessel (id, name, capacity, current_lat, current_lng, removed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, false, $6, $6)
	`, id, name, capacity, nil, nil, now).Error
	require.NoError(t, err)

	return id
}

func ptr[T any](v T) *T { return &v }
