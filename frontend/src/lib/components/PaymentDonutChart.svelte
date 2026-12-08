<script>
  import { numStr } from '../format.js';

  let { paySplit = { cash: 0, qris: 0, transfer: 0 }, sizeClass = 'w-28 h-28' } = $props();

  const r = 42;
  const c = 2 * Math.PI * r;

  let rawTotal = $derived((paySplit.cash || 0) + (paySplit.qris || 0) + (paySplit.transfer || 0));
  let safeTotal = $derived(Math.max(1, rawTotal));

  let arcs = $derived.by(() => {
    const segs = [
      { key: 'CASH', val: paySplit.cash || 0, color: 'var(--ds-pay-cash)' },
      { key: 'QRIS', val: paySplit.qris || 0, color: 'var(--ds-pay-qris)' },
      { key: 'TRANSFER', val: paySplit.transfer || 0, color: 'var(--ds-pay-tf)' },
    ];
    let offset = 0;
    return segs.map((s) => {
      const len = (s.val / safeTotal) * c;
      const dash = `${len.toFixed(2)} ${(c - len).toFixed(2)}`;
      const item = { ...s, dash, dashOffset: (-offset).toFixed(2) };
      offset += len;
      return item;
    });
  });

  let centerLabel = $derived(
    rawTotal >= 1000 ? `${numStr(Math.round(rawTotal / 1000))}rb` : `${numStr(rawTotal)}`
  );
</script>

<svg class="{sizeClass} shrink-0" viewBox="0 0 112 112" aria-label="Proporsi Metode Pembayaran">
  <circle cx="56" cy="56" r={r} fill="none" stroke="var(--ds-donut-track)" stroke-width="14" />
  {#if rawTotal > 0}
    {#each arcs as arc (arc.key)}
      {#if arc.val > 0}
        <circle
          cx="56"
          cy="56"
          r={r}
          fill="none"
          stroke={arc.color}
          stroke-width="14"
          stroke-dasharray={arc.dash}
          stroke-dashoffset={arc.dashOffset}
          transform="rotate(-90 56 56)"
        />
      {/if}
    {/each}
  {/if}
  <text x="56" y="54" text-anchor="middle" fill="var(--ds-ink)" font-size="13" font-weight="700" class="tabular-nums">{centerLabel}</text>
  <text x="56" y="69" text-anchor="middle" fill="var(--ds-ink-2)" font-size="12">Total</text>
</svg>
