<script>
  import { rp, fmtTime, fmtDate } from '../lib/format.js';

  let { sales = [], isMobile = false, onBackPos, onRequestVoid } = $props();

  let validCount = $derived(sales.filter((s) => !s.is_void).length);
</script>

<div class="{isMobile ? '' : 'p-6'} space-y-3 overflow-y-auto ds-scroll">
  {#if isMobile}
    <div class="flex items-center justify-between">
      <button type="button" onclick={onBackPos} class="min-h-[36px] px-3 py-1.5 rounded-lg ds-surface ds-card text-xs font-semibold ds-ink">
        ← Kasir
      </button>
      <span class="text-xs ds-ink-2">{validCount} transaksi valid</span>
    </div>
  {/if}

  {#if sales.length === 0}
    <div class="ds-surface rounded-2xl ds-card p-8 text-center text-xs ds-ink-2">
      Belum ada transaksi penjualan tercatat.
    </div>
  {:else}
    <div class="ds-surface rounded-2xl ds-card ds-divide">
      {#each sales as s (s.id)}
        <div class="p-4 {s.is_void ? 'opacity-50' : ''} space-y-2">
          <div class="flex items-start justify-between gap-3">
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold tabular-nums ds-ink">{rp(s.total_amount)}</span>
                <span
                  class="px-2 py-0.5 rounded-md text-xs font-medium {s.payment_method === 'CASH'
                    ? 'ds-badge-cash'
                    : s.payment_method === 'QRIS'
                    ? 'ds-badge-qris'
                    : 'ds-badge-tf'}"
                >
                  {s.payment_method}
                </span>
                {#if s.sale_channel === 'HONESTY_BOX'}
                  <span class="px-2 py-0.5 rounded-md text-xs font-medium ds-badge-honesty">Kejujuran</span>
                {/if}
                {#if s.is_void}
                  <span class="px-2 py-0.5 rounded-md text-xs font-semibold ds-badge-void">VOID</span>
                {/if}
              </div>
              <p class="text-xs ds-ink-2 mt-1">
                {fmtDate(s.sold_at)} · {fmtTime(s.sold_at)}{s.notes ? ` · ${s.notes}` : ''}
              </p>
            </div>
            {#if !s.is_void}
              <button
                type="button"
                onclick={() => onRequestVoid?.(s)}
                class="px-3 py-1.5 rounded-lg ds-btn-danger-outline text-xs font-medium shrink-0 ds-ease"
              >
                Void
              </button>
            {/if}
          </div>

          <div class="text-xs ds-ink-2 space-y-0.5 pt-1">
            {#each s.items || [] as it (it.id)}
              <div class="flex justify-between">
                <span>{it.quantity}× {it.product_name} {it.variant_label}</span>
                <span class="tabular-nums ds-ink">{rp(it.subtotal_amount)}</span>
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>
