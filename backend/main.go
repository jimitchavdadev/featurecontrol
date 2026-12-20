package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool *pgxpool.Pool
}

func (s *Server) initSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS feature_flags (
			id BIGSERIAL PRIMARY KEY,
			flag_key TEXT UNIQUE NOT NULL,
			description TEXT NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT TRUE,
			rollout_pct INT NOT NULL DEFAULT 50,
			target_segment TEXT NOT NULL DEFAULT 'ALL'
		);
		CREATE TABLE IF NOT EXISTS flag_audit_log (
			id BIGSERIAL PRIMARY KEY,
			flag_key TEXT NOT NULL,
			action TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return err
	}
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM feature_flags`).Scan(&count); err == nil && count == 0 {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO feature_flags (flag_key, description, enabled, rollout_pct, target_segment) VALUES
			('new_checkout_v2', 'Progressive rollout of Stripe PaymentElement v2', TRUE, 25, 'BETA'),
			('ai_search_rerank', 'Vector reranking in catalog search', TRUE, 100, 'ALL')
		`)
		_, _ = s.pool.Exec(ctx, `INSERT INTO flag_audit_log (flag_key, action) VALUES ('new_checkout_v2', 'CREATED_25_PCT')`)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	var count int
	_ = s.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM feature_flags`).Scan(&count)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "featurecontrol-api", "flags": count})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	rows, err := s.pool.Query(r.Context(), `SELECT id, flag_key, description, enabled, rollout_pct, target_segment FROM feature_flags ORDER BY id ASC`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	flags := make([]FeatureFlag, 0)
	for rows.Next() {
		var f FeatureFlag
		if err := rows.Scan(&f.ID, &f.FlagKey, &f.Description, &f.Enabled, &f.RolloutPct, &f.TargetSegment); err == nil {
			flags = append(flags, f)
		}
	}
	auditRows, _ := s.pool.Query(r.Context(), `SELECT flag_key, action FROM flag_audit_log ORDER BY id DESC LIMIT 10`)
	audits := make([]map[string]string, 0)
	if auditRows != nil {
		defer auditRows.Close()
		for auditRows.Next() {
			var fk, act string
			if err := auditRows.Scan(&fk, &act); err == nil {
				audits = append(audits, map[string]string{"flag_key": fk, "action": act})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"flags": flags, "audits": audits})
}

func (s *Server) handleCreateFlag(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	var body struct {
		FlagKey       string `json:"flag_key"`
		Description   string `json:"description"`
		RolloutPct    int    `json:"rollout_pct"`
		TargetSegment string `json:"target_segment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var id int64
	err := s.pool.QueryRow(r.Context(),
		`INSERT INTO feature_flags (flag_key, description, enabled, rollout_pct, target_segment) VALUES ($1, $2, TRUE, $3, $4)
		 ON CONFLICT (flag_key) DO UPDATE SET rollout_pct = EXCLUDED.rollout_pct, enabled = TRUE RETURNING id`,
		body.FlagKey, body.Description, body.RolloutPct, body.TargetSegment,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_, _ = s.pool.Exec(r.Context(), `INSERT INTO flag_audit_log (flag_key, action) VALUES ($1, 'UPSERTED_FLAG')`, body.FlagKey)
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "flag_key": body.FlagKey})
}

func (s *Server) handleKillSwitch(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid path"})
		return
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var fk string
	err = s.pool.QueryRow(r.Context(), `UPDATE feature_flags SET enabled = NOT enabled WHERE id = $1 RETURNING flag_key`, id).Scan(&fk)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_, _ = s.pool.Exec(r.Context(), `INSERT INTO flag_audit_log (flag_key, action) VALUES ($1, 'TOGGLED_KILL_SWITCH')`, fk)
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "flag_key": fk})
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	fk := r.URL.Query().Get("flag_key")
	uk := r.URL.Query().Get("user_key")
	seg := r.URL.Query().Get("segment")
	var f FeatureFlag
	err := s.pool.QueryRow(r.Context(), `SELECT id, flag_key, description, enabled, rollout_pct, target_segment FROM feature_flags WHERE flag_key = $1`, fk).
		Scan(&f.ID, &f.FlagKey, &f.Description, &f.Enabled, &f.RolloutPct, &f.TargetSegment)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "flag not found"})
		return
	}
	active, reason := EvaluateFlagForUser(f, uk, seg)
	writeJSON(w, http.StatusOK, map[string]any{"flag_key": fk, "enabled": active, "reason": reason})
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://featurecontrol:featurecontrol_dev_password@127.0.0.1:16206/featurecontrol?sslmode=disable"
	}
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "14806"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer pool.Close()
	srv := &Server{pool: pool}
	if err := srv.initSchema(ctx); err != nil {
		log.Fatalf("schema error: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", srv.handleHealth)
	mux.HandleFunc("/api/flags/overview", srv.handleOverview)
	mux.HandleFunc("/api/flags", srv.handleCreateFlag)
	mux.HandleFunc("/api/flags/evaluate", srv.handleEvaluate)
	mux.HandleFunc("/api/flags/", srv.handleKillSwitch)

	log.Printf("FeatureControl API listening on 127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, mux))
}
