//go:build integration
// +build integration

package tracking

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	dbcommon "github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/common"
	"github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/stretchr/testify/require"
)

func TestTrackingRepository_CreateTrackingAndUpdateCargoStatus_Success(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	// Arrange: create vessel + cargo
	vesselID := uuid.New()
	now := time.Now().UTC()

	require.NoError(t, db.Exec(`
		INSERT INTO vessel (id, name, capacity, removed, created_at, updated_at)
		VALUES ($1, $2, $3, false, $4, $4)
	`, vesselID, "Globex", 100, now).Error)

	cargoID := uuid.New()
	from := "PENDING"
	require.NoError(t, db.Exec(`
		INSERT INTO cargo (id, reference, description, vessel_id, status_code, removed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, false, $6, $6)
	`, cargoID, "REF-IT-1", "Cargo IT", vesselID, from, now).Error)

	repo := NewTrackingRepository(db)

	// Act: create trackingEvent and update statusCode to IN_TRANSIT
	to := "IN_TRANSIT"
	reqID, err := uuid.NewV7()
	require.NoError(t, err)

	created, err := repo.CreateTrackingAndUpdateCargoStatus(ctx, &tracking.CreateRequest{
		ID: reqID,
		Request: tracking.Request{
			CargoId:      cargoID,
			ToStatusCode: to,
			ReasonCode:   nil,
			Note:         nil,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	// Assert: tacking event created
	require.Equal(t, reqID, created.ID)
	require.Equal(t, cargoID, created.CargoId)
	require.NotNil(t, created.FromStatusCode)
	require.Equal(t, from, *created.FromStatusCode)
	require.Equal(t, to, created.ToStatusCode)

	// Assert: cargo updated
	var gotStatus *string
	require.NoError(t, db.Raw(`SELECT status_code FROM cargo WHERE id = $1`, cargoID).Scan(&gotStatus).Error)
	require.NotNil(t, gotStatus)
	require.Equal(t, to, *gotStatus)

	// Assert: exists record in table cargo_tracking_event
	var count int64
	require.NoError(t, db.Raw(`SELECT COUNT(1) FROM cargo_tracking_event WHERE id = $1`, reqID).Scan(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestTrackingRepository_CreateTrackingAndUpdateCargoStatus_CargoNotFound(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	repo := NewTrackingRepository(db)

	reqID, err := uuid.NewV7()
	require.NoError(t, err)

	_, err = repo.CreateTrackingAndUpdateCargoStatus(ctx, &tracking.CreateRequest{
		ID: reqID,
		Request: tracking.Request{
			CargoId:      uuid.New(), // non exists
			ToStatusCode: "IN_TRANSIT",
		},
	})
	require.ErrorIs(t, err, tracking.ErrCargoNotFound)
}

func TestTrackingRepository_Query_InvalidCargoId(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	repo := NewTrackingRepository(db)

	_, err := repo.Query(ctx, uuid.Nil)
	require.ErrorIs(t, err, tracking.ErrCargoInvalid)
}

func TestTrackingRepository_Query_ReturnsEventsOrderedDesc(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	// Arrange:Create vessel + cargo
	vesselID := uuid.New()
	now := time.Now().UTC()
	require.NoError(t, db.Exec(`
		INSERT INTO vessel (id, name, capacity, removed, created_at, updated_at)
		VALUES ($1, $2, $3, false, $4, $4)
	`, vesselID, "Hooli", 100, now).Error)

	cargoID := uuid.New()
	status := "PENDING"
	require.NoError(t, db.Exec(`
		INSERT INTO cargo (id, reference, description, vessel_id, status_code, removed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, false, $6, $6)
	`, cargoID, "REF-IT-2", "Cargo IT2", vesselID, status, now).Error)

	// Insert 2 events with diff time
	id1 := uuid.New()
	id2 := uuid.New()
	t1 := now.Add(-2 * time.Minute)
	t2 := now.Add(-1 * time.Minute)

	require.NoError(t, db.Exec(`
		INSERT INTO cargo_tracking_event (
			id, cargo_id, from_status_code, to_status_code, reason_code, note,
			removed, created_at, updated_at
		)
		VALUES
			($1, $2, $3, $4, NULL, NULL, false, $5, $5),
			($6, $2, $4, $7, NULL, NULL, false, $8, $8)
	`,
		id1, cargoID, "PENDING", "IN_TRANSIT", t1,
		id2, "AT_DISTRIBUTION_CENTER", t2, // to_status_code of second
	).Error)

	repo := NewTrackingRepository(db)

	// Act
	res, err := repo.Query(ctx, cargoID)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Len(t, res.Items, 2)

	// Assert: order desc by created_at => id2 first
	require.Equal(t, id2, res.Items[0].ID)
	require.Equal(t, id1, res.Items[1].ID)
}

func TestTrackingRepository_IsStatusTransitionAllowed_TrueAndFalse(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	repo := NewTrackingRepository(db)

	ok, err := repo.IsStatusTransitionAllowed(ctx, "PENDING", "IN_TRANSIT", nil)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = repo.IsStatusTransitionAllowed(ctx, "PENDING", "DELIVERED", nil)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestTrackingRepository_IsStatusTransitionAllowed_ReasonCode(t *testing.T) {

	var ctx = context.Background()

	db := dbcommon.OpenTestDB(t)
	dbcommon.CleanDatabase(t, db)

	repo := NewTrackingRepository(db)

	// DELIVERY_ATTEMPTED -> CONTACTED_CUSTOMER requiere NOT_HOME_CONTACTED
	reason := "NOT_HOME_CONTACTED"
	ok, err := repo.IsStatusTransitionAllowed(ctx, "DELIVERY_ATTEMPTED", "CONTACTED_CUSTOMER", &reason)
	require.NoError(t, err)
	require.True(t, ok)

	// Other must be false
	bad := "SOMETHING_ELSE"
	ok, err = repo.IsStatusTransitionAllowed(ctx, "DELIVERY_ATTEMPTED", "CONTACTED_CUSTOMER", &bad)
	require.NoError(t, err)
	require.False(t, ok)
}
