<script lang="ts">
  import { onMount } from 'svelte';

  const API_URL = 'http://127.0.0.1:14806';

  interface Flag {
    id: number;
    flag_key: string;
    description: string;
    enabled: boolean;
    rollout_pct: number;
    target_segment: string;
  }

  let flags: Flag[] = $state([]);
  let audits: Array<{ flag_key: string; action: string }> = $state([]);
  let statusMsg = $state('');

  let flagKey = $state('billing_v3_ui');
  let description = $state('Progressive rollout for billing v3');
  let rolloutPct = $state(40);
  let targetSegment = $state('ENTERPRISE');

  async function refresh() {
    const res = await fetch(`${API_URL}/api/flags/overview`);
    const body = await res.json();
    flags = body.flags;
    audits = body.audits;
  }

  async function createFlag(e: Event) {
    e.preventDefault();
    const res = await fetch(`${API_URL}/api/flags`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        flag_key: flagKey,
        description,
        rollout_pct: Number(rolloutPct),
        target_segment: targetSegment
      })
    });
    if (res.ok) {
      statusMsg = `Flag ${flagKey} saved at ${rolloutPct}% rollout.`;
      await refresh();
    }
  }

  async function toggleKill(id: number) {
    const res = await fetch(`${API_URL}/api/flags/${id}/toggle`, { method: 'POST' });
    if (res.ok) {
      statusMsg = `Kill switch toggled for flag #${id}.`;
      await refresh();
    }
  }

  onMount(refresh);
</script>

<main style="max-width:1200px;margin:0 auto;padding:24px;">
  <header style="margin-bottom:24px;">
    <h1 style="margin:0;color:#a855f7;font-size:28px;">FeatureControl</h1>
    <p style="margin:4px 0 0;color:#94a3b8;">Flag Registry, Targeting Rules, Progressive Rollout &amp; Kill Switch</p>
  </header>

  {#if statusMsg}
    <div style="padding:10px 14px;background:#1e293b;border-left:4px solid #a855f7;border-radius:6px;margin-bottom:16px;">
      {statusMsg}
    </div>
  {/if}

  <section style="display:grid;grid-template-columns:1.7fr 1fr;gap:20px;margin-bottom:24px;">
    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <h2 style="margin:0 0 12px;font-size:18px;">Feature Flag Registry</h2>
      <table style="width:100%;border-collapse:collapse;font-size:14px;">
        <thead>
          <tr style="text-align:left;color:#94a3b8;border-bottom:1px solid #1f2937;">
            <th style="padding:8px;">Key</th>
            <th style="padding:8px;">Rollout</th>
            <th style="padding:8px;">Segment</th>
            <th style="padding:8px;">State</th>
            <th style="padding:8px;">Kill Switch</th>
          </tr>
        </thead>
        <tbody>
          {#each flags as f}
            <tr style="border-bottom:1px solid #1e293b;">
              <td style="padding:8px;font-weight:700;">{f.flag_key}</td>
              <td style="padding:8px;">{f.rollout_pct}%</td>
              <td style="padding:8px;">{f.target_segment}</td>
              <td style="padding:8px;color:{f.enabled ? '#34d399' : '#f87171'};font-weight:700;">{f.enabled ? 'ENABLED' : 'KILLED'}</td>
              <td style="padding:8px;">
                <button onclick={() => toggleKill(f.id)} style="padding:4px 10px;border-radius:6px;border:none;background:#dc2626;color:white;font-weight:700;cursor:pointer;">
                  Toggle
                </button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>

    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <h2 style="margin:0 0 12px;font-size:18px;">Create / Update Flag</h2>
      <form onsubmit={createFlag} style="display:flex;flex-direction:column;gap:10px;">
        <input bind:value={flagKey} placeholder="Flag Key" style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input bind:value={description} placeholder="Description" style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input type="number" min="0" max="100" bind:value={rolloutPct} placeholder="Rollout %" style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input bind:value={targetSegment} placeholder="Segment" style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <button type="submit" style="padding:10px;border-radius:8px;border:none;background:#a855f7;color:white;font-weight:700;cursor:pointer;">
          Save Flag
        </button>
      </form>
    </div>
  </section>

  <section style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
    <h2 style="margin:0 0 12px;font-size:18px;">Audit Log</h2>
    {#each audits as a}
      <div style="padding:6px 0;border-bottom:1px solid #1e293b;font-size:13px;">
        <strong>{a.flag_key}</strong> — {a.action}
      </div>
    {/each}
  </section>
</main>
