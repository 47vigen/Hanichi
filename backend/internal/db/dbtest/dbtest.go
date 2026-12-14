// Package dbtest gives integration tests a private, fully migrated Postgres database.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichishi/backend/internal/db"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

// New creates a throwaway database on the server named by TEST_DATABASE_URL (or DATABASE_URL),
// migrates it, and drops it when the test ends. The test is skipped when no server is reachable.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		base = os.Getenv("DATABASE_URL")
	}
	if base == "" {
		t.Skip("set TEST_DATABASE_URL (or DATABASE_URL) to run database tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, base)
	if err == nil {
		err = admin.Ping(ctx)
	}
	if err != nil {
		t.Skipf("database not reachable: %v", err)
	}
	t.Cleanup(admin.Close)

	var rnd [6]byte
	_, _ = rand.Read(rnd[:])
	name := "hn_test_" + hex.EncodeToString(rnd[:])
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	pool, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

// User inserts a user and returns its id.
func User(t *testing.T, q *sqlc.Queries, email string) uuid.UUID {
	t.Helper()
	u, err := q.CreateUser(context.Background(), sqlc.CreateUserParams{Email: email, Name: "Test", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}
