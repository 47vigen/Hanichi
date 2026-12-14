// Package health reports liveness and database reachability.
package health

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
)

type HealthHandler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{pool: pool}
}

func (h *HealthHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	dbStatus := api.HealthDatabaseOk
	if err := h.pool.Ping(ctx); err != nil {
		dbStatus = api.HealthDatabaseDown
	}
	return api.GetHealth200JSONResponse{Status: api.HealthStatusOk, Database: dbStatus}, nil
}
