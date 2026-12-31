<script>
  import { onMount } from 'svelte';
  import { Box, Toggle, Button, toast } from '@chrissnell/chonky-ui';
  import { api } from '../lib/api.js';

  let loading = $state(true);
  let saving = $state(false);
  let failed = $state(false);
  let filterDAPNET = $state(true);
  let ignoreStations = $state(false);
  let callsigns = $state('');

  async function load() {
    loading = true;
    failed = false;
    try {
      const c = await api.get('/preferences/receive-filters');
      filterDAPNET = c.filter_dapnet;
      ignoreStations = c.ignore_stations;
      callsigns = (c.callsigns ?? []).join('\n');
    } catch { failed = true; }
    finally { loading = false; }
  }
  onMount(load);

  async function save() {
    saving = true;
    try {
      const c = await api.put('/preferences/receive-filters', {
        filter_dapnet: filterDAPNET,
        ignore_stations: ignoreStations,
        callsigns: callsigns.split(/[\s,;]+/).filter(Boolean).map(c => c.toUpperCase()),
      });
      callsigns = c.callsigns.join('\n');
      toast('Receive filters saved. Active immediately.', 'success');
    } catch (e) { toast(`Could not save receive filters: ${e.message}`, 'error'); }
    finally { saving = false; }
  }
</script>

<Box title="Receive filters">
  {#if loading}
    <p class="hint">Loading receive filters…</p>
  {:else if failed}
    <p class="hint" role="alert">Could not load receive filters.</p>
    <Button onclick={load}>Retry</Button>
  {:else}
    <Toggle checked={filterDAPNET} onCheckedChange={v => filterDAPNET = v}
      label="Filter DAPNET / POCSAG" disabled={saving} />
    <p class="hint">On by default. Turn off to inspect new DAPNET/POCSAG traffic in local logs and on the map. Automatic forwarding, digipeating, replies and ACKs stay blocked for this traffic. The filter matches these words in packet content, including ordinary messages discussing them.</p>
    <Toggle checked={ignoreStations} onCheckedChange={v => ignoreStations = v}
      label="Ignore APRS stations" disabled={saving} />
    <p class="hint">Drops matching sources from RF/KISS and APRS-IS before local processing or forwarding. A bare call (DL0GY) matches every SSID; DL0GY-13 matches only that station. Also checks the original sender inside third-party packets. Digipeater-path mentions do not match.</p>
    <label for="receive-ignored-calls">Ignored source callsigns</label>
    <textarea id="receive-ignored-calls" bind:value={callsigns} rows="4" disabled={saving}
      spellcheck="false" autocomplete="off" placeholder="DL0GY&#10;N0CALL-7"></textarea>
    <p class="hint">Separate calls with a new line or comma. Independent of Messaging's blocked-call list. Existing map/log records are hidden without deleting history; discarded packets cannot be recovered. An ignored source stays hidden even when the DAPNET filter is off.</p>
    <Button variant="primary" onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save receive filters'}</Button>
    <p class="hint">Changes apply after saving, without restarting Graywolf or KISS.</p>
  {/if}
</Box>

<style>
  .hint { margin: 8px 0 16px; font-size: 13px; line-height: 1.45; color: var(--text-muted); }
  label { display: block; font-size: 13px; font-weight: 600; margin-bottom: 6px; }
  textarea { box-sizing: border-box; width: 100%; max-width: 460px; padding: 8px; border: 1px solid var(--border-color); border-radius: 4px; background: var(--bg-primary); color: var(--text-primary); font-family: var(--font-mono, monospace); text-transform: uppercase; resize: vertical; }
</style>
