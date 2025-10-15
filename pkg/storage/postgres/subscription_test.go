package postgres

import (
	"context"
	"subscription/pkg/storage"
	"testing"
	"time"

	"github.com/gofrs/uuid"
)

func TestPostgresStorage_Create(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscription: %v", err)
	}

	subs := storage.Subscription{
		ServiceName: "Netflix",
		Price:       990,
		UserID:      uuid.Must(uuid.NewV4()),
		StartDate:   time.Now().UTC(),
		EndDate:     time.Now().Add(2 * time.Hour).UTC(),
	}

	data, err := ps.Create(ctx, subs)
	if err != nil {
		t.Fatalf("could not create subscription: %v", err)
	}

	if data.ID == 0 {
		t.Errorf("expected non-zero ID")
	}

	if data.ServiceName != subs.ServiceName || data.Price != subs.Price {
		t.Errorf("created subscription doesn't match input subscription\nExpected: %+v\nGot: %+v", subs, data)
	}

	if data.UserID != subs.UserID || data.EndDate != subs.EndDate {
		t.Errorf("created subscription doesn't match input subscription\nExpected: %+v\nGot: %+v", subs, data)
	}
	t.Logf("Created subscription: %+v", data)
}

func TestPostgresStorage_Get(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscriptions: %v", err)
	}

	rows, err := ps.db.Query(context.Background(), `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES 
			('Netflix', 990, $1, $2, $3),
			('Netflix', 990, $4, $5, $6)
		RETURNING id;
	`,
		uuid.Must(uuid.NewV4()), time.Now().UTC(), time.Now().Add(2*time.Hour).UTC(),
		uuid.Must(uuid.NewV4()), time.Now().UTC(), time.Now().Add(4*time.Hour).UTC())
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("failed to scan returned id: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iteration error: %v", err)
	}

	if len(ids) < 2 {
		t.Fatalf("got - %d, wand - 2 inserted subscriptions", len(ids))
	}

	for _, id := range ids {
		post, err := ps.Get(ctx, int64(id))
		if err != nil {
			t.Errorf("failed to get subscriptions with ID %d: %v", id, err)
		} else {
			t.Logf("Subscriptions ID %d: %+v", id, post)
		}
	}

	_, err = ps.Get(ctx, 99999)
	if err == nil {
		t.Error("expected error for non-existent subscriptions ID, got nil")
	}
}

func TestPostgresStorage_Update(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscriptions: %v", err)
	}

	subs := storage.Subscription{
		ServiceName: "Netflix",
		Price:       990,
		UserID:      uuid.Must(uuid.NewV4()),
		StartDate:   time.Now().UTC(),
		EndDate:     time.Now().Add(2 * time.Hour).UTC(),
	}

	data, err := ps.Create(ctx, subs)
	if err != nil {
		t.Fatalf("could not create subscription: %v", err)
	}

	if data.ID == 0 {
		t.Errorf("expected non-zero ID")
	}

	data.ServiceName = "Okko"
	data.Price = 1290
	data.EndDate = time.Now().Add(6 * time.Hour).UTC()

	updateData, err := ps.Update(ctx, data)
	if err != nil {
		t.Fatalf("could not update subscription: %v", err)
	}

	if updateData.ServiceName == subs.ServiceName || updateData.Price == subs.Price {
		t.Errorf("created subscription doesn't match input subscription\nExpected: %+v\nGot: %+v", subs, updateData)
	}

	if updateData.UserID != subs.UserID || updateData.EndDate == subs.EndDate {
		t.Errorf("created subscription doesn't match input subscription\nExpected: %+v\nGot: %+v", subs, updateData)
	}

	if !updateData.UpdatedAt.After(data.UpdatedAt) {
		t.Errorf("expected UpdatedAt to change, got %v", updateData.UpdatedAt)
	}
	t.Logf("Updated subscription: %+v", updateData)
}

func TestPostgresStorage_Delete(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscriptions: %v", err)
	}

	subs := storage.Subscription{
		ServiceName: "Netflix",
		Price:       990,
		UserID:      uuid.Must(uuid.NewV4()),
		StartDate:   time.Now().UTC(),
		EndDate:     time.Now().Add(2 * time.Hour).UTC(),
	}

	data, err := ps.Create(ctx, subs)
	if err != nil {
		t.Fatalf("could not create subscription: %v", err)
	}

	if data.ID == 0 {
		t.Errorf("expected non-zero ID")
	}

	err = ps.Delete(ctx, data.ID)
	if err != nil {
		t.Fatalf("could not delete subscription: %v", err)
	}

	err = ps.Delete(ctx, 9999)
	if err == nil {
		t.Fatalf("expected error when deleting non-existent record")
	}

	t.Logf("Deleted subscription: %+v", data)
}

func TestPostgresStorage_List(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscriptions: %v", err)
	}

	userID1 := uuid.Must(uuid.NewV4())
	userID2 := uuid.Must(uuid.NewV4())

	subsData := []storage.Subscription{
		{
			ServiceName: "Netflix",
			Price:       990,
			UserID:      userID1,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(2 * time.Hour).UTC(),
		},
		{
			ServiceName: "Spotify",
			Price:       599,
			UserID:      userID1,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(1 * time.Hour).UTC(),
		},
		{
			ServiceName: "YouTube Premium",
			Price:       1290,
			UserID:      userID2,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(3 * time.Hour).UTC(),
		},
	}

	for _, s := range subsData {
		_, err := ps.Create(ctx, s)
		if err != nil {
			t.Fatalf("failed to insert test subscription: %v", err)
		}
	}

	allSubs, err := ps.List(ctx, "", "", 10, 0)
	if err != nil {
		t.Fatalf("failed to list subscriptions: %v", err)
	}

	if len(allSubs) != len(subsData) {
		t.Errorf("got %d - want %d subscriptions", len(allSubs), len(subsData))
	} else {
		t.Logf("Got all subscriptions: %d", len(allSubs))
	}

	userSubs, err := ps.List(ctx, userID1.String(), "", 10, 0)
	if err != nil {
		t.Fatalf("failed to filter subscriptions by user_id: %v", err)
	}

	if len(userSubs) != 2 {
		t.Errorf("got %d - want 2 subscriptions for user_id: %s", len(userSubs), userID1)
	} else {
		t.Logf("Got subscriptions for user_id %s: %d", userID1, len(userSubs))
	}

	netflixSubs, err := ps.List(ctx, "", "Netflix", 10, 0)
	if err != nil {
		t.Fatalf("failed to filter subscriptions by service_name: %v", err)
	}

	if len(netflixSubs) != 1 || netflixSubs[0].ServiceName != "Netflix" {
		t.Errorf("got %+v - expected 1 subscription with service_name: 'Netflix'", netflixSubs)
	} else {
		t.Logf("Got subscription by service_name Netflix: %+v", netflixSubs[0])
	}

	limitedSubs, err := ps.List(ctx, "", "", 2, 0)
	if err != nil {
		t.Fatalf("failed to get paginated subscriptions: %v", err)
	}

	if len(limitedSubs) != 2 {
		t.Errorf("got %d - expected 2 subscriptions with limit=2", len(limitedSubs))
	} else {
		t.Logf("Pagination works, got %d subs with limit=2", len(limitedSubs))
	}

}

func TestPostgresStorage_TotalCost(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ps, err := New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer ps.db.Close()

	err = ps.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscriptions: %v", err)
	}

	userID1 := uuid.Must(uuid.NewV4())
	userID2 := uuid.Must(uuid.NewV4())

	subs := []storage.Subscription{
		{
			ServiceName: "Netflix",
			Price:       990,
			UserID:      userID1,
			StartDate:   time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2025, 10, 31, 0, 0, 0, 0, time.UTC),
		},
		{
			ServiceName: "Spotify",
			Price:       599,
			UserID:      userID1,
			StartDate:   time.Date(2025, 9, 15, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2025, 10, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			ServiceName: "YouTube Premium",
			Price:       1290,
			UserID:      userID2,
			StartDate:   time.Date(2025, 10, 10, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2025, 11, 10, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, s := range subs {
		_, err := ps.Create(ctx, s)
		if err != nil {
			t.Fatalf("could not create test subscription: %v", err)
		}
	}

	from := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 10, 31, 23, 59, 59, 0, time.UTC)

	total, err := ps.TotalCost(ctx, from, to, "", "")
	if err != nil {
		t.Fatalf("failed to calculate total cost: %v", err)
	}

	expected := 2879
	if total != expected {
		t.Errorf("unexpected total cost: got %d, want %d", total, expected)
	}

	totalUser1, err := ps.TotalCost(ctx, from, to, userID1.String(), "")
	if err != nil {
		t.Fatalf("failed to calculate total cost for user1: %v", err)
	}

	expectedUser1 := 1589
	if totalUser1 != expectedUser1 {
		t.Errorf("unexpected total cost for user1: got %d, want %d", totalUser1, expectedUser1)
	}

	totalNetflix, err := ps.TotalCost(ctx, from, to, "", "Netflix")
	if err != nil {
		t.Fatalf("failed to calculate total cost for Netflix: %v", err)
	}

	expectedNetflix := 990
	if totalNetflix != expectedNetflix {
		t.Errorf("unexpected total cost for Netflix: got %d, want %d", totalNetflix, expectedNetflix)
	}

	t.Logf("Total cost: %d (all), %d (user1), %d (Netflix)", total, totalUser1, totalNetflix)
}
