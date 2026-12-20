package main

import "testing"

func TestEvaluateFlagForUser(t *testing.T) {
	flag := FeatureFlag{FlagKey: "new_checkout", Enabled: true, RolloutPct: 50, TargetSegment: "BETA"}
	if on, reason := EvaluateFlagForUser(flag, "user-1", "BETA"); !on || reason != "TARGET_SEGMENT_MATCH" {
		t.Fatalf("expected BETA target match, got %v %s", on, reason)
	}
	flag.Enabled = false
	if on, reason := EvaluateFlagForUser(flag, "user-1", "BETA"); on || reason != "KILL_SWITCH_OFF" {
		t.Fatalf("expected kill switch off, got %v %s", on, reason)
	}
}
