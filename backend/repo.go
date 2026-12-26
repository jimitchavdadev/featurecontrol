package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrFlagNotFound = errors.New("flag not found")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) InitSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS feature_flags (
			id BIGSERIAL PRIMARY KEY,
			flag_key TEXT UNIQUE NOT NULL,
			description TEXT NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT TRUE,
			rollout_pct INT NOT NULL DEFAULT 50 CHECK (rollout_pct >= 0 AND rollout_pct <= 100),
			target_segment TEXT NOT NULL DEFAULT 'ALL'
		);
		CREATE TABLE IF NOT EXISTS flag_audit_log (
			id BIGSERIAL PRIMARY KEY,
			flag_key TEXT NOT NULL,
			action TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_flag_audit_created ON flag_audit_log (id DESC);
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

func (s *Store) Overview(ctx context.Context, search string) ([]FeatureFlag, []AuditEntry, error) {
	query := `SELECT id, flag_key, description, enabled, rollout_pct, target_segment FROM feature_flags`
	var args []any
	if q := strings.TrimSpace(search); q != "" {
		query += ` WHERE LOWER(flag_key) LIKE $1 OR LOWER(description) LIKE $1 OR LOWER(target_segment) LIKE $1`
		args = append(args, "%"+strings.ToLower(q)+"%")
	}
	query += ` ORDER BY id ASC`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	flags := make([]FeatureFlag, 0)
	for rows.Next() {
		var f FeatureFlag
		if err := rows.Scan(&f.ID, &f.FlagKey, &f.Description, &f.Enabled, &f.RolloutPct, &f.TargetSegment); err != nil {
			return nil, nil, err
		}
		flags = append(flags, f)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	auditRows, err := s.pool.Query(ctx, `SELECT flag_key, action, created_at FROM flag_audit_log ORDER BY id DESC LIMIT 15`)
	if err != nil {
		return nil, nil, err
	}
	defer auditRows.Close()
	audits := make([]AuditEntry, 0)
	for auditRows.Next() {
		var a AuditEntry
		var ts time.Time
		if err := auditRows.Scan(&a.FlagKey, &a.Action, &ts); err != nil {
			return nil, nil, err
		}
		a.CreatedAt = ts.UTC().Format(time.RFC3339)
		audits = append(audits, a)
	}
	return flags, audits, auditRows.Err()
}

func (s *Store) UpsertFlag(ctx context.Context, in FlagInput) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx,
		`INSERT INTO feature_flags (flag_key, description, enabled, rollout_pct, target_segment)
		 VALUES ($1, $2, TRUE, $3, $4)
		 ON CONFLICT (flag_key) DO UPDATE SET
		   description = EXCLUDED.description,
		   rollout_pct = EXCLUDED.rollout_pct,
		   target_segment = EXCLUDED.target_segment,
		   enabled = TRUE
		 RETURNING id`,
		in.FlagKey, in.Description, in.RolloutPct, in.TargetSegment,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	action := fmt.Sprintf("UPSERTED_%d_PCT_%s", in.RolloutPct, in.TargetSegment)
	if _, err := tx.Exec(ctx, `INSERT INTO flag_audit_log (flag_key, action) VALUES ($1, $2)`, in.FlagKey, action); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func (s *Store) ToggleKillSwitch(ctx context.Context, id int64) (FeatureFlag, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return FeatureFlag{}, err
	}
	defer tx.Rollback(ctx)
	var f FeatureFlag
	err = tx.QueryRow(ctx,
		`UPDATE feature_flags SET enabled = NOT enabled WHERE id = $1
		 RETURNING id, flag_key, description, enabled, rollout_pct, target_segment`,
		id,
	).Scan(&f.ID, &f.FlagKey, &f.Description, &f.Enabled, &f.RolloutPct, &f.TargetSegment)
	if errors.Is(err, pgx.ErrNoRows) {
		return FeatureFlag{}, ErrFlagNotFound
	}
	if err != nil {
		return FeatureFlag{}, err
	}
	act := "KILLED"
	if f.Enabled {
		act = "RE_ENABLED"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO flag_audit_log (flag_key, action) VALUES ($1, $2)`, f.FlagKey, act); err != nil {
		return FeatureFlag{}, err
	}
	return f, tx.Commit(ctx)
}

func (s *Store) DeleteFlag(ctx context.Context, id int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var fk string
	err = tx.QueryRow(ctx, `DELETE FROM feature_flags WHERE id = $1 RETURNING flag_key`, id).Scan(&fk)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrFlagNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO flag_audit_log (flag_key, action) VALUES ($1, 'DELETED')`, fk); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) GetByKey(ctx context.Context, key string) (FeatureFlag, error) {
	var f FeatureFlag
	err := s.pool.QueryRow(ctx,
		`SELECT id, flag_key, description, enabled, rollout_pct, target_segment FROM feature_flags WHERE flag_key = $1`, key,
	).Scan(&f.ID, &f.FlagKey, &f.Description, &f.Enabled, &f.RolloutPct, &f.TargetSegment)
	if errors.Is(err, pgx.ErrNoRows) {
		return FeatureFlag{}, ErrFlagNotFound
	}
	return f, err
}
