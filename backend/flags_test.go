package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestEvaluateFlagForUser(t *testing.T) {
	flag := FeatureFlag{FlagKey: "new_checkout", Enabled: true, RolloutPct: 50, TargetSegment: "BETA"}
	if on, reason := EvaluateFlagForUser(flag, "user-1", "BETA"); !on || reason != "TARGET_SEGMENT_MATCH" {
		t.Fatalf("expected BETA target match, got %v %s", on, reason)
	}
	flag.Enabled = false
	if on, reason := EvaluateFlagForUser(flag, "user-1", "BETA"); on || reason != "KILL_SWITCH_OFF" {
		t.Fatalf("expected kill switch off, got %v %s", on, reason)
	}
	full := FeatureFlag{FlagKey: "always_on", Enabled: true, RolloutPct: 100, TargetSegment: "ALL"}
	if on, reason := EvaluateFlagForUser(full, "user-42", "FREE"); !on || reason != "PERCENTAGE_ROLLOUT" {
		t.Fatalf("expected 100%% rollout match, got %v %s", on, reason)
	}
}

func TestValidateFlagInput(t *testing.T) {
	in := FlagInput{FlagKey: "bad key!", Description: "ok", RolloutPct: 101}
	if err := ValidateFlagInput(&in); err == nil {
		t.Fatalf("expected validation error")
	}
	ok := FlagInput{FlagKey: "checkout_v3", Description: "New checkout flow", RolloutPct: 50, TargetSegment: " beta "}
	if err := ValidateFlagInput(&ok); err != nil || ok.TargetSegment != "BETA" {
		t.Fatalf("expected valid normalized input, got err=%v in=%+v", err, ok)
	}
}

func TestPostgresFlagsIntegration(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://featurecontrol:featurecontrol_dev_password@127.0.0.1:16206/featurecontrol?sslmode=disable"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("pgxpool: %v", err)
	}
	defer pool.Close()
	store := NewStore(pool)
	if err := store.InitSchema(ctx); err != nil {
		t.Fatalf("InitSchema: %v", err)
	}
	srv := &Server{store: store, allowedOrigins: parseOrigins("*")}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	// Create flag
	res, err := http.Post(ts.URL+"/api/flags", "application/json",
		bytes.NewBufferString(`{"flag_key":"int_test_flag","description":"Integration test flag","rollout_pct":100,"target_segment":"PRO"}`))
	if err != nil || res.StatusCode != http.StatusCreated {
		t.Fatalf("create failed: status=%v err=%v", res.StatusCode, err)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	idStr := strconv.FormatInt(created.ID, 10)

	// Evaluate
	res, _ = http.Get(ts.URL + "/api/flags/evaluate?flag_key=int_test_flag&user_key=u1&segment=PRO")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("evaluate failed: %d", res.StatusCode)
	}
	res.Body.Close()

	// Toggle kill switch
	res, _ = http.Post(ts.URL+"/api/flags/"+idStr+"/toggle", "application/json", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("toggle failed: %d", res.StatusCode)
	}
	res.Body.Close()

	// Toggle missing ID returns 404
	res, _ = http.Post(ts.URL+"/api/flags/99999999/toggle", "application/json", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on missing id, got %d", res.StatusCode)
	}
	res.Body.Close()

	// Delete cleanup
	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/flags/"+idStr, nil)
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("delete failed: %d", res.StatusCode)
	}
	res.Body.Close()
}
