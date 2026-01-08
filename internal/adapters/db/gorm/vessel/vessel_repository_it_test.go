//go:build integration
// +build integration

package vessel

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/vessel"
	"github.com/stretchr/testify/require"
)

func TestVesselRepository_Create_And_FindByID(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	id := uuid.New()
	created, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: id,
		Request: vessel.Request{
			Name:       "Madrigal",
			Capacity:   20000,
			CurrentLat: ptr(float32(1.234)),
			CurrentLng: ptr(float32(2.345)),
		},
	})

	require.NoError(t, err)
	require.NotNil(t, created)
	require.Equal(t, id, created.ID)

	found, err := repo.FindByID(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, "Madrigal", found.Name)
}

func TestVesselRepository_FindByName_IsCaseInsensitive_AndTrimmed(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	id := uuid.New()
	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: id,
		Request: vessel.Request{
			Name:     "Pollos Hermanos",
			Capacity: 1000,
		},
	})
	require.NoError(t, err)

	found, err := repo.FindByName(ctx, "  poLlos HerManos ")
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, id, found.ID)

	empty, err := repo.FindByName(ctx, "   ")
	require.NoError(t, err)
	require.Nil(t, empty)
}

func TestVesselRepository_Update_UpdatesFields_AndUpdatedAt(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	id := uuid.New()
	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: id,
		Request: vessel.Request{
			Name:     "Old Name",
			Capacity: 10,
		},
	})
	require.NoError(t, err)

	updated, err := repo.Update(ctx, id, &vessel.UpdateRequest{
		Request: vessel.Request{
			Name:     "New Name",
			Capacity: 20,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.NotNil(t, updated.UpdatedAt)
	require.Equal(t, "New Name", updated.Name)
	require.Equal(t, int(20), updated.Capacity)
}

func TestVesselRepository_Update_NotFound_ReturnsNil(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	res, err := repo.Update(ctx, uuid.New(), &vessel.UpdateRequest{
		Request: vessel.Request{Name: "X", Capacity: 1},
	})
	require.NoError(t, err)
	require.Nil(t, res)
}

func TestVesselRepository_Delete_IsSoftDelete(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	id := uuid.New()
	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: id,
		Request: vessel.Request{
			Name:     "To Delete",
			Capacity: 1,
		},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, id))

	byID, err := repo.FindByID(ctx, id)
	require.NoError(t, err)
	require.Nil(t, byID)

	byName, err := repo.FindByName(ctx, "To Delete")
	require.NoError(t, err)
	require.Nil(t, byName)
}

func TestVesselRepository_IsUsedByCargos(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	vesselID := uuid.New()
	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: vesselID,
		Request: vessel.Request{
			Name:     "Shein",
			Capacity: 1,
		},
	})
	require.NoError(t, err)

	now := time.Now().UTC()
	err = dbConn.Exec(`
		INSERT INTO cargo (
			id, reference, description, vessel_id, status_code,
			removed, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, false, $6, $6)
	`,
		uuid.New(),
		"REF-999999",
		"Test cargo",
		vesselID,
		"PENDING",
		now,
	).Error
	require.NoError(t, err)

	used, err := repo.IsUsedByCargos(ctx, vesselID)
	require.NoError(t, err)
	require.True(t, used)
}

func TestVesselRepository_Query_FilterByID(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	idA := uuid.New()
	idB := uuid.New()

	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: idA,
		Request: vessel.Request{
			Name:     "Hooli",
			Capacity: 10,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &vessel.CreateRequest{
		ID: idB,
		Request: vessel.Request{
			Name:     "Pied Piper",
			Capacity: 20,
		},
	})
	require.NoError(t, err)

	filter := vessel.Filter{ID: &idB}
	res, err := repo.Query(ctx, filter)
	require.NoError(t, err)
	require.NotNil(t, res)

	require.Equal(t, int64(1), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, idB, res.Items[0].ID)
	require.Equal(t, "Pied Piper", res.Items[0].Name)
}

func TestVesselRepository_Query_FilterByName_CaseInsensitiveLike_AndTrim(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	_, err := repo.Create(ctx, &vessel.CreateRequest{
		ID: uuid.New(),
		Request: vessel.Request{
			Name:     "Los Pollos Hermanos",
			Capacity: 1,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &vessel.CreateRequest{
		ID: uuid.New(),
		Request: vessel.Request{
			Name:     "Madrigal Electromotive",
			Capacity: 2,
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &vessel.CreateRequest{
		ID: uuid.New(),
		Request: vessel.Request{
			Name:     "Vandelay Industries",
			Capacity: 3,
		},
	})
	require.NoError(t, err)

	name := "  poLLoS  "
	filter := vessel.Filter{Name: &name}

	res, err := repo.Query(ctx, filter)
	require.NoError(t, err)
	require.NotNil(t, res)

	require.Equal(t, int64(1), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, "Los Pollos Hermanos", res.Items[0].Name)
}

func TestVesselRepository_Query_Pagination_DefaultCreatedAtDesc(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	names := []string{
		"Sterling Cooper",
		"Dunder Mifflin",
		"Globex Corporation",
		"Stark Industries",
		"Wayne Enterprises",
	}

	for i, n := range names {
		_, err := repo.Create(ctx, &vessel.CreateRequest{
			ID: uuid.New(),
			Request: vessel.Request{
				Name:     n,
				Capacity: 100 + i,
			},
		})
		require.NoError(t, err)
		time.Sleep(100 * time.Millisecond)
	}

	limit := 2

	// Page 1
	p1 := 1
	res1, err := repo.Query(ctx, vessel.Filter{Page: &p1, Limit: &limit})
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.Equal(t, int64(5), res1.Total)
	require.Len(t, res1.Items, 2)
	require.True(t, res1.HasNextPage)
	require.False(t, res1.HasPreviousPage)

	require.Equal(t, "Wayne Enterprises", res1.Items[0].Name)

	// Page 2
	p2 := 2
	res2, err := repo.Query(ctx, vessel.Filter{Page: &p2, Limit: &limit})
	require.NoError(t, err)
	require.NotNil(t, res2)
	require.Equal(t, int64(5), res2.Total)
	require.Len(t, res2.Items, 2)
	require.True(t, res2.HasNextPage)
	require.True(t, res2.HasPreviousPage)

	// Page 3
	p3 := 3
	res3, err := repo.Query(ctx, vessel.Filter{Page: &p3, Limit: &limit})
	require.NoError(t, err)
	require.NotNil(t, res3)
	require.Equal(t, int64(5), res3.Total)
	require.Len(t, res3.Items, 1)
	require.False(t, res3.HasNextPage)
	require.True(t, res3.HasPreviousPage)

	seen := map[uuid.UUID]bool{}
	for _, it := range append(append(res1.Items, res2.Items...), res3.Items...) {
		require.False(t, seen[it.ID])
		seen[it.ID] = true
	}
	require.Len(t, seen, 5)
}

func TestVesselRepository_Query_Pagination_SortByNameAsc(t *testing.T) {

	var ctx = context.Background()

	dbConn := common.OpenTestDB(t)
	common.CleanDatabase(t, dbConn)

	repo := NewVesselRepository(dbConn)

	names := []string{
		"Sterling Cooper",
		"Dunder Mifflin",
		"Globex Corporation",
		"Stark Industries",
		"Wayne Enterprises",
	}

	for i, n := range names {
		_, err := repo.Create(ctx, &vessel.CreateRequest{
			ID: uuid.New(),
			Request: vessel.Request{
				Name:     n,
				Capacity: 100 + i,
			},
		})
		require.NoError(t, err)
		time.Sleep(5 * time.Millisecond)
	}

	limit := 2

	// Page 1
	p1 := 1
	sort := "name|asc"
	res1, err := repo.Query(ctx, vessel.Filter{Page: &p1, Limit: &limit, Sort: &sort})
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.Equal(t, int64(5), res1.Total)
	require.Len(t, res1.Items, 2)
	require.True(t, res1.HasNextPage)
	require.False(t, res1.HasPreviousPage)

	require.Equal(t, "Dunder Mifflin", res1.Items[0].Name)
	require.Equal(t, "Globex Corporation", res1.Items[1].Name)
}

func ptr[T any](v T) *T {
	return &v
}
