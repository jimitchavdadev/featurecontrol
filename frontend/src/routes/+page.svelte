<script lang="ts">
  import { onMount } from 'svelte';
  import { deleteFlag, fetchOverview, toggleKillSwitch, upsertFlag } from '$lib/api';
  import FlagEvaluator from '$lib/FlagEvaluator.svelte';
  import type { AuditEntry, Flag } from '$lib/types';

  let flags = $state<Flag[]>([]);
  let audits = $state<AuditEntry[]>([]);
  let loading = $state(true);
  let errorMsg = $state('');
  let statusMsg = $state('');
  let search = $state('');

  let flagKey = $state('');
  let description = $state('');
  let rolloutPct = $state(40);
  let targetSegment = $state('ENTERPRISE');
  let saving = $state(false);

  async function refresh() {
    loading = true;
    errorMsg = '';
    try {
      const body = await fetchOverview(search);
      flags = body.flags;
      audits = body.audits;
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Failed to load flags';
    } finally {
      loading = false;
    }
  }

  async function createFlag(e: Event) {
    e.preventDefault();
    saving = true;
    errorMsg = '';
    try {
      await upsertFlag({
        flag_key: flagKey,
        description,
        rollout_pct: Number(rolloutPct),
        target_segment: targetSegment,
      });
      statusMsg = `Flag ${flagKey} saved at ${rolloutPct}% rollout.`;
      flagKey = '';
      description = '';
      await refresh();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Failed to save flag';
    } finally {
      saving = false;
    }
  }

  async function toggleKill(id: number) {
    errorMsg = '';
    try {
      const updated = await toggleKillSwitch(id);
      statusMsg = `Kill switch toggled for ${updated.flag_key}: ${updated.enabled ? 'ENABLED' : 'KILLED'}.`;
      await refresh();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Failed to toggle kill switch';
    }
  }

  async function removeFlag(f: Flag) {
    errorMsg = '';
    try {
      await deleteFlag(f.id);
      statusMsg = `Deleted flag ${f.flag_key}.`;
      await refresh();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Failed to delete flag';
    }
  }

  onMount(refresh);
</script>

<main class="container">
  <header class="hero">
    <h1>FeatureControl</h1>
    <p class="muted">Flag Registry, Targeting Rules, Progressive Rollout &amp; Kill Switch</p>
  </header>

  {#if statusMsg}<div class="alert-ok" role="status">{statusMsg}</div>{/if}
  {#if errorMsg}<div class="alert-error" role="alert">{errorMsg}</div>{/if}

  <section class="grid-main">
    <div class="panel">
      <div class="panel-head">
        <h2>Feature Flag Registry</h2>
        <input bind:value={search} oninput={refresh} type="search" aria-label="Search flags" placeholder="Search flags..." />
      </div>
      {#if loading}
        <p class="muted">Loading flags...</p>
      {:else if flags.length === 0}
        <p class="muted">No feature flags match the current search.</p>
      {:else}
        <div class="table-wrap">
          <table>
            <thead>
              <tr><th>Key</th><th>Rollout</th><th>Segment</th><th>State</th><th>Actions</th></tr>
            </thead>
            <tbody>
              {#each flags as f}
                <tr>
                  <td>
                    <strong>{f.flag_key}</strong>
                    <div class="muted">{f.description}</div>
                  </td>
                  <td>{f.rollout_pct}%</td>
                  <td><code>{f.target_segment}</code></td>
                  <td class={f.enabled ? 'text-ok' : 'text-bad'}><strong>{f.enabled ? 'ENABLED' : 'KILLED'}</strong></td>
                  <td>
                    <div class="row-actions">
                      <button type="button" class="btn-danger" onclick={() => toggleKill(f.id)}>Toggle</button>
                      <button type="button" class="btn-secondary" onclick={() => removeFlag(f)}>Delete</button>
                    </div>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>

    <div class="panel">
      <h2>Create / Update Flag</h2>
      <form class="stack" onsubmit={createFlag}>
        <label class="field"><span>Flag Key</span><input bind:value={flagKey} required placeholder="e.g. billing_v3_ui" /></label>
        <label class="field"><span>Description</span><input bind:value={description} required placeholder="Progressive rollout for billing v3" /></label>
        <label class="field"><span>Rollout (%)</span><input type="number" min="0" max="100" bind:value={rolloutPct} required /></label>
        <label class="field"><span>Target Segment</span><input bind:value={targetSegment} placeholder="ENTERPRISE" /></label>
        <button type="submit" class="btn-primary" disabled={saving}>{saving ? 'Saving...' : 'Save Flag'}</button>
      </form>
    </div>
  </section>

  <FlagEvaluator {flags} />

  <section class="panel">
    <h2>Audit Log</h2>
    {#if audits.length === 0}
      <p class="muted">No audit events recorded.</p>
    {:else}
      {#each audits as a}
        <div class="audit-row"><strong>{a.flag_key}</strong> — {a.action}</div>
      {/each}
    {/if}
  </section>
</main>

<style>
  :global(*) { box-sizing: border-box; }
  :global(body) { margin: 0; background: #090d16; color: #e2e8f0; font-family: system-ui, sans-serif; }
  .container { max-width: 1120px; margin: 0 auto; padding: 1.5rem 1rem 3rem; display: flex; flex-direction: column; gap: 1.25rem; }
  .hero h1 { margin: 0; color: #a855f7; font-size: 1.75rem; }
  :global(.muted) { color: #94a3b8; font-size: 0.85rem; margin: 0.2rem 0 0; }
  .grid-main { display: grid; grid-template-columns: 1.6fr 1fr; gap: 1.25rem; }
  :global(.panel) { background: #111827; padding: 1rem 1.25rem; border-radius: 0.75rem; border: 1px solid #1f2937; min-width: 0; }
  .panel-head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 0.75rem; margin-bottom: 0.75rem; }
  :global(.panel h2) { margin: 0 0 0.75rem; font-size: 1.125rem; }
  .stack, :global(.field) { display: flex; flex-direction: column; gap: 0.4rem; font-size: 0.82rem; color: #cbd5e1; }
  :global(.form-grid) { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 0.75rem; align-items: end; }
  :global(input), :global(select) { padding: 0.5rem 0.65rem; border-radius: 0.4rem; background: #0f172a; color: #f8fafc; border: 1px solid #334155; font-size: 0.875rem; }
  :global(button) { padding: 0.48rem 0.85rem; border-radius: 0.4rem; border: none; font-weight: 700; font-size: 0.82rem; cursor: pointer; }
  :global(.btn-primary) { background: #9333ea; color: #ffffff; }
  :global(.btn-secondary) { background: #1e293b; color: #e2e8f0; border: 1px solid #334155; }
  :global(.btn-danger) { background: #dc2626; color: #ffffff; }
  .table-wrap { width: 100%; overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; font-size: 0.875rem; min-width: 540px; }
  th, td { text-align: left; padding: 0.6rem 0.5rem; border-bottom: 1px solid #1e293b; }
  th { color: #94a3b8; font-size: 0.78rem; text-transform: uppercase; }
  .row-actions { display: flex; gap: 0.4rem; }
  :global(.text-ok) { color: #34d399; }
  :global(.text-bad) { color: #f87171; }
  .alert-ok { padding: 0.65rem 0.9rem; background: #0f172a; border-left: 4px solid #a855f7; border-radius: 0.4rem; }
  :global(.alert-error) { padding: 0.65rem 0.9rem; background: #450a0a; border-left: 4px solid #f87171; color: #fecaca; border-radius: 0.4rem; }
  :global(.eval-result) { margin-top: 0.75rem; padding: 0.65rem 0.9rem; background: #0f172a; border-radius: 0.4rem; }
  .audit-row { padding: 0.45rem 0; border-bottom: 1px solid #1e293b; font-size: 0.85rem; }
  @media (max-width: 860px) { .grid-main { grid-template-columns: 1fr; } }
</style>
