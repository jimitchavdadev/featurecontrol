package main

import (
	"errors"
	"hash/fnv"
	"regexp"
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

type FlagInput struct {
	FlagKey       string `json:"flag_key"`
	Description   string `json:"description"`
	RolloutPct    int    `json:"rollout_pct"`
	TargetSegment string `json:"target_segment"`
}

type AuditEntry struct {
	FlagKey   string `json:"flag_key"`
	Action    string `json:"action"`
	CreatedAt string `json:"created_at,omitempty"`
}

var flagKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

func ValidateFlagInput(in *FlagInput) error {
	in.FlagKey = strings.TrimSpace(in.FlagKey)
	in.Description = strings.TrimSpace(in.Description)
	in.TargetSegment = strings.ToUpper(strings.TrimSpace(in.TargetSegment))
	if !flagKeyPattern.MatchString(in.FlagKey) {
		return errors.New("flag_key must be 2-64 lowercase alphanumeric, '_' or '-' characters")
	}
	if len(in.Description) < 3 || len(in.Description) > 240 {
		return errors.New("description must be 3-240 characters")
	}
	if in.RolloutPct < 0 || in.RolloutPct > 100 {
		return errors.New("rollout_pct must be between 0 and 100")
	}
	if in.TargetSegment == "" {
		in.TargetSegment = "ALL"
	}
	return nil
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
