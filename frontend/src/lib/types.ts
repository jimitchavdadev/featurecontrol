export interface Flag {
  id: number;
  flag_key: string;
  description: string;
  enabled: boolean;
  rollout_pct: number;
  target_segment: string;
}

export interface AuditEntry {
  flag_key: string;
  action: string;
  created_at?: string;
}

export interface FlagInput {
  flag_key: string;
  description: string;
  rollout_pct: number;
  target_segment: string;
}

export interface EvalResult {
  flag_key: string;
  enabled: boolean;
  reason: string;
}
