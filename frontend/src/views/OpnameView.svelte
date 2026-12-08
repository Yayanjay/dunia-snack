<script>
  import { api } from '../lib/api.js';
  import { rp, getFlavorArt } from '../lib/format.js';
  import { showToast } from '../lib/stores/toast.svelte.js';
  import Icon from '../lib/components/Icon.svelte';

  let {
    variants = [],
    isMobile = false,
    opnameMode = $bindable(false),
    onSaved,
  } = $props();

  let counts = $state({});
  let honesty = $state({});
  let payMethod = $state('CASH');
  let notes = $state('');
  let submitting = $state(false);
  let wasOpnameMode = $state(false);

  export function beginOpname() {
    const nextC = {};
    const nextH = {};
    for (const v of variants) {
      nextC[v.id] = v.current_stock;
      nextH[v.id] = 0;
    }
    counts = nextC;
    honesty = nextH;
    payMethod = 'CASH';
    notes = '';
    opnameMode = true;
  }

  $effect(() => {
    if (opnameMode && !wasOpnameMode) {
      wasOpnameMode = true;
      if (Object.keys(counts).length !== variants.length) {
        beginOpname();
      }
    } else if (!opnameMode && wasOpnameMode) {
      wasOpnameMode = false;
    }
  });

  let totalPacks = $derived(variants.reduce((s, v) => s + v.current_stock, 0));
  let packVal = $derived(variants.reduce((s, v) => s + v.current_stock * v.hpp_avg, 0));
  let lowCount = $derived(variants.filter((v) => v.current_stock <= v.min_stock_alert).length);

  function adjustCount(vid, delta) {
    const cur = counts[vid] ?? 0;
    const next = Math.max(0, cur + delta);
    counts = { ...counts, [vid]: next };
    const v = variants.find((x) => x.id === vid);
    const missing = Math.max(0, (v?.current_stock || 0) - next);
    const curH = honesty[vid] ?? 0;
    if (delta < 0 && missing > 0 && curH < missing) {
      honesty = { ...honesty, [vid]: missing };
    } else if (curH > missing) {
      honesty = { ...honesty, [vid]: missing };
    }
  }

  function adjustHonesty(vid, delta) {
    const v = variants.find((x) => x.id === vid);
    const phys = counts[vid] ?? 0;
    const maxH = Math.max(0, (v?.current_stock || 0) - phys);
    const cur = honesty[vid] ?? 0;
    honesty = { ...honesty, [vid]: Math.min(maxH, Math.max(0, cur + delta)) };
  }

  let summary = $derived.by(() => {
    let honestyRevenue = 0;
    let honestyUnits = 0;
    let shrinkUnits = 0;
    let shrinkCost = 0;
    let hasSurplus = false;

    const rows = variants.map((v) => {
      const phys = counts[v.id] !== undefined ? Number(counts[v.id]) : v.current_stock;
      const missing = Math.max(0, v.current_stock - phys);
      const hon = Math.min(missing, Math.max(0, Number(honesty[v.id]) || 0));
      const variance = phys - (v.current_stock - hon);
      honestyUnits += hon;
      honestyRevenue += hon * v.selling_price;
      if (variance < 0) {
        shrinkUnits += Math.abs(variance);
        shrinkCost += Math.abs(variance) * v.hpp_avg;
      } else if (variance > 0) {
        hasSurplus = true;
      }
      return { variant: v, sys: v.current_stock, phys, missing, honesty: hon, variance };
    });

    return { rows, honestyRevenue, honestyUnits, shrinkUnits, shrinkCost, hasSurplus };
  });

  async function submitOpname() {
    if (submitting) return;
    if (summary.hasSurplus && !notes.trim()) {
      showToast('Catatan wajib diisi', 'Terdapat surplus stok fisik melebihi sistem.', 'error');
      return;
    }
    submitting = true;
    try {
      await api.executeOpname({
        payment_method: payMethod,
        notes: notes.trim(),
        items: summary.rows.map((r) => ({
          variant_id: r.variant.id,
          physical_count: r.phys,
          honesty_sold_qty: r.honesty,
        })),
      });
      opnameMode = false;
      counts = {};
      honesty = {};
      notes = '';
      showToast(
        'Tutup meja tersimpan',
        `${summary.honestyUnits} pack masuk omzet, hilang ${summary.shrinkUnits} pack.`
      );
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menyimpan opname', err?.message || 'Coba ulangi.', 'error');
    } finally {
      submitting = false;
    }
  }
</script>

<div class="{isMobile ? '' : 'p-6'} space-y-4 overflow-y-auto ds-scroll">
  {#if isMobile}
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-base font-semibold ds-ink">
        {opnameMode ? 'Hitung Fisik & Kejujuran' : 'Stok Rak Meja'}
      </h2>
      {#if opnameMode}
        <button type="button" onclick={() => (opnameMode = false)} class="px-3 py-1.5 rounded-lg ds-surface ds-card ds-ink text-xs font-semibold">
          Batal
        </button>
      {:else}
        <button type="button" onclick={beginOpname} class="px-3.5 py-2 rounded-lg ds-btn-accent text-xs font-semibold">
          Tutup Meja
        </button>
      {/if}
    </div>
  {/if}

  {#if !opnameMode}
    <div class="ds-surface rounded-2xl ds-card grid grid-cols-3 ds-divide-x">
      <div class="p-3.5">
        <div class="text-xs ds-ink-2">Total Pack</div>
        <div class="text-lg font-semibold tabular-nums ds-ink mt-0.5">{totalPacks}</div>
      </div>
      <div class="p-3.5">
        <div class="text-xs ds-ink-2">Nilai Stok</div>
        <div class="text-lg font-semibold tabular-nums ds-ink mt-0.5">{rp(packVal)}</div>
      </div>
      <div class="p-3.5">
        <div class="text-xs ds-ink-2">Perlu Repack</div>
        <div class="text-lg font-semibold tabular-nums {lowCount > 0 ? 'ds-warn-text' : 'ds-profit-text'} mt-0.5">
          {lowCount} SKU
        </div>
      </div>
    </div>

    <div class="ds-surface rounded-2xl ds-card ds-divide">
      {#each variants as v (v.id)}
        {@const oos = v.current_stock <= 0}
        {@const low = !oos && v.current_stock <= v.min_stock_alert}
        {@const sw = getFlavorArt(v.product_name, v.category).bandTop}
        <div class="px-4 py-3.5 flex items-center justify-between gap-3">
          <div class="flex items-center gap-2.5 min-w-0">
            <span class="w-2.5 h-2.5 rounded-full shrink-0" style="background:{sw}"></span>
            <div class="min-w-0">
              <div class="text-xs font-semibold ds-ink truncate">{v.product_name} — {v.label}</div>
              <div class="text-xs ds-ink-2 tabular-nums">HPP {rp(v.hpp_avg)} · Jual {rp(v.selling_price)}</div>
            </div>
          </div>
          <span class="text-xs font-semibold tabular-nums shrink-0 {oos ? 'ds-danger-text' : low ? 'ds-warn-text' : 'ds-ink'}">
            {v.current_stock} pack
          </span>
        </div>
      {/each}
    </div>

    {#if isMobile}
      <p class="text-xs ds-ink-2 flex items-center gap-2 px-1">
        <Icon name="laptop" class="w-4 h-4" />
        <span>Kulakan karung, repack batch & edit resep BOM tersedia di Desktop.</span>
      </p>
    {/if}
  {:else}
    <div class="ds-surface rounded-2xl ds-card ds-divide">
      {#each summary.rows as r (r.variant.id)}
        {@const sw = getFlavorArt(r.variant.product_name, r.variant.category).bandTop}
        {@const hPct = r.missing > 0 ? Math.round((r.honesty / r.missing) * 100) : 0}
        <div class="p-4 space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2.5 min-w-0">
              <span class="w-2.5 h-2.5 rounded-full shrink-0" style="background:{sw}"></span>
              <div class="min-w-0">
                <div class="text-xs font-semibold ds-ink truncate">{r.variant.product_name} — {r.variant.label}</div>
                <div class="text-xs ds-ink-2 tabular-nums">Sistem: {r.sys} pack</div>
              </div>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <button type="button" onclick={() => adjustCount(r.variant.id, -1)} aria-label="Kurangi fisik" class="w-10 h-10 rounded-lg ds-btn-muted flex items-center justify-center">
                <Icon name="minus" class="w-4 h-4" />
              </button>
              <span class="w-10 text-center text-sm font-semibold tabular-nums ds-ink">{r.phys}</span>
              <button type="button" onclick={() => adjustCount(r.variant.id, 1)} aria-label="Tambah fisik" class="w-10 h-10 rounded-lg ds-btn-chip flex items-center justify-center">
                <Icon name="plus" class="w-4 h-4" />
              </button>
            </div>
          </div>

          {#if r.missing > 0}
            <div class="p-3 rounded-xl ds-subtle ds-border space-y-2">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="text-xs tabular-nums">
                  <span class="font-semibold ds-ink">Selisih {r.missing}:</span>
                  <span class="ds-profit-text font-medium"> Terjual Kejujuran {r.honesty}</span>
                  <span class="ds-ink-3"> · </span>
                  <span class={r.variance < 0 ? 'ds-danger-text font-medium' : 'ds-ink-2'}>
                    Hilang {Math.abs(r.variance)}
                  </span>
                </div>

                <div class="flex items-center gap-1.5">
                  <span class="text-xs ds-ink-2">Kejujuran:</span>
                  <button type="button" onclick={() => adjustHonesty(r.variant.id, -1)} aria-label="Kurangi kejujuran" class="w-8 h-8 rounded-md ds-surface ds-card ds-ink flex items-center justify-center">
                    <Icon name="minus" class="w-3.5 h-3.5" />
                  </button>
                  <span class="w-6 text-center text-xs font-semibold tabular-nums ds-ink">{r.honesty}</span>
                  <button type="button" onclick={() => adjustHonesty(r.variant.id, 1)} aria-label="Tambah kejujuran" class="w-8 h-8 rounded-md ds-btn-accent flex items-center justify-center">
                    <Icon name="plus" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <div class="w-full h-1.5 rounded-full ds-danger-soft overflow-hidden flex">
                <div class="h-full ds-ease" style="width:{hPct}%;background-color:var(--ds-profit)"></div>
                <div class="h-full ds-ease" style="width:{100 - hPct}%;background-color:var(--ds-danger)"></div>
              </div>
            </div>
          {:else if r.phys > r.sys}
            <div class="text-xs font-medium ds-info-text">Surplus +{r.variance} pack ditemukan di rak (isi catatan di bawah)</div>
          {/if}
        </div>
      {/each}
    </div>

    <!-- High-Contrast Dark Dock Footer with Inverted White CTA -->
    <div class="ds-dock rounded-2xl p-4 space-y-3 shadow-lg">
      <div class="grid grid-cols-2 gap-3 text-xs">
        <div>
          <span class="ds-dock-sub block">Omzet Kejujuran ({summary.honestyUnits} pack)</span>
          <strong class="text-base font-semibold tabular-nums ds-dock-profit">{rp(summary.honestyRevenue)}</strong>
        </div>
        <div>
          <span class="ds-dock-sub block">Hilang / Shrinkage ({summary.shrinkUnits} pack)</span>
          <strong class="text-base font-semibold tabular-nums ds-dock-danger">{rp(summary.shrinkCost)}</strong>
        </div>
      </div>

      {#if summary.honestyUnits > 0}
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs ds-dock-sub">Masuk ke:</span>
          <button type="button" onclick={() => (payMethod = 'CASH')} class="px-3 py-1.5 rounded-lg text-xs font-medium {payMethod === 'CASH' ? 'ds-dock-pay-cash font-semibold' : 'ds-dock-pay-idle'}">
            Tunai Kotak
          </button>
          <button type="button" onclick={() => (payMethod = 'QRIS')} class="px-3 py-1.5 rounded-lg text-xs font-medium {payMethod === 'QRIS' ? 'ds-dock-pay-qris font-semibold' : 'ds-dock-pay-idle'}">
            QRIS Statis
          </button>
          <button type="button" onclick={() => (payMethod = 'TRANSFER')} class="px-3 py-1.5 rounded-lg text-xs font-medium {payMethod === 'TRANSFER' ? 'ds-dock-pay-qris font-semibold' : 'ds-dock-pay-idle'}">
            Transfer
          </button>
        </div>
      {/if}

      <div class="flex flex-col sm:flex-row gap-2">
        <input
          type="text"
          bind:value={notes}
          placeholder="Catatan tutup meja (wajib jika ada surplus)"
          class="flex-1 px-3 py-2.5 rounded-lg ds-dock-input text-xs"
        />
        <button
          type="button"
          disabled={submitting}
          onclick={submitOpname}
          class="min-h-[44px] px-5 rounded-xl ds-btn-accent text-xs font-semibold ds-ease"
        >
          {submitting ? 'Menyimpan...' : 'Simpan & Rekonsiliasi'}
        </button>
      </div>
    </div>
  {/if}
</div>
