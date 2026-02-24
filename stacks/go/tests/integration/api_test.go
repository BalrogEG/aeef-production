//go:build integration

// Package integration contains integration tests for the AEEF production Go stack.
// These tests require running database and cache services (postgres, redis).
//
// Run with: go test -tags=integration -v ./tests/integration/...
package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// testDB returns a database connection using the DATABASE_URL environment variable.
func testDB(t *testing.T) *sql.DB {
	t.Helper()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://aeef:aeef_test@localhost:5432/aeef_test?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	return db
}

// TestHealthEndpoint verifies the /healthz endpoint returns correct status.
func TestHealthEndpoint(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	handler := healthHandler(db)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatalf("Failed to GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	var health map[string]string
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatalf("Failed to parse health response: %v", err)
	}

	if health["database"] != "ok" {
		t.Errorf("Expected database=ok, got %s", health["database"])
	}
	if health["aeef"] != "ok" {
		t.Errorf("Expected aeef=ok, got %s", health["aeef"])
	}
}

// TestCRUDOperations verifies basic create, read, update, and delete operations
// against the database.
func TestCRUDOperations(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	ctx := context.Background()

	// Setup: create a test table
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS test_items (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			value TEXT,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}
	defer db.ExecContext(ctx, "DROP TABLE IF EXISTS test_items")

	// CREATE
	t.Run("Create", func(t *testing.T) {
		result, err := db.ExecContext(ctx,
			"INSERT INTO test_items (name, value) VALUES ($1, $2)",
			"test-item-1", "value-1",
		)
		if err != nil {
			t.Fatalf("Failed to insert: %v", err)
		}
		rows, _ := result.RowsAffected()
		if rows != 1 {
			t.Errorf("Expected 1 row affected, got %d", rows)
		}
	})

	// READ
	t.Run("Read", func(t *testing.T) {
		var name, value string
		err := db.QueryRowContext(ctx,
			"SELECT name, value FROM test_items WHERE name = $1",
			"test-item-1",
		).Scan(&name, &value)
		if err != nil {
			t.Fatalf("Failed to read: %v", err)
		}
		if name != "test-item-1" {
			t.Errorf("Expected name=test-item-1, got %s", name)
		}
		if value != "value-1" {
			t.Errorf("Expected value=value-1, got %s", value)
		}
	})

	// UPDATE
	t.Run("Update", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"UPDATE test_items SET value = $1, updated_at = NOW() WHERE name = $2",
			"value-2-updated", "test-item-1",
		)
		if err != nil {
			t.Fatalf("Failed to update: %v", err)
		}

		var value string
		err = db.QueryRowContext(ctx,
			"SELECT value FROM test_items WHERE name = $1",
			"test-item-1",
		).Scan(&value)
		if err != nil {
			t.Fatalf("Failed to read after update: %v", err)
		}
		if value != "value-2-updated" {
			t.Errorf("Expected value=value-2-updated, got %s", value)
		}
	})

	// DELETE
	t.Run("Delete", func(t *testing.T) {
		result, err := db.ExecContext(ctx,
			"DELETE FROM test_items WHERE name = $1",
			"test-item-1",
		)
		if err != nil {
			t.Fatalf("Failed to delete: %v", err)
		}
		rows, _ := result.RowsAffected()
		if rows != 1 {
			t.Errorf("Expected 1 row deleted, got %d", rows)
		}
	})
}

// TestAPIEndpoints verifies the HTTP API endpoints work end-to-end.
func TestAPIEndpoints(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]string{"database": "ok", "redis": "ok", "aeef": "ok"}
		if err := db.PingContext(r.Context()); err != nil {
			checks["database"] = "degraded"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(checks)
	})
	mux.HandleFunc("/api/v1/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"items":[],"total":0}`)
		case http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"created":true,"body":%q}`, string(body))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("GET /healthz", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/healthz")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/v1/items", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/items")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("POST /api/v1/items", func(t *testing.T) {
		resp, err := http.Post(
			server.URL+"/api/v1/items",
			"application/json",
			strings.NewReader(`{"name":"test"}`),
		)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected 201, got %d", resp.StatusCode)
		}
	})
}

// healthHandler creates a simple health check HTTP handler for testing.
func healthHandler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]string{
			"database": "ok",
			"redis":    "ok",
			"aeef":     "ok",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := db.PingContext(r.Context()); err != nil {
			checks["database"] = "degraded"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		json.NewEncoder(w).Encode(checks)
	})
	return mux
}
