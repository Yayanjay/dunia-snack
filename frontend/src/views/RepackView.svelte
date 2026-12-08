<script>
  import { api } from '../lib/api.js';
  import { numStr, rp, fmtWeight, fmtTime } from '../lib/format.js';
  import { showToast } from '../lib/stores/toast.svelte.js';
  import Icon from '../lib/components/Icon.svelte';

  let {
    bulkPurchases = [],
    variants = [],
    materials = [],
    repackingBatches = [],
    selectedBulkId = $bindable(''),
    onCompleted,
    onOpenKulakan,
  } = $props();

  let activeBulks = $derived(bulkPurchases.filter((b) => b.remaining_weight_grams > 0));

  $effect(() => {
    if (!selectedBulkId || !activeBulks.some((b) => b.id === selectedBulkId)) {
      selectedBulkId = activeBulks[0]?.id || '';
    }
  });

  let selectedLot = $derived(activeBulks.find((b) => b.id === selectedBulkId) || null);
  let relVariants = $derived(selectedLot ? variants.filter((v) => v.product_id === selectedLot.product_id) : []);

  let weightUsed = $state(1000);
  let wasteGrams = $state(20);
  let tastingGrams = $state(0);
  let outputs = $state({});
  let notes = $state('');
  let submitting = $state(false);
  let lastInitLot = $state('');

  $effect(() => {
    if (selectedLot && selectedLot.id !== lastInitLot) {
      lastInitLot = selectedLot.id;
      const defaultUsed = Math.min(1000, selectedLot.remaining_weight_grams);
      weightUsed = defaultUsed;
      wasteGrams = defaultUsed >= 200 ? 20 : 0;
      tastingGrams = 0;
      const nextOut = {};
      relVariants.forEach((v, idx) => {
        nextOut[v.id] = idx === 0 && v.target_weight_grams > 0
          ? Math.max(0, Math.floor((defaultUsed - wasteGrams) / v.target_weight_grams))
          : 0;
      });
      outputs = nextOut;
    }
  });

  let preview = $derived.by(() => {
    const used = Math.max(0, Number(weightUsed) || 0);
    const waste = Math.max(0, Number(wasteGrams) || 0);
    const tasting = Math.max(0, Number(tastingGrams) || 0);
    const cpg = selectedLot ? Number(selectedLot.cost_per_gram) || 0 : 0;

    const tastingCost = Math.round(tasting * cpg);
    const allocatableSnackCost = Math.max(0, (used - tasting) * cpg);
    const netPackedGrams = Math.max(0, used - waste - tasting);

    let totalTargetWeight = 0;
    let totalUnits = 0;
    for (const v of relVariants) {
      const u = Math.max(0, Number(outputs[v.id]) || 0);
      totalUnits += u;
      totalTargetWeight += u * v.target_weight_grams;
    }

    const matUsage = {};
    for (const v of relVariants) {
      const u = Math.max(0, Number(outputs[v.id]) || 0);
      if (u > 0) {
        for (const b of v.bom || []) {
          matUsage[b.material_id] = (matUsage[b.material_id] || 0) + b.quantity * u;
        }
      }
    }

    const packagingChecks = Object.entries(matUsage).map(([mid, needed]) => {
      const m = materials.find((x) => x.id === mid);
      const avail = m?.current_stock || 0;
      return {
        material_id: mid,
        name: m?.name || 'Kemasan',
        needed,
        available: avail,
        unit_cost: Number(m?.avg_unit_cost) || 0,
        ok: avail >= needed,
      };
    });

    const totalPackagingCost = Math.round(packagingChecks.reduce((s, p) => s + p.needed * p.unit_cost, 0));

    const variantPreview = relVariants.map((v) => {
      const u = Math.max(0, Number(outputs[v.id]) || 0);
      const pkgPerUnit = (v.bom || []).reduce((s, b) => {
        const m = materials.find((x) => x.id === b.material_id);
        return s + (m ? Number(m.avg_unit_cost) * b.quantity : 0);
      }, 0);
      let unitHpp = 0;
      if (u > 0 && totalTargetWeight > 0) {
        const share = (u * v.target_weight_grams) / totalTargetWeight;
        unitHpp = Math.round((allocatableSnackCost * share) / u + pkgPerUnit);
      } else {
        unitHpp = Math.round(v.target_weight_grams * cpg + pkgPerUnit);
      }
      const profitPerUnit = v.selling_price - unitHpp;
      const marginPct = v.selling_price > 0 ? Math.round((profitPerUnit / v.selling_price) * 100) : 0;
      return { variant: v, units: u, unitHpp, profitPerUnit, marginPct };
    });

    const validWeight = Boolean(
      selectedLot && used > 0 && used <= selectedLot.remaining_weight_grams && waste + tasting < used
    );
    const validPkg = packagingChecks.every((p) => p.ok);
    const totalDenom = Math.max(1, used);
    const netPct = Math.max(0, Math.round((netPackedGrams / totalDenom) * 100));
    const wastePct = Math.max(0, Math.round((waste / totalDenom) * 100));
    const tastePct = Math.max(0, 100 - netPct - wastePct);

    return {
      used,
      waste,
      tasting,
      netPackedGrams,
      tastingCost,
      totalBatchCost: Math.round(allocatableSnackCost) + totalPackagingCost,
      totalUnits,
      packagingChecks,
      variantPreview,
      validWeight,
      validPkg,
      netPct,
      wastePct,
      tastePct,
      canSubmit: Boolean(selectedLot && validWeight && totalUnits > 0 && validPkg),
    };
  });

  function stepOutput(vid, delta) {
    const cur = Number(outputs[vid]) || 0;
    outputs = { ...outputs, [vid]: Math.max(0, cur + delta) };
  }

  function setOutput(vid, val) {
    outputs = { ...outputs, [vid]: Math.max(0, Number(val) || 0) };
  }

  async function submitBatch() {
    if (!preview.canSubmit || submitting || !selectedLot) {
      showToast('Periksa timbangan & stok kemasan', 'Pastikan berat dipakai <= sisa karung dan kemasan cukup.', 'error');
      return;
    }
    submitting = true;
    try {
      const payloadOutputs = relVariants
        .map((v) => ({ variant_id: v.id, units_produced: Math.max(0, Number(outputs[v.id]) || 0) }))
        .filter((o) => o.units_produced > 0);

      await api.executeRepacking({
        bulk_purchase_id: selectedLot.id,
        weight_used_grams: preview.used,
        waste_weight_grams: preview.waste,
        owner_tasting_grams: preview.tasting,
        notes: notes.trim(),
        outputs: payloadOutputs,
      });

      notes = '';
      lastInitLot = '';
      showToast('Batch repack tersimpan', `${preview.totalUnits} pack masuk stok & HPP Avg diperbarui.`);
      await onCompleted?.();
    } catch (err) {
      showToast('Repack gagal', err?.message || 'Periksa stok kemasan atau sisa karung.', 'error');
    } finally {
      submitting = false;
    }
  }
</script>

<div class="flex-1 flex min-h-0">
  <div class="flex-1 p-6 space-y-6 overflow-y-auto ds-scroll">
    {#if activeBulks.length === 0}
      <div class="ds-surface rounded-2xl ds-card p-8 text-center space-y-3">
        <p class="text-sm font-semibold ds-ink">Belum ada karung curah aktif tersisa</p>
        <p class="text-xs ds-ink-2">Catat pembelian karung curah terlebih dahulu di halaman Kulakan.</p>
        <button type="button" onclick={onOpenKulakan} class="px-4 py-2 rounded-lg ds-btn-accent text-xs font-semibold">
          + Kulakan Karung Sekarang
        </button>
      </div>
    {:else}
      <div class="ds-surface rounded-2xl ds-card p-5 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold ds-ink">Pilih Lot Karung & Timbangan</h3>
          <button type="button" onclick={onOpenKulakan} class="text-xs font-semibold ds-accent-text hover:underline">
            + Kulakan karung baru
          </button>
        </div>

        <select bind:value={selectedBulkId} class="w-full px-3.5 py-2.5 text-sm font-medium rounded-lg ds-input">
          {#each activeBulks as b (b.id)}
            <option value={b.id}>
              {b.product_name} ({b.pack_qty}×{fmtWeight(b.pack_weight_grams)}) — Sisa {numStr(b.remaining_weight_grams)} g ({rp(b.cost_per_gram)}/g)
            </option>
          {/each}
        </select>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <div class="flex items-center justify-between mb-1">
              <label for="rep-used" class="text-xs font-medium ds-ink-2">Dipakai (g)</label>
              <button
                type="button"
                onclick={() => { if (selectedLot) weightUsed = selectedLot.remaining_weight_grams; }}
                class="text-xs font-semibold ds-accent-text hover:underline"
              >
                Habiskan
              </button>
            </div>
            <input
              id="rep-used"
              type="number"
              min="1"
              bind:value={weightUsed}
              class="w-full px-3 py-2 text-sm font-semibold tabular-nums rounded-lg {!preview.validWeight ? 'ds-input-error' : 'ds-input'}"
            />
          </div>

          <div>
            <label for="rep-waste" class="block text-xs font-medium ds-ink-2 mb-1">Remah / Waste (g)</label>
            <input id="rep-waste" type="number" min="0" bind:value={wasteGrams} class="w-full px-3 py-2 text-sm font-semibold tabular-nums rounded-lg ds-input" />
          </div>

          <div>
            <label for="rep-taste" class="block text-xs font-medium ds-ink-2 mb-1">Icip Owner (g)</label>
            <input id="rep-taste" type="number" min="0" bind:value={tastingGrams} class="w-full px-3 py-2 text-sm font-semibold tabular-nums rounded-lg ds-input" />
          </div>
        </div>

        <div class="pt-1 space-y-1.5">
          <div class="w-full h-2.5 rounded-full ds-muted-bg overflow-hidden flex">
            <div class="h-full ds-ease" style="width:{preview.netPct}%;background-color:var(--ds-profit)"></div>
            <div class="h-full ds-ease" style="width:{preview.wastePct}%;background-color:var(--ds-warn-dot)"></div>
            <div class="h-full ds-ease" style="width:{preview.tastePct}%;background-color:var(--ds-accent)"></div>
          </div>
          <div class="flex flex-wrap items-center gap-4 text-xs ds-ink-2 tabular-nums">
            <span class="inline-flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-profit)"></span>
              Terkemas {numStr(preview.netPackedGrams)}g ({preview.netPct}%)
            </span>
            <span class="inline-flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-warn-dot)"></span>
              Remah ke HPP {numStr(preview.waste)}g
            </span>
            <span class="inline-flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full" style="background-color:var(--ds-accent)"></span>
              Icip Prive {numStr(preview.tasting)}g
            </span>
          </div>
        </div>
      </div>

      <div class="space-y-3">
        <h3 class="text-sm font-semibold ds-ink">Hasil Pack Jadi</h3>
        <div class="ds-surface rounded-2xl ds-card ds-divide">
          {#each relVariants as v (v.id)}
            {@const u = Number(outputs[v.id]) || 0}
            <div class="px-4 py-3.5 flex items-center justify-between gap-3">
              <div>
                <div class="text-sm font-semibold ds-ink">{v.label}</div>
                <div class="text-xs ds-ink-2 tabular-nums">Target {v.target_weight_grams}g · Harga jual {rp(v.selling_price)}</div>
              </div>
              <div class="flex items-center gap-1.5">
                <button type="button" onclick={() => stepOutput(v.id, -1)} aria-label="Kurangi pack" class="w-9 h-9 rounded-lg ds-btn-muted flex items-center justify-center">
                  <Icon name="minus" class="w-3.5 h-3.5" />
                </button>
                <input
                  type="number"
                  min="0"
                  value={u}
                  oninput={(e) => setOutput(v.id, e.currentTarget.value)}
                  class="w-14 text-center py-1.5 text-sm font-semibold tabular-nums rounded-lg ds-input"
                />
                <button type="button" onclick={() => stepOutput(v.id, 1)} aria-label="Tambah pack" class="w-9 h-9 rounded-lg ds-btn-chip flex items-center justify-center">
                  <Icon name="plus" class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          {/each}
        </div>

        <input
          type="text"
          bind:value={notes}
          placeholder="Catatan sesi repack (opsional)"
          class="w-full px-3.5 py-2.5 text-xs rounded-lg ds-input-surface"
        />
      </div>
    {/if}

    <div class="space-y-2">
      <h3 class="text-sm font-semibold ds-ink">Riwayat Repack Terbaru</h3>
      <div class="ds-surface rounded-2xl ds-card ds-divide">
        {#if repackingBatches.length === 0}
          <p class="px-4 py-4 text-xs ds-ink-2">Belum ada sesi repacking tersimpan.</p>
        {:else}
          {#each repackingBatches.slice(0, 5) as rb (rb.id)}
            <div class="px-4 py-3 flex items-center justify-between gap-3 text-xs">
              <div>
                <span class="font-semibold ds-ink">{rb.product_name}</span>
                <span class="ds-ink-2">
                  · {fmtTime(rb.batch_at)} · {numStr(rb.weight_used_grams)}g → {(rb.outputs || []).map((o) => `${o.units_produced}× ${o.variant_label}`).join(', ')}
                </span>
              </div>
              <span class="font-semibold tabular-nums ds-ink">{rp(rb.total_batch_cost)}</span>
            </div>
          {/each}
        {/if}
      </div>
    </div>
  </div>

  <!-- Docked HPP Calculator Rail -->
  <aside class="w-[360px] ds-subtle ds-border-l p-5 flex flex-col justify-between shrink-0">
    <div class="space-y-5">
      <div class="pb-3 ds-border-b flex items-baseline justify-between">
        <h3 class="text-sm font-semibold ds-ink">Kalkulasi HPP & Margin</h3>
        <span class="text-xs font-medium ds-ink-2 tabular-nums">{preview.totalUnits} pack</span>
      </div>

      <div class="ds-divide">
        {#each preview.variantPreview as vp (vp.variant.id)}
          <div class="py-3 first:pt-0 space-y-1">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold ds-ink">{vp.variant.label} ({vp.units} pack)</span>
              <span class="text-xs font-semibold tabular-nums {vp.profitPerUnit > 0 ? 'ds-profit-text' : 'ds-danger-text'}">
                Margin {vp.marginPct}%
              </span>
            </div>
            <div class="flex items-center justify-between text-xs tabular-nums ds-ink-2">
              <span>HPP/pack: <strong class="ds-ink">{rp(vp.unitHpp)}</strong></span>
              <span>
                Laba/pack:
                <strong class={vp.profitPerUnit > 0 ? 'ds-profit-text' : 'ds-danger-text'}>
                  {rp(vp.profitPerUnit)}
                </strong>
              </span>
            </div>
          </div>
        {/each}
      </div>

      <div class="pt-3 ds-border-t space-y-2">
        <div class="text-xs font-semibold ds-ink">Kecukupan Bahan Kemasan</div>
        {#if preview.packagingChecks.length === 0}
          <p class="text-xs ds-ink-2">Masukkan jumlah pack untuk cek stok kemasan.</p>
        {:else}
          {#each preview.packagingChecks as c (c.material_id)}
            <div class="flex items-center justify-between text-xs tabular-nums">
              <span class="ds-ink-2">{c.name}</span>
              <span class="font-semibold {c.ok ? 'ds-profit-text' : 'ds-danger-text'}">
                {c.needed} / {c.available} {c.ok ? 'Cukup' : 'Kurang'}
              </span>
            </div>
          {/each}
        {/if}

        {#if preview.tasting > 0}
          <div class="flex items-center justify-between text-xs pt-1 ds-accent-text tabular-nums">
            <span>Icip Owner ({preview.tasting}g)</span>
            <span class="font-semibold">{rp(preview.tastingCost)}</span>
          </div>
        {/if}
      </div>
    </div>

    <div class="pt-4 ds-border-dashed-t space-y-3">
      <div class="flex items-baseline justify-between">
        <span class="text-xs font-medium ds-ink-2">Total Modal Batch</span>
        <span class="text-xl font-semibold tabular-nums ds-ink">{rp(preview.totalBatchCost)}</span>
      </div>
      <button
        type="button"
        disabled={!preview.canSubmit || submitting}
        onclick={submitBatch}
        class="w-full min-h-[46px] rounded-xl text-xs font-semibold ds-ease {preview.canSubmit && !submitting
          ? 'ds-btn-accent'
          : 'ds-btn-disabled'}"
      >
        {submitting ? 'Menyimpan Batch...' : `Simpan Batch (${preview.totalUnits} Pack)`}
      </button>
    </div>
  </aside>
</div>
