import type { AuditEntry, EvalResult, Flag, FlagInput } from './types';

const API_URL = import.meta.env.VITE_API_URL || 'http://127.0.0.1:14806';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
    ...init,
  });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) {
    throw new Error(data?.error || `HTTP ${res.status}`);
  }
  return data as T;
}

export function fetchOverview(search = ''): Promise<{ flags: Flag[]; audits: AuditEntry[] }> {
  const qs = search.trim() ? `?search=${encodeURIComponent(search.trim())}` : '';
  return request<{ flags: Flag[]; audits: AuditEntry[] }>(`/api/flags/overview${qs}`);
}

export function upsertFlag(input: FlagInput): Promise<{ id: number; flag_key: string; rollout_pct: number }> {
  return request('/api/flags', { method: 'POST', body: JSON.stringify(input) });
}

export function toggleKillSwitch(id: number): Promise<Flag> {
  return request<Flag>(`/api/flags/${id}/toggle`, { method: 'POST' });
}

export function deleteFlag(id: number): Promise<{ deleted: number }> {
  return request<{ deleted: number }>(`/api/flags/${id}`, { method: 'DELETE' });
}

export function evaluateFlag(flagKey: string, userKey: string, segment: string): Promise<EvalResult> {
  const params = new URLSearchParams({ flag_key: flagKey, user_key: userKey, segment });
  return request<EvalResult>(`/api/flags/evaluate?${params.toString()}`);
}
