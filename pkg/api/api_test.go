package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"subscription/pkg/storage"
	"subscription/pkg/storage/postgres"
	"testing"
	"time"

	"github.com/gofrs/uuid"
)

func TestAPI_createHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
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

	t.Run("valid post", func(t *testing.T) {
		body, _ := json.Marshal(subs)
		req := httptest.NewRequest(http.MethodPost, "/subscription", bytes.NewReader(body))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var got storage.Subscription
		err := json.Unmarshal(rr.Body.Bytes(), &got)
		if err != nil {
			t.Fatalf("The server response could not be decoded: %v", err)
		}

		if got.ServiceName != subs.ServiceName {
			t.Errorf("Got service name %q, want %q", got.ServiceName, subs.ServiceName)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		invalidJSON := `{"service_name": "Error service"`
		req := httptest.NewRequest(http.MethodPost, "/subscription", bytes.NewBufferString(invalidJSON))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		body := rr.Body.String()
		if !strings.Contains(body, "failed to decode response") {
			t.Errorf("unexpected body: %s", body)
		}
	})

	t.Run("duplicate request", func(t *testing.T) {
		body, _ := json.Marshal(subs)
		req := httptest.NewRequest(http.MethodPost, "/subscription", bytes.NewReader(body))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusConflict {
			t.Errorf("duplicate index status=%d, want 409", rr.Code)
		}
	})

	t.Run("invalid user id", func(t *testing.T) {
		subs.UserID = uuid.Nil
		body, _ := json.Marshal(subs)
		req := httptest.NewRequest(http.MethodPost, "/subscription", bytes.NewReader(body))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}
	})
}

func TestAPI_getHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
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

	created, err := db.Create(ctx, subs)
	if err != nil {
		t.Fatalf("Failed to insert subscription: %v", err)
	}

	t.Run("valid id post", func(t *testing.T) {
		url := fmt.Sprintf("/subscription/%d", created.ID)
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var got storage.Subscription
		err := json.Unmarshal(rr.Body.Bytes(), &got)
		if err != nil {
			t.Fatalf("The server response could not be decoded: %v", err)
		}

		if got.ServiceName != subs.ServiceName {
			t.Errorf("Got service name %q, want %q", got.ServiceName, subs.ServiceName)
		}
	})

	t.Run("invalid id post", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/subscription/999999", nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Code error: got %d, want %d", rr.Code, http.StatusNotFound)
		}
	})
}

func TestAPI_updateHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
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

	created, err := db.Create(ctx, subs)
	if err != nil {
		t.Fatalf("Failed to insert subscription: %v", err)
	}

	t.Run("valid update", func(t *testing.T) {
		created.ServiceName = "Okko"
		created.Price = 1290
		created.EndDate = time.Now().Add(5 * time.Hour).UTC()

		body, _ := json.Marshal(created)
		url := fmt.Sprintf("/subscription/%d", created.ID)
		req := httptest.NewRequest(http.MethodPut, url, bytes.NewReader(body))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var updated storage.Subscription
		err := json.Unmarshal(rr.Body.Bytes(), &updated)
		if err != nil {
			t.Fatalf("The server response could not be decoded: %v", err)
		}

		if updated.ServiceName != "Okko" || updated.Price != 1290 {
			t.Errorf("update failed, got %+v", updated)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		invalid := created
		invalid.ID = 999999
		invalid.ServiceName = "Invalid"

		body, _ := json.Marshal(invalid)
		req := httptest.NewRequest(http.MethodPut, "/subscription/999999", bytes.NewReader(body))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Code error: got %d, want %d", rr.Code, http.StatusNotFound)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		invalidJSON := `{"service_name":`
		url := fmt.Sprintf("/subscription/%d", created.ID)
		req := httptest.NewRequest(http.MethodPut, url, bytes.NewBufferString(invalidJSON))
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Code error: got %d, want %d", rr.Code, http.StatusBadRequest)
		}
	})
}

func TestAPI_deleteHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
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

	created, err := db.Create(ctx, subs)
	if err != nil {
		t.Fatalf("Failed to insert subscription: %v", err)
	}

	t.Run("valid delete", func(t *testing.T) {
		url := fmt.Sprintf("/subscription/%d", created.ID)
		req := httptest.NewRequest(http.MethodDelete, url, nil)
		rr := httptest.NewRecorder()

		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		_, err := db.Get(ctx, created.ID)
		if err == nil {
			t.Error("expected error after deletion, got nil")
		}
	})

	t.Run("non-existing id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/subscription/999999", nil)
		rr := httptest.NewRecorder()

		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Code error: got %d, want %d", rr.Code, http.StatusNotFound)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/subscription/abc", nil)
		rr := httptest.NewRecorder()

		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Code error: got %d, want %d", rr.Code, http.StatusBadRequest)
		}
	})
}

func TestAPI_listHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscription: %v", err)
	}

	user1 := uuid.Must(uuid.NewV4())
	user2 := uuid.Must(uuid.NewV4())

	subs := []storage.Subscription{
		{
			ServiceName: "Netflix",
			Price:       990,
			UserID:      user1,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(2 * time.Hour).UTC(),
		},
		{
			ServiceName: "Okko",
			Price:       1290,
			UserID:      user1,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(3 * time.Hour).UTC(),
		},
		{
			ServiceName: "Kinopoisk",
			Price:       599,
			UserID:      user2,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(4 * time.Hour).UTC(),
		},
	}

	for _, s := range subs {
		_, err := db.Create(ctx, s)
		if err != nil {
			t.Fatalf("failed to insert subscription: %v", err)
		}
	}

	t.Run("get all subscriptions", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/subscription/list?limit=10&offset=0", nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var got []storage.Subscription
		if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(got) != 3 {
			t.Errorf("expected 3 subscriptions, got %d", len(got))
		}
	})

	t.Run("filter by user_id", func(t *testing.T) {
		url := fmt.Sprintf("/subscription/list?user_id=%s", user1.String())
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var got []storage.Subscription
		_ = json.Unmarshal(rr.Body.Bytes(), &got)

		if len(got) != 2 {
			t.Errorf("expected 2 subscriptions for user %s, got %d", user1, len(got))
		}
	})

	t.Run("filter by service_name", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/subscription/list?service_name=Netflix", nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var got []storage.Subscription
		_ = json.Unmarshal(rr.Body.Bytes(), &got)

		if len(got) != 1 {
			t.Errorf("expected 1 Netflix subscription, got %d", len(got))
		}
	})

}

func TestAPI_costHandler(t *testing.T) {
	connstr := "postgres://postgres_test:postgrestest@localhost:5433/subscriptions_test?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.New(ctx, connstr)
	if err != nil {
		t.Fatalf("could not create DB storage: %v", err)
	}
	defer db.Close()
	api := New(db)

	err = db.ClearSubs()
	if err != nil {
		t.Fatalf("failed to clear subscription: %v", err)
	}

	user := uuid.Must(uuid.NewV4())

	subs := []storage.Subscription{
		{
			ServiceName: "Netflix",
			Price:       990,
			UserID:      user,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(2 * time.Hour).UTC(),
		},
		{
			ServiceName: "Okko",
			Price:       1290,
			UserID:      user,
			StartDate:   time.Now().UTC(),
			EndDate:     time.Now().Add(3 * time.Hour).UTC(),
		},
	}

	for _, s := range subs {
		_, err := db.Create(ctx, s)
		if err != nil {
			t.Fatalf("failed to insert subscription: %v", err)
		}
	}

	from := time.Now().UTC().Add(-48 * time.Hour).Format("2006-01-02")
	to := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")

	t.Run("total cost for user", func(t *testing.T) {
		url := fmt.Sprintf("/subscription/cost?from=%s&to=%s&user_id=%s", from, to, user.String())
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Code error: got %d, want %d", rr.Code, http.StatusOK)
		}

		var total int
		err := json.Unmarshal(rr.Body.Bytes(), &total)
		if err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		expected := 2280
		if total != expected {
			t.Errorf("expected got %v, want %d", total, expected)
		}
	})

	t.Run("missing date params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/subscription/cost", nil)
		rr := httptest.NewRecorder()
		api.r.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for missing params, got %d", rr.Code)
		}
	})
}
