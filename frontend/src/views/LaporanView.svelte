<script>
  import { rp } from '../lib/format.js';
  import Icon from '../lib/components/Icon.svelte';
  import RevenueBarChart from '../lib/components/RevenueBarChart.svelte';
  import PaymentDonutChart from '../lib/components/PaymentDonutChart.svelte';

  let {
    summary = null,
    loading = false,
    isMobile = false,
    reportPeriod = $bindable('today'),
    onPeriodChange,
    onGoRepack,
  } = $props();

  let r = $derived(
    summary || {
      tx_count: 0,
      gross_income: 0,
      cogs: 0,
      gross_profit: 0,
      owner_consumption: 0,
      waste_damage: 0,
      audit_shrinkage: 0,
      audit_surplus: 0,
      net_loss: 0,
      net_income: 0,
      margin_pct: 0,
      payment_split: { cash: 0, qris: 0, transfer: 0 },
      pack_asset_value: 0,
      bulk_asset_value: 0,
      pkg_asset_value: 0,
      total_asset_value: 0,
      capital_total: 0,
      best_sellers: [],
      low_stock_variants: [],
      series: [],
    }
  );

  let payTotal = $derived(Math.max(1, (r.payment_split?.cash || 0) + (r.payment_split?.qris || 0) + (r.payment_split?.transfer || 0)));
  let giDenom = $derived(Math.max(1, r.gross_income || 0));
  let cogsPct = $derived(r.gross_income > 0 ? Math.min(100, Math.round((r.cogs / giDenom) * 100)) : 0);
  let lossPct = $derived(r.gross_income > 0 ? Math.min(100 - cogsPct, Math.round((Math.max(0, r.net_loss) / giDenom) * 100)) : 0);
  let netPct = $derived(r.gross_income > 0 ? Math.max(0, 100 - cogsPct - lossPct) : 0);

  let paymentLegend = $derived(
    [
      { label: isMobile ? 'Tunai' : 'Tunai (Kotak)', val: r.payment_split?.cash || 0, dot: 'var(--ds-pay-cash)' },
      { label: isMobile ? 'QRIS' : 'QRIS Statis', val: r.payment_split?.qris || 0, dot: 'var(--ds-pay-qris)' },
      { label: isMobile ? 'Transfer' : 'Transfer Bank', val: r.payment_split?.transfer || 0, dot: 'var(--ds-pay-tf)' },
    ].map((p) => ({
      ...p,
      pct: Math.round((p.val / payTotal) * 100),
    }))
  );

  let wfRows = $derived([
    { label: `Gross Income (${r.tx_count} transaksi valid)`, val: r.gross_income, pct: r.gross_income > 0 ? 100 : 0, bar: 'var(--ds-ink)', text: 'ds-ink font-semibold', bg: '' },
    { label: 'Modal Terjual (COGS / HPP snapshot)', val: -r.cogs, pct: cogsPct, bar: 'var(--ds-chart-rev)', text: 'ds-ink-2', bg: '' },
    { label: 'Gross Profit (Laba Kotor)', val: r.gross_profit, pct: r.gross_income > 0 ? Math.round((Math.max(0, r.gross_profit) / giDenom) * 100) : 0, bar: 'var(--ds-profit)', text: 'ds-ink font-semibold', bg: 'ds-subtle' },
    { label: 'Loss & Prive (Ngemil, Rusak, Hilang)', val: -r.net_loss, pct: lossPct, bar: 'var(--ds-danger)', text: 'ds-danger-text', bg: '' },
    { label: 'Net Income (Laba Bersih Riil)', val: r.net_income, pct: netPct, bar: 'var(--ds-profit)', text: r.net_income >= 0 ? 'ds-profit-text font-semibold text-sm' : 'ds-danger-text font-semibold text-sm', bg: '' },
  ]);

  function selectPeriod(p) {
    reportPeriod = p;
    onPeriodChange?.(p);
  }
</script>

{#snippet proportionBar()}
  <div class="space-y-2">
    <div class="w-full h-2.5 rounded-full ds-muted-bg overflow-hidden flex">
      <div class="h-full ds-ease" style="width:{cogsPct}%;background-color:var(--ds-chart-rev)"></div>
      <div class="h-full ds-ease" style="width:{lossPct}%;background-color:var(--ds-danger)"></div>
      <div class="h-full ds-ease" style="width:{netPct}%;background-color:var(--ds-profit)"></div>
    </div>
    <div class="flex flex-wrap items-center gap-3 text-xs ds-ink-2 tabular-nums">
      <span class="inline-flex items-center gap-1.5">
        <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-chart-rev)"></span>
        COGS {cogsPct}%
      </span>
      <span class="inline-flex items-center gap-1.5">
        <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-danger)"></span>
        Loss {lossPct}%
      </span>
      <span class="inline-flex items-center gap-1.5">
        <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-profit)"></span>
        Net {netPct}%
      </span>
    </div>
  </div>
{/snippet}

{#snippet paymentLegendList()}
  <div class="flex-1 space-y-2">
    {#each paymentLegend as p (p.label)}
      <div class="flex items-center justify-between gap-2 text-xs tabular-nums">
        <span class="inline-flex items-center gap-1.5 font-medium ds-ink whitespace-nowrap">
          <span class="w-2.5 h-2.5 rounded-full shrink-0" style="background:{p.dot}"></span>
          <span>{p.label} {p.pct}%</span>
        </span>
        <span class="font-semibold ds-ink whitespace-nowrap">{rp(p.val)}</span>
      </div>
    {/each}
  </div>
{/snippet}

{#if isMobile}
  <div class="space-y-3.5">
    <div class="flex items-center justify-between gap-2">
      <div class="inline-flex rounded-lg ds-muted-bg p-0.5 text-xs font-medium">
        {#each [['today', 'Hari Ini'], ['7d', '7 Hari'], ['month', 'Bulan Ini']] as [k, lbl] (k)}
          <button
            type="button"
            onclick={() => selectPeriod(k)}
            class="px-2.5 py-1.5 rounded-md ds-ease {reportPeriod === k ? 'ds-surface ds-ink font-semibold ds-pill-active' : 'ds-ink-2'}"
          >
            {lbl}
          </button>
        {/each}
      </div>
      <span class="text-xs ds-ink-2">{loading ? 'Memuat...' : `${r.tx_count} transaksi`}</span>
    </div>

    <div class="ds-surface rounded-2xl ds-card p-4 space-y-3.5">
      <div class="flex items-baseline justify-between gap-2">
        <div>
          <div class="text-xs ds-ink-2">Net Income (Laba Riil)</div>
          <div class="text-2xl font-semibold tabular-nums {r.net_income >= 0 ? 'ds-profit-text' : 'ds-danger-text'} mt-0.5">
            {rp(r.net_income)}
          </div>
        </div>
        <div class="text-right">
          <div class="text-xs ds-ink-2">Gross Income</div>
          <div class="text-sm font-semibold tabular-nums ds-ink mt-0.5">{rp(r.gross_income)}</div>
        </div>
      </div>
      <RevenueBarChart series={r.series || []} compact={true} />
      {@render proportionBar()}
    </div>

    <div class="ds-surface rounded-2xl ds-card p-4 space-y-3">
      <h3 class="text-sm font-semibold ds-ink">Metode Pembayaran</h3>
      <div class="flex items-center gap-3.5">
        <PaymentDonutChart paySplit={r.payment_split} sizeClass="w-24 h-24" />
        {@render paymentLegendList()}
      </div>
    </div>

    <div class="ds-surface rounded-2xl ds-card p-4 space-y-2">
      <h3 class="text-sm font-semibold ds-ink">Perlu Repack Segera</h3>
      {#if (r.low_stock_variants || []).length === 0}
        <p class="text-xs ds-profit-text">Semua stok aman.</p>
      {:else}
        {#each r.low_stock_variants as ls (ls.id)}
          <div class="flex items-center justify-between text-xs py-1">
            <span class="ds-ink">{ls.product_name} — {ls.label}</span>
            <span class="font-semibold tabular-nums {ls.current_stock === 0 ? 'ds-danger-text' : 'ds-warn-text'}">
              Sisa {ls.current_stock}
            </span>
          </div>
        {/each}
      {/if}
    </div>

    <p class="text-xs ds-ink-2 flex items-center gap-2 px-1">
      <Icon name="laptop" class="w-4 h-4" />
      <span>Waterfall lengkap & valuasi aset tersedia di Desktop.</span>
    </p>
  </div>
{:else}
  <div class="p-6 space-y-6 overflow-y-auto ds-scroll">
    <div class="ds-surface rounded-2xl ds-card p-6 grid grid-cols-12 gap-6 items-center">
      <div class="col-span-5 space-y-4">
        <div>
          <div class="text-xs font-medium ds-ink-2">Net Income (Laba Bersih Riil)</div>
          <div class="flex items-baseline gap-3 mt-1">
            <span class="text-3xl font-semibold tabular-nums {r.net_income >= 0 ? 'ds-profit-text' : 'ds-danger-text'}">
              {rp(r.net_income)}
            </span>
            <span class="text-xs font-semibold ds-profit-text ds-profit-soft px-2.5 py-0.5 rounded-full">
              Margin {r.margin_pct}%
            </span>
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3 pt-1">
          <div>
            <div class="text-xs ds-ink-2">Gross Income</div>
            <div class="text-sm font-semibold tabular-nums ds-ink mt-0.5">{rp(r.gross_income)}</div>
          </div>
          <div>
            <div class="text-xs ds-ink-2">Gross Profit</div>
            <div class="text-sm font-semibold tabular-nums ds-ink mt-0.5">{rp(r.gross_profit)}</div>
          </div>
          <div>
            <div class="text-xs ds-ink-2">Loss & Prive</div>
            <div class="text-sm font-semibold tabular-nums ds-danger-text mt-0.5">-{rp(r.net_loss)}</div>
          </div>
        </div>

        {@render proportionBar()}
      </div>

      <div class="col-span-7 ds-border-l pl-6 space-y-2">
        <div class="flex items-center justify-between text-xs">
          <span class="font-semibold ds-ink">Tren Omzet vs Net Profit</span>
          <div class="flex items-center gap-4 ds-ink-2">
            <span class="inline-flex items-center gap-1.5">
              <span class="w-2.5 h-2.5 rounded-xs" style="background-color:var(--ds-chart-rev)"></span>
              Omzet
            </span>
            <span class="inline-flex items-center gap-1.5">
              <span class="w-2.5 h-2.5 rounded-xs" style="background-color:var(--ds-chart-net)"></span>
              Net Profit
            </span>
          </div>
        </div>
        <RevenueBarChart series={r.series || []} compact={false} />
      </div>
    </div>

    <div class="grid grid-cols-12 gap-6 items-start">
      <div class="col-span-7 ds-surface rounded-2xl ds-card p-5 space-y-3">
        <h3 class="text-sm font-semibold ds-ink">Rincian Laba Rugi (Waterfall)</h3>
        <div class="ds-divide text-xs tabular-nums">
          {#each wfRows as w (w.label)}
            <div class="py-3 {w.bg ? `${w.bg} px-3 -mx-3 rounded-lg` : ''} space-y-1.5">
              <div class="flex justify-between items-baseline">
                <span class={w.text}>{w.label}</span>
                <span class={w.text}>{w.val < 0 ? '-' + rp(Math.abs(w.val)) : rp(w.val)}</span>
              </div>
              <div class="w-full h-1.5 rounded-full ds-muted-bg overflow-hidden">
                <div class="h-full rounded-full ds-ease" style="width:{w.pct}%;background:{w.bar}"></div>
              </div>
            </div>
          {/each}
        </div>
        <div class="pt-2 ds-border-t grid grid-cols-3 gap-3 text-xs tabular-nums ds-ink-2">
          <div>Ngemil: <strong class="ds-warn-text">-{rp(r.owner_consumption)}</strong></div>
          <div>Rusak: <strong class="ds-danger-text">-{rp(r.waste_damage)}</strong></div>
          <div>Hilang: <strong class="ds-danger-text">-{rp(r.audit_shrinkage)}</strong></div>
        </div>
      </div>

      <div class="col-span-5 space-y-5">
        <div class="ds-surface rounded-2xl ds-card p-5 space-y-3">
          <h3 class="text-sm font-semibold ds-ink">Metode Pembayaran</h3>
          <div class="flex items-center gap-5">
            <PaymentDonutChart paySplit={r.payment_split} />
            {@render paymentLegendList()}
          </div>
        </div>

        <div class="ds-surface rounded-2xl ds-card p-5 space-y-2.5 text-xs tabular-nums">
          <h3 class="text-sm font-semibold ds-ink">Valuasi Aset & Modal</h3>
          <div class="flex justify-between ds-ink-2"><span>Stok Pack Siap Jual</span><span class="font-semibold ds-ink">{rp(r.pack_asset_value)}</span></div>
          <div class="flex justify-between ds-ink-2"><span>Sisa Karung Curah</span><span class="font-semibold ds-ink">{rp(r.bulk_asset_value)}</span></div>
          <div class="flex justify-between ds-ink-2"><span>Stok Bahan Kemasan</span><span class="font-semibold ds-ink">{rp(r.pkg_asset_value)}</span></div>
          <div class="pt-2.5 ds-border-t flex justify-between font-semibold ds-ink">
            <span>Total Aset Stok</span><span class="ds-accent-text">{rp(r.total_asset_value)}</span>
          </div>
          <div class="flex justify-between ds-ink-2"><span>Modal Kulakan Periode Ini</span><span>{rp(r.capital_total)}</span></div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-6">
      <div class="ds-surface rounded-2xl ds-card p-5 space-y-2.5">
        <h3 class="text-sm font-semibold ds-ink">Produk Terlaris</h3>
        {#if (r.best_sellers || []).length === 0}
          <p class="text-xs ds-ink-2 py-2">Belum ada penjualan pada periode ini.</p>
        {:else}
          <div class="ds-divide">
            {#each r.best_sellers as bs (bs.variant_id)}
              <div class="py-2.5 flex items-center justify-between text-xs tabular-nums">
                <span class="font-medium ds-ink">{bs.label}</span>
                <span class="ds-ink-2">{bs.units} pack · <strong class="ds-profit-text">{rp(bs.profit)}</strong></span>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <div class="ds-surface rounded-2xl ds-card p-5 space-y-2.5">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold ds-ink">Perlu Repack Segera</h3>
          <button type="button" onclick={onGoRepack} class="text-xs font-semibold ds-accent-text hover:underline">
            Buka Repack →
          </button>
        </div>
        {#if (r.low_stock_variants || []).length === 0}
          <p class="text-xs ds-profit-text py-2">Semua varian stok aman.</p>
        {:else}
          <div class="ds-divide">
            {#each r.low_stock_variants as ls (ls.id)}
              <div class="py-2.5 flex items-center justify-between text-xs tabular-nums">
                <span class="font-medium ds-ink">{ls.product_name} — {ls.label}</span>
                <span class="font-semibold {ls.current_stock === 0 ? 'ds-danger-text' : 'ds-warn-text'}">
                  Sisa {ls.current_stock} pack
                </span>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}
