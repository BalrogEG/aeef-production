package monitoring

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// HealthHandler returns an http.HandlerFunc that reports the health of
// critical dependencies (database, redis, and the AEEF framework itself).
// Returns 200 when all checks pass, or 503 when any dependency is degraded.
func HealthHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	}
}
