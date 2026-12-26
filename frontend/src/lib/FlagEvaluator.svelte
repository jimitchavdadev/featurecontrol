<script lang="ts">
  import { evaluateFlag } from './api';
  import type { EvalResult, Flag } from './types';

  let { flags }: { flags: Flag[] } = $props();

  let evalKey = $state('new_checkout_v2');
  let userKey = $state('user-1042');
  let segment = $state('BETA');
  let result = $state<EvalResult | null>(null);
  let errorMsg = $state('');
  let busy = $state(false);

  $effect(() => {
    if (flags.length > 0 && !flags.some((f) => f.flag_key === evalKey)) {
      evalKey = flags[0].flag_key;
    }
  });

  async function runEval(e: Event) {
    e.preventDefault();
    busy = true;
    errorMsg = '';
    try {
      result = await evaluateFlag(evalKey, userKey, segment);
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Evaluation failed';
      result = null;
    } finally {
      busy = false;
    }
  }
</script>

<section class="panel" aria-labelledby="eval-title">
  <h2 id="eval-title">Live Flag Evaluator</h2>
  {#if errorMsg}<p class="alert-error" role="alert">{errorMsg}</p>{/if}
  <form class="form-grid" onsubmit={runEval}>
    <label class="field">
      <span>Flag Key</span>
      <select bind:value={evalKey} aria-label="Evaluate Flag Key">
        {#each flags as f}
          <option value={f.flag_key}>{f.flag_key}</option>
        {/each}
      </select>
    </label>
    <label class="field">
      <span>User Key</span>
      <input bind:value={userKey} required placeholder="user-1042" />
    </label>
    <label class="field">
      <span>User Segment</span>
      <input bind:value={segment} placeholder="BETA" />
    </label>
    <div>
      <button type="submit" class="btn-primary" disabled={busy || flags.length === 0}>
        {busy ? 'Evaluating...' : 'Evaluate Flag'}
      </button>
    </div>
  </form>
  {#if result}
    <div class="eval-result" role="status">
      <strong>{result.flag_key}</strong>:
      <span class={result.enabled ? 'text-ok' : 'text-bad'}>{result.enabled ? 'TRUE' : 'FALSE'}</span>
      <span class="muted">({result.reason})</span>
    </div>
  {/if}
</section>
