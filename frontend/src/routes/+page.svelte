<script lang="ts">
  import { onMount } from 'svelte';

  const API_URL = 'http://127.0.0.1:14606';

  interface CustodyEvent {
    id: number;
    shipment_code: string;
    party_name: string;
    hub_location: string;
    temp_c: number;
    excursion_flag: boolean;
    signature_hash: string;
  }

  let events: CustodyEvent[] = $state([]);
  let totalEvents = $state(0);
  let excursions = $state(0);
  let statusMsg = $state('');
  let errorMsg = $state('');
  let filterCode = $state('');

  let shipmentCode = $state('SHP-BIO-701');
  let partyName = $state('Regional Pharma Hub');
  let hubLocation = $state('Zurich Cold Vault');
  let tempC = $state(3.8);
  let signatureHash = $state('sig-0xa44f');

  async function refresh() {
    errorMsg = '';
    try {
      const qs = filterCode.trim() ? `?shipment_code=${encodeURIComponent(filterCode.trim())}` : '';
      const res = await fetch(`${API_URL}/api/custody/overview${qs}`);
      if (!res.ok) throw new Error('Failed to load custody ledger');
      const body = await res.json();
      events = body.events;
      totalEvents = body.metrics.total_events;
      excursions = body.metrics.excursions;
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Network error';
    }
  }

  async function recordHandover(e: Event) {
    e.preventDefault();
    errorMsg = '';
    statusMsg = '';
    const res = await fetch(`${API_URL}/api/custody/handover`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        shipment_code: shipmentCode,
        party_name: partyName,
        hub_location: hubLocation,
        temp_c: Number(tempC),
        signature_hash: signatureHash
      })
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      errorMsg = body.error ?? 'Failed to record handover';
      return;
    }
    statusMsg = `Handover signed for ${shipmentCode} (Excursion: ${body.excursion_flag}).`;
    await refresh();
  }

  onMount(refresh);
</script>

<main style="max-width:1200px;margin:0 auto;padding:24px;">
  <header style="margin-bottom:24px;">
    <h1 style="margin:0;color:#67e8f9;font-size:28px;">ColdChain Network</h1>
    <p style="margin:4px 0 0;color:#94a3b8;">Multi-Party Chain-of-Custody, Handover Signatures &amp; Excursion Escalation</p>
  </header>

  {#if errorMsg}
    <div role="alert" style="padding:10px 14px;background:#450a0a;border-left:4px solid #ef4444;border-radius:6px;margin-bottom:16px;color:#fecaca;">
      {errorMsg}
    </div>
  {/if}
  {#if statusMsg}
    <div role="status" style="padding:10px 14px;background:#1e293b;border-left:4px solid #67e8f9;border-radius:6px;margin-bottom:16px;">
      {statusMsg}
    </div>
  {/if}

  <section style="display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:16px;margin-bottom:24px;">
    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <div style="color:#94a3b8;font-size:13px;">Chain-of-Custody Events</div>
      <div style="font-size:28px;font-weight:700;">{totalEvents}</div>
    </div>
    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <div style="color:#94a3b8;font-size:13px;">Temperature Excursions</div>
      <div style="font-size:28px;font-weight:700;color:#f87171;">{excursions}</div>
    </div>
  </section>

  <section style="display:grid;grid-template-columns:repeat(auto-fit,minmax(320px,1fr));gap:20px;">
    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px;gap:8px;flex-wrap:wrap;">
        <h2 style="margin:0;font-size:18px;">Custody Ledger &amp; Handovers</h2>
        <div style="display:flex;gap:6px;">
          <input bind:value={filterCode} aria-label="Filter Shipment" placeholder="Filter shipment..." style="padding:6px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;font-size:12px;" />
          <button type="button" onclick={refresh} style="padding:6px 10px;border-radius:6px;border:none;background:#334155;color:white;font-size:12px;cursor:pointer;">Filter</button>
        </div>
      </div>
      <div style="overflow-x:auto;">
        <table style="width:100%;border-collapse:collapse;font-size:14px;">
          <thead>
            <tr style="text-align:left;color:#94a3b8;border-bottom:1px solid #1f2937;">
              <th style="padding:8px;">Shipment</th>
              <th style="padding:8px;">Party</th>
              <th style="padding:8px;">Hub</th>
              <th style="padding:8px;">Temp</th>
              <th style="padding:8px;">Sig</th>
            </tr>
          </thead>
          <tbody>
            {#each events as ev}
              <tr style="border-bottom:1px solid #1e293b;">
                <td style="padding:8px;font-weight:700;">{ev.shipment_code}</td>
                <td style="padding:8px;">{ev.party_name}</td>
                <td style="padding:8px;">{ev.hub_location}</td>
                <td style="padding:8px;color:{ev.excursion_flag ? '#f87171' : '#34d399'};font-weight:700;">{ev.temp_c}°C</td>
                <td style="padding:8px;font-family:monospace;font-size:12px;">{ev.signature_hash}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

    <div style="background:#111827;padding:16px;border-radius:12px;border:1px solid #1f2937;">
      <h2 style="margin:0 0 12px;font-size:18px;">Sign Custody Handover</h2>
      <form onsubmit={recordHandover} style="display:flex;flex-direction:column;gap:10px;">
        <input bind:value={shipmentCode} aria-label="Shipment Code" placeholder="Shipment Code" required style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input bind:value={partyName} aria-label="Receiving Party" placeholder="Receiving Party" required style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input bind:value={hubLocation} aria-label="Hub Location" placeholder="Hub Location" required style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input type="number" step="0.1" bind:value={tempC} aria-label="Temperature C" placeholder="Temp °C" required style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <input bind:value={signatureHash} aria-label="Signature Hash" placeholder="Signature Hash (auto if blank)" style="padding:8px;border-radius:6px;background:#1e293b;color:white;border:1px solid #334155;" />
        <button type="submit" style="padding:10px;border-radius:8px;border:none;background:#67e8f9;color:#083344;font-weight:700;cursor:pointer;">
          Record Handover
        </button>
      </form>
    </div>
  </section>
</main>
