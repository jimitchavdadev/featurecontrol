package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	store          *Store
	allowedOrigins map[string]bool
}

func parseOrigins(raw string) map[string]bool {
	out := make(map[string]bool)
	for _, p := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(p); s != "" {
			out[s] = true
		}
	}
	return out
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.withCORS(s.handleHealth))
	mux.HandleFunc("/api/flags/overview", s.withCORS(s.handleOverview))
	mux.HandleFunc("/api/flags/evaluate", s.withCORS(s.handleEvaluate))
	mux.HandleFunc("/api/flags", s.withCORS(s.handleCreateFlag))
	mux.HandleFunc("/api/flags/", s.withCORS(s.handleFlagByID))
	return mux
}

func (s *Server) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if s.allowedOrigins["*"] {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" && s.allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := s.store.pool.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "database": "unreachable"})
		return
	}
	flags, _, err := s.store.Overview(r.Context(), "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query flags"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "featurecontrol-api", "database": "connected", "flags": len(flags)})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	flags, audits, err := s.store.Overview(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"flags": flags, "audits": audits})
}

func (s *Server) handleCreateFlag(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body FlagInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}
	if err := ValidateFlagInput(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	id, err := s.store.UpsertFlag(r.Context(), body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "flag_key": body.FlagKey, "rollout_pct": body.RolloutPct})
}

func (s *Server) handleFlagByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 4 && parts[3] == "toggle" && r.Method == http.MethodPost {
		id, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid flag id"})
			return
		}
		f, err := s.store.ToggleKillSwitch(r.Context(), id)
		if errors.Is(err, ErrFlagNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, f)
		return
	}
	if len(parts) == 3 && r.Method == http.MethodDelete {
		id, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid flag id"})
			return
		}
		err = s.store.DeleteFlag(r.Context(), id)
		if errors.Is(err, ErrFlagNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	fk := strings.TrimSpace(r.URL.Query().Get("flag_key"))
	if fk == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "flag_key query parameter is required"})
		return
	}
	f, err := s.store.GetByKey(r.Context(), fk)
	if errors.Is(err, ErrFlagNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "flag not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	active, reason := EvaluateFlagForUser(f, r.URL.Query().Get("user_key"), r.URL.Query().Get("segment"))
	writeJSON(w, http.StatusOK, map[string]any{"flag_key": fk, "enabled": active, "reason": reason})
}
