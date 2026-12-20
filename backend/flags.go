package main

import (
	"hash/fnv"
	"strings"
)

type FeatureFlag struct {
	ID            int64  `json:"id"`
	FlagKey       string `json:"flag_key"`
	Description   string `json:"description"`
	Enabled       bool   `json:"enabled"`
	RolloutPct    int    `json:"rollout_pct"`
	TargetSegment string `json:"target_segment"`
}

func EvaluateFlagForUser(flag FeatureFlag, userKey, segment string) (bool, string) {
	if !flag.Enabled {
		return false, "KILL_SWITCH_OFF"
	}
	if flag.TargetSegment != "" && flag.TargetSegment != "ALL" && strings.EqualFold(flag.TargetSegment, segment) {
		return true, "TARGET_SEGMENT_MATCH"
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(flag.FlagKey + ":" + userKey))
	bucket := int(h.Sum32() % 100)
	if bucket < flag.RolloutPct {
		return true, "PERCENTAGE_ROLLOUT"
	}
	return false, "CONTROL_BUCKET"
}
