<script>
  import { rp } from '../format.js';

  let { series = [], compact = false } = $props();

  const w = 440;
  let h = $derived(compact ? 118 : 138);
  const padX = 28;
  const chartW = w - padX * 2;
  let barBaseY = $derived(h - 24);
  let maxVal = $derived(Math.max(30000, ...series.map((d) => d.revenue || 0)));
  let slotW = $derived(series.length > 0 ? chartW / series.length : chartW);
  let barW = $derived(compact ? 22 : 26);
</script>

<svg class="w-full h-auto" viewBox="0 0 {w} {h}" fill="none" role="img" aria-label="Grafik Omzet vs Laba Bersih">
  <line x1={padX} y1="16" x2={w - padX} y2="16" stroke="var(--ds-chart-grid)" stroke-dasharray="3 3" />
  <line x1={padX} y1={Math.round((16 + barBaseY) / 2)} x2={w - padX} y2={Math.round((16 + barBaseY) / 2)} stroke="var(--ds-chart-grid)" stroke-dasharray="3 3" />
  <line x1={padX} y1={barBaseY} x2={w - padX} y2={barBaseY} stroke="var(--ds-chart-axis)" />

  {#each series as d, idx (d.label + '_' + idx)}
    {@const cx = padX + slotW * idx + slotW / 2}
    {@const revH = d.revenue > 0 ? Math.max(6, Math.round((d.revenue / maxVal) * (barBaseY - 22))) : 0}
    {@const netH = d.net > 0 ? Math.max(5, Math.round((d.net / maxVal) * (barBaseY - 22))) : 0}
    {@const xRev = cx - barW - 2}
    {@const xNet = cx + 2}
    <g>
      <title>{d.label}: Omzet {rp(d.revenue)} · Net {rp(d.net)}</title>
      <rect x={xRev} y={barBaseY - revH} width={barW} height={revH} rx="4" fill="var(--ds-chart-rev)" />
      <rect x={xNet} y={barBaseY - netH} width={barW} height={netH} rx="4" fill="var(--ds-chart-net)" />
      <text x={cx} y={h - 5} text-anchor="middle" fill="var(--ds-ink-2)" font-size="12" font-weight="500">{d.label}</text>
    </g>
  {/each}
</svg>
