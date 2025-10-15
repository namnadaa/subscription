package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"subscription/pkg/storage"
	"subscription/pkg/storage/postgres"
	"time"

	"github.com/gofrs/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v4"

	httpSwagger "github.com/swaggo/http-swagger"
)

// API handles HTTP requests and routes.
type API struct {
	r  *mux.Router
	db storage.Storage
}

// New creates and initializes a new API instance.
func New(db storage.Storage) *API {
	api := API{}
	api.r = mux.NewRouter()
	api.db = db
	api.endpoints()
	return &api
}

// Router returns the request router.
func (api *API) Router() *mux.Router {
	return api.r
}

// Registration of API methods in the request router.
func (api *API) endpoints() {
	api.r.Use(api.headerMiddleWare)
	api.r.Use(api.loggingMiddleWare)
	api.r.HandleFunc("/subscription", api.createHandler).Methods(http.MethodPost)
	api.r.HandleFunc("/subscription/list", api.listHandler).Methods(http.MethodGet)
	api.r.HandleFunc("/subscription/cost", api.costHandler).Methods(http.MethodGet)
	api.r.HandleFunc("/subscription/{id}", api.getHandler).Methods(http.MethodGet)
	api.r.HandleFunc("/subscription/{id}", api.updateHandler).Methods(http.MethodPut)
	api.r.HandleFunc("/subscription/{id}", api.deleteHandler).Methods(http.MethodDelete)
	api.r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
}

// createHandler - creates a new subscription.
// @Summary      Create subscription
// @Description  Creates a new subscription entry
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body  storage.Subscription  true  "Subscription payload"
// @Success      200  {object}  storage.Subscription
// @Failure      400  {string}  string  "invalid input"
// @Failure      500  {string}  string  "internal error"
// @Router       /subscription [post]
func (api *API) createHandler(w http.ResponseWriter, r *http.Request) {
	var s storage.Subscription
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		slog.Error("createHandler: failed to decode JSON", "err", err)
		http.Error(w, "failed to decode response", http.StatusBadRequest)
		return
	}

	if s.UserID == uuid.Nil {
		slog.Error("createHandler: failed to get user_id", "err", err)
		http.Error(w, "invalid or missing user_id", http.StatusBadRequest)
		return
	}

	subs, err := api.db.Create(r.Context(), s)
	if err != nil {
		if errors.Is(err, postgres.ErrDuplicate) {
			slog.Warn("createHandler: duplicate subscription", "user_id", s.UserID, "service", s.ServiceName)
			http.Error(w, "duplicate subscription", http.StatusConflict)
			return
		}

		slog.Error("createHandler: failed to add subscription", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(subs)
	if err != nil {
		slog.Error("createHandler: failed to encode JSON", "err", err)
		http.Error(w, "failed to encode responce", http.StatusBadRequest)
		return
	}
}

// getHandler - returns the subscription by id.
// @Summary      Get subscription
// @Description  Returns a subscription by ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path  int  true  "Subscription ID"
// @Success      200  {object}  storage.Subscription
// @Failure      400  {string}  string  "invalid id"
// @Failure      404  {string}  string  "not found"
// @Router       /subscription/{id} [get]
func (api *API) getHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	subID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || subID <= 0 {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	sub, err := api.db.Get(r.Context(), subID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("getHandler: subscription not found", "id", id, "err", err)
			http.Error(w, "subscription not found", http.StatusNotFound)
		} else {
			slog.Error("getHandler: failed to get subscription", "id", id, "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	err = json.NewEncoder(w).Encode(sub)
	if err != nil {
		slog.Error("getHandler: failed to encode JSON", "err", err)
		http.Error(w, "failed to encode response", http.StatusBadRequest)
		return
	}
}

// updateHandler - updates a subscription.
// @Summary      Update subscription
// @Description  Updates an existing subscription by ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id            path  int                    true  "Subscription ID"
// @Param        subscription  body  storage.Subscription   true  "Subscription payload"
// @Success      200  {object}  storage.Subscription
// @Failure      400  {string}  string  "invalid input"
// @Failure      500  {string}  string  "internal error"
// @Router       /subscription/{id} [put]
func (api *API) updateHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	subID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || subID <= 0 {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	var s storage.Subscription
	err = json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		slog.Error("updateHandler: failed to decode JSON", "err", err)
		http.Error(w, "failed to decode response", http.StatusBadRequest)
		return
	}
	s.ID = subID

	subs, err := api.db.Update(r.Context(), s)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("updateHandler: subscription not found", "id", id, "err", err)
			http.Error(w, "subscription not found", http.StatusNotFound)
		} else {
			slog.Error("updateHandler: failed to updates subscription", "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	err = json.NewEncoder(w).Encode(subs)
	if err != nil {
		slog.Error("updateHandler: failed to encode JSON", "err", err)
		http.Error(w, "failed to encode responce", http.StatusBadRequest)
		return
	}
}

// deleteHandler - delete a subscription.
// @Summary      Delete subscription
// @Description  Deletes a subscription by ID
// @Tags         subscriptions
// @Param        id   path  int  true  "Subscription ID"
// @Success      204  {string}  string  "no content"
// @Failure      400  {string}  string  "invalid id"
// @Failure      500  {string}  string  "internal error"
// @Router       /subscription/{id} [delete]
func (api *API) deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	subID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || subID <= 0 {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	err = api.db.Delete(r.Context(), subID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			slog.Warn("deleteHandler: subscription not found", "id", id, "err", err)
			http.Error(w, "subscription not found", http.StatusNotFound)
		} else {
			slog.Error("deleteHandler: failed to delete subscription", "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
}

// listHandler - returns the list of subscriptions.
// @Summary      List subscriptions
// @Description  Returns subscriptions with optional filters and pagination
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query  string  false  "Filter by user UUID"
// @Param        service_name  query  string  false  "Filter by service name"
// @Param        limit         query  int     false  "Limit (default 10)"
// @Param        offset        query  int     false  "Offset (default 0)"
// @Success      200  {array}   storage.Subscription
// @Failure      500  {string}   string  "internal error"
// @Router       /subscription/list [get]
func (api *API) listHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l < 0 {
			http.Error(w, "invalid limit format", http.StatusBadRequest)
			return
		}
		limit = l
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err != nil || o < 0 {
			http.Error(w, "invalid offset format", http.StatusBadRequest)
			return
		}
		offset = o
	}

	subs, err := api.db.List(r.Context(), userID, serviceName, limit, offset)
	if err != nil {
		slog.Error("listHandler: failed to get list subscriptions", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(subs)
	if err != nil {
		slog.Error("listHandler: failed to encode JSON", "err", err)
		http.Error(w, "failed to encode response", http.StatusBadRequest)
		return
	}
}

// costHandler - returns the total cost for subscriptions.
// @Summary      Total cost
// @Description  Calculates total subscription cost for selected period, with optional filters
// @Tags         subscriptions
// @Produce      json
// @Param        from          query  string  true   "From month (YYYY-MM)"
// @Param        to            query  string  true   "To month (YYYY-MM)"
// @Param        user_id       query  string  false  "Filter by user UUID"
// @Param        service_name  query  string  false  "Filter by service name"
// @Success      200  {object}  map[string]int
// @Failure      400  {string}  string  "invalid period"
// @Failure      500  {string}  string  "internal error"
// @Router       /subscription/cost [get]
func (api *API) costHandler(w http.ResponseWriter, r *http.Request) {
	fromSrt := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	if fromSrt == "" || toStr == "" {
		http.Error(w, "missing date range parameters (from, to)", http.StatusBadRequest)
		return
	}

	from, err := time.Parse("2006-01-02", fromSrt)
	if err != nil {
		slog.Error("costHandler: failed to parse time", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		slog.Error("costHandler: failed to parse time", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	total, err := api.db.TotalCost(r.Context(), from, to, userID, serviceName)
	if err != nil {
		slog.Error("costHandler: failed to get cost subscriptions", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(total)
	if err != nil {
		slog.Error("costHandler: failed to encode JSON", "err", err)
		http.Error(w, "failed to encode response", http.StatusBadRequest)
		return
	}
}
