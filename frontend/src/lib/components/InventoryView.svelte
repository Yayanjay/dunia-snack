<script>
  import { onMount } from 'svelte';
  import { getVariants, createStockAdjustment, getStockAdjustments, createStockOpname, getStockOpnames } from '../api.js';
  import { formatRupiah } from '../utils.js';

  let currentSubTab = 'opname'; // 'opname' | 'adjustments'

  let variants = [];
  let loading = true;
  let error = null;

  // Stock Opname Form State
  let physicalCounts = {}; // variantId -> number
  let opnameNote = '';
  let opnameSubmitting = false;
  let opnamesList = [];
  let showOpnameHistory = false;

  // Adjustment Form State
  let adjType = 'OWNER_CONSUMPTION'; // 'OWNER_CONSUMPTION' | 'WASTE_DAMAGE'
  let selectedVariantId = '';
  let adjQuantity = 1;
  let adjNotes = '';
  let adjSubmitting = false;
  let adjustmentsList = [];

  onMount(async () => {
    await loadData();
  });

  async function loadData() {
    loading = true;
    error = null;
    try {
      const data = await getVariants(null, true);
      variants = data || [];
      // Initialize physical counts with current system stock
      variants.forEach(v => {
        physicalCounts[v.id] = v.current_stock;
      });
      physicalCounts = { ...physicalCounts };

      await Promise.all([loadOpnameHistory(), loadAdjustmentsHistory()]);
    } catch (err) {
      error = err.message || 'Gagal memuat data inventaris';
    } finally {
      loading = false;
    }
  }

  async function loadOpnameHistory() {
    try {
      const res = await getStockOpnames(1, 10);
      opnamesList = res.items || [];
    } catch (e) {
      console.error(e);
    }
  }

  async function loadAdjustmentsHistory() {
    try {
      const res = await getStockAdjustments(1, 20);
      adjustmentsList = res.items || [];
    } catch (e) {
      console.error(e);
    }
  }

  // Opname calculations
  $: opnameCalculations = variants.map(v => {
    const phys = physicalCounts[v.id] !== undefined ? Number(physicalCounts[v.id]) : v.current_stock;
    const diff = phys - v.current_stock;
    const hpp = Number(v.hpp_last || 0);
    const cost = Math.abs(diff) * hpp;
    return {
      variant: v,
      systemStock: v.current_stock,
      physicalCount: phys,
      difference: diff,
      hpp,
      discrepancyCost: cost
    };
  });

  $: totalShrinkageLoss = opnameCalculations
    .filter(c => c.difference < 0)
    .reduce((sum, c) => sum + c.discrepancyCost, 0);

  $: totalShrinkageUnits = opnameCalculations
    .filter(c => c.difference < 0)
    .reduce((sum, c) => sum + Math.abs(c.difference), 0);

  $: totalSurplusUnits = opnameCalculations
    .filter(c => c.difference > 0)
    .reduce((sum, c) => sum + c.difference, 0);

  async function handleSubmitOpname() {
    if (opnameSubmitting) return;

    const changedItems = opnameCalculations.filter(c => c.difference !== 0);
    if (changedItems.length > 0) {
      const confirmMsg = `Konfirmasi hasil opname:\n- Selisih hilang: ${totalShrinkageUnits} pack (${formatRupiah(totalShrinkageLoss)})\n- Selisih lebih: ${totalSurplusUnits} pack\n\nStok sistem akan diperbarui sesuai hitungan fisik. Lanjutkan?`;
      if (!confirm(confirmMsg)) return;
    }

    opnameSubmitting = true;
    try {
      const payload = {
        notes: opnameNote.trim() ? opnameNote.trim() : null,
        items: opnameCalculations.map(c => ({
          variant_id: c.variant.id,
          physical_count: c.physicalCount,
          notes: c.difference !== 0 ? `Selisih ${c.difference > 0 ? '+' : ''}${c.difference}` : null
        }))
      };

      await createStockOpname(payload);
      alert('Stock opname meja berhasil direkonsiliasi!');
      opnameNote = '';
      await loadData();
    } catch (err) {
      alert('Gagal stock opname: ' + (err.message || 'Error'));
    } finally {
      opnameSubmitting = false;
    }
  }

  async function handleQuickAdjustment() {
    if (!selectedVariantId || adjQuantity <= 0 || adjSubmitting) return;

    adjSubmitting = true;
    try {
      const payload = {
        variant_id: selectedVariantId,
        adjustment_type: adjType,
        quantity: adjQuantity,
        notes: adjNotes.trim() ? adjNotes.trim() : null
      };

      await createStockAdjustment(payload);
      alert(`Penyesuaian stok berhasil dicatat!`);
      selectedVariantId = '';
      adjQuantity = 1;
      adjNotes = '';
      await loadData();
    } catch (err) {
      alert('Gagal mencatat penyesuaian: ' + (err.message || 'Error'));
    } finally {
      adjSubmitting = false;
    }
  }
</script>

<div class="space-y-6">
  <!-- Header & Sub-navigation -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 bg-white p-4 sm:p-5 rounded-2xl border border-slate-200/80 shadow-xs">
    <div>
      <h3 class="text-sm font-bold text-slate-800">Inventaris & Stock Opname</h3>
      <p class="text-xs text-slate-500">Audit fisik meja kejujuran, catat prive owner, dan rekonsiliasi kehilangan</p>
    </div>

    <div class="flex items-center gap-2 self-start sm:self-auto">
      <div class="flex bg-slate-100 p-1 rounded-xl text-xs font-bold">
        <button 
          type="button"
          on:click={() => currentSubTab = 'opname'}
          class="px-3.5 py-1.5 rounded-lg transition-all text-center {currentSubTab === 'opname' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          📋 Stock Opname Meja
        </button>
        <button 
          type="button"
          on:click={() => currentSubTab = 'adjustments'}
          class="px-3.5 py-1.5 rounded-lg transition-all text-center {currentSubTab === 'adjustments' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          🍿 Ngemil (Prive) & Rusak
        </button>
      </div>

      {#if currentSubTab === 'opname'}
        <button 
          type="button"
          on:click={() => showOpnameHistory = !showOpnameHistory}
          class="text-xs font-bold text-slate-700 bg-white hover:bg-slate-50 border border-slate-200/80 px-3 py-1.5 rounded-xl active:scale-95 transition-all shadow-xs"
        >
          {showOpnameHistory ? '← Form Audit' : '📜 Riwayat Audit'}
        </button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="py-16 text-center text-slate-400 text-xs">Memuat data inventaris...</div>
  {:else if error}
    <div class="p-4 bg-rose-50 border border-rose-200 rounded-xl text-rose-700 text-xs">{error}</div>
  {:else if currentSubTab === 'opname'}
    <!-- Stock Opname View -->
    <div class="space-y-3 pb-24">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-sm font-bold text-slate-900">Audit Fisik di Meja</h3>
          <p class="text-[11px] text-slate-500">Hitung jumlah bungkus nyata yang ada di keranjang/meja saat ini</p>
        </div>
      </div>

      {#if showOpnameHistory}
        <!-- Opname History List -->
        {#if opnamesList.length === 0}
          <div class="py-12 text-center text-slate-400 text-xs bg-white rounded-2xl border border-slate-200">
            Belum ada catatan stock opname sebelumnya.
          </div>
        {:else}
          <div class="space-y-2.5">
            {#each opnamesList as op}
              <div class="bg-white border border-slate-200 rounded-2xl p-3 shadow-xs space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-black text-slate-900">
                    {new Date(op.opname_date).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })}
                  </span>
                  <div class="flex gap-1.5">
                    {#if Number(op.total_shrinkage_cost) > 0}
                      <span class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-rose-100 text-rose-700">
                        Hilang -{formatRupiah(op.total_shrinkage_cost)}
                      </span>
                    {/if}
                    {#if Number(op.total_surplus_cost) > 0}
                      <span class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-blue-100 text-blue-700">
                        Lebih +{formatRupiah(op.total_surplus_cost)}
                      </span>
                    {/if}
                  </div>
                </div>

                {#if op.notes}
                  <p class="text-[11px] text-slate-500 italic">"{op.notes}"</p>
                {/if}

                {#if op.items && op.items.length > 0}
                  <div class="pt-2 border-t border-slate-100 text-[11px] space-y-1">
                    {#each op.items as it}
                      {#if it.difference_qty !== 0}
                        <div class="flex justify-between items-center text-slate-600">
                          <span>{it.product_name} ({it.variant_label}): Sistem {it.system_stock} → Fisik {it.physical_count}</span>
                          <span class="font-bold {it.difference_qty < 0 ? 'text-rose-600' : 'text-blue-600'}">
                            {it.difference_qty > 0 ? '+' : ''}{it.difference_qty} pack ({formatRupiah(it.total_discrepancy_cost)})
                          </span>
                        </div>
                      {/if}
                    {/each}
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      {:else}
        <!-- Opname Counting Table Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          {#each opnameCalculations as calc}
            <div class="bg-white border border-slate-200/80 rounded-2xl p-3.5 shadow-xs flex items-center justify-between gap-3 hover:border-slate-300 transition-all">
              <div class="flex-1 min-w-0">
                <h4 class="text-xs font-bold text-slate-900 leading-tight truncate">{calc.variant.product_name}</h4>
                <p class="text-[11px] text-slate-500">{calc.variant.label} ({calc.variant.target_weight_grams}g)</p>
                <div class="mt-1 flex items-center gap-2">
                  <span class="text-[10px] font-semibold text-slate-400">
                    Sistem: <strong class="text-slate-700">{calc.systemStock} pack</strong>
                  </span>
                  {#if calc.difference !== 0}
                    <span class="text-[10px] font-bold px-1.5 py-0.5 rounded-md {calc.difference < 0 ? 'bg-rose-100 text-rose-700' : 'bg-blue-100 text-blue-700'}">
                      {calc.difference > 0 ? `+${calc.difference} pack` : `${calc.difference} pack`} ({formatRupiah(calc.discrepancyCost)})
                    </span>
                  {:else}
                    <span class="text-[10px] font-bold text-emerald-600">✓ Sesuai</span>
                  {/if}
                </div>
              </div>

              <!-- Physical Count Stepper Input -->
              <div class="flex items-center gap-1 bg-slate-50 rounded-xl p-1 border border-slate-200">
                <button 
                  type="button"
                  on:click={() => {
                    const cur = physicalCounts[calc.variant.id] || 0;
                    if (cur > 0) physicalCounts[calc.variant.id] = cur - 1;
                    physicalCounts = { ...physicalCounts };
                  }}
                  aria-label={`Kurangi hitungan fisik ${calc.variant.product_name} ${calc.variant.label}`}
                  class="w-8 h-8 rounded-lg bg-white text-slate-700 font-extrabold text-sm flex items-center justify-center shadow-xs active:scale-90"
                >
                  -
                </button>
                <input 
                  type="number" 
                  min="0"
                  aria-label={`Hitungan fisik ${calc.variant.product_name} ${calc.variant.label}`}
                  bind:value={physicalCounts[calc.variant.id]}
                  class="w-12 text-center text-xs font-black bg-transparent border-0 focus:outline-hidden"
                />
                <button 
                  type="button"
                  on:click={() => {
                    const cur = physicalCounts[calc.variant.id] || 0;
                    physicalCounts[calc.variant.id] = cur + 1;
                    physicalCounts = { ...physicalCounts };
                  }}
                  aria-label={`Tambah hitungan fisik ${calc.variant.product_name} ${calc.variant.label}`}
                  class="w-8 h-8 rounded-lg bg-amber-600 text-white font-extrabold text-sm flex items-center justify-center shadow-xs active:scale-90"
                >
                  +
                </button>
              </div>
            </div>
          {/each}
        </div>

        <!-- Sticky Opname Reconciliation Action Bar -->
        <div class="fixed bottom-20 left-4 right-4 max-w-md mx-auto z-30">
          <div class="bg-slate-900 text-white rounded-2xl p-3.5 shadow-2xl space-y-2 border border-slate-800 animate-slide-up">
            <div class="flex items-center justify-between text-xs">
              <span class="text-slate-400 font-semibold">Total Selisih Hilang (Shrinkage)</span>
              <span class="font-extrabold text-amber-400">
                {totalShrinkageUnits} pack ({formatRupiah(totalShrinkageLoss)})
              </span>
            </div>

            <div class="flex items-center gap-2">
              <input 
                type="text" 
                bind:value={opnameNote}
                placeholder="Catatan opname (opsional)"
                class="flex-1 text-xs p-2 bg-slate-800 text-white border border-slate-700 rounded-xl focus:outline-hidden"
              />
              <button 
                type="button"
                on:click={handleSubmitOpname}
                disabled={opnameSubmitting}
                class="px-4 py-2 bg-amber-500 hover:bg-amber-400 text-slate-950 font-black rounded-xl text-xs whitespace-nowrap active:scale-95 transition-all disabled:opacity-50"
              >
                {opnameSubmitting ? 'Menyimpan...' : 'Simpan & Reconcile'}
              </button>
            </div>
          </div>
        </div>
      {/if}
    </div>

  {:else}
    <!-- Adjustments & Prive Responsive View -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Input Form Card (5 cols on lg) -->
      <div class="lg:col-span-5 bg-white border border-slate-200/80 rounded-2xl p-6 shadow-xs space-y-4">
        <div>
          <h3 class="text-sm font-extrabold text-slate-900 uppercase tracking-wider">Catat Prive / Kerusakan Baru</h3>
          <p class="text-xs text-slate-500">Pencatatan konsumsi sendiri atau kemasan rusak di harga HPP</p>
        </div>

        <!-- Type Selector -->
        <div class="grid grid-cols-2 gap-2">
          <button 
            type="button"
            on:click={() => adjType = 'OWNER_CONSUMPTION'}
            class="py-2.5 px-3 rounded-2xl text-xs font-bold border transition-all text-left {adjType === 'OWNER_CONSUMPTION' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
          >
            <span class="block text-sm mb-0.5">🍿 Ngemil Sendiri</span>
            <span class="text-[10px] text-slate-400 font-normal">Prive dihitung di harga HPP</span>
          </button>
          <button 
            type="button"
            on:click={() => adjType = 'WASTE_DAMAGE'}
            class="py-2.5 px-3 rounded-2xl text-xs font-bold border transition-all text-left {adjType === 'WASTE_DAMAGE' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
          >
            <span class="block text-sm mb-0.5">💥 Rusak / Bocor</span>
            <span class="text-[10px] text-slate-400 font-normal">Kemasan bocor atau basi</span>
          </button>
        </div>

        <!-- Variant select -->
        <div class="space-y-1">
          <label for="adj-variant-select" class="text-xs font-bold text-slate-800 block">Pilih Snack</label>
          <select 
            id="adj-variant-select"
            bind:value={selectedVariantId}
            class="w-full text-xs p-2.5 bg-slate-50 border border-slate-200 rounded-xl focus:border-amber-600 outline-none"
          >
            <option value="">-- Pilih Varian Snack --</option>
            {#each variants as v}
              <option value={v.id} disabled={v.current_stock <= 0}>
                {v.product_name} - {v.label} (Stok: {v.current_stock} pack | HPP: {formatRupiah(v.hpp_last)})
              </option>
            {/each}
          </select>
        </div>

        <!-- Quantity input -->
        <div class="space-y-1">
          <label for="adj-quantity-input" class="text-xs font-bold text-slate-800 block">Jumlah (Bungkus / Pack)</label>
          <div class="flex items-center gap-2">
            <input 
              id="adj-quantity-input"
              type="number" 
              min="1"
              bind:value={adjQuantity}
              class="w-24 text-xs p-2.5 bg-slate-50 border border-slate-200 rounded-xl font-bold"
            />
            <div class="flex gap-1.5">
              <button 
                type="button" 
                on:click={() => adjQuantity = 1}
                class="px-2.5 py-1.5 bg-slate-100 hover:bg-slate-200 text-slate-700 rounded-lg text-xs font-bold"
              >
                1 pack
              </button>
              <button 
                type="button" 
                on:click={() => adjQuantity = 2}
                class="px-2.5 py-1.5 bg-slate-100 hover:bg-slate-200 text-slate-700 rounded-lg text-xs font-bold"
              >
                2 pack
              </button>
            </div>
          </div>
        </div>

        <!-- Notes -->
        <div class="space-y-1">
          <label for="adj-notes-input" class="text-xs font-bold text-slate-800 block">Catatan Tambahan</label>
          <input 
            id="adj-notes-input"
            type="text" 
            bind:value={adjNotes}
            placeholder="Misal: Buat nemenin lembur, sealer bocor di sudut"
            class="w-full text-xs p-2.5 bg-slate-50 border border-slate-200 rounded-xl focus:border-amber-600 outline-none"
          />
        </div>

        <button 
          type="button"
          on:click={handleQuickAdjustment}
          disabled={!selectedVariantId || adjSubmitting}
          class="w-full py-3 bg-slate-900 hover:bg-slate-800 text-white font-black rounded-xl text-xs active:scale-98 transition-all disabled:opacity-40"
        >
          {adjSubmitting ? 'Menyimpan...' : 'Simpan Penyesuaian'}
        </button>
      </div>

      <!-- Historical Adjustments Table (7 cols on lg) -->
      <div class="lg:col-span-7 bg-white border border-slate-200/80 rounded-2xl p-6 shadow-xs space-y-3">
        <h4 class="text-xs font-extrabold text-slate-900 uppercase tracking-wider">Riwayat Penyesuaian Terakhir</h4>
        {#if adjustmentsList.length === 0}
          <div class="py-12 text-center text-slate-400 text-xs bg-slate-50 rounded-2xl border border-dashed border-slate-200">
            Belum ada catatan penyesuaian stok.
          </div>
        {:else}
          <div class="space-y-2 max-h-[500px] overflow-y-auto pr-1">
            {#each adjustmentsList as a}
              <div class="bg-slate-50/70 border border-slate-200/60 rounded-2xl p-3 flex items-center justify-between hover:bg-slate-100/70 transition-all">
                <div>
                  <div class="flex items-center gap-1.5 mb-0.5">
                    <span class="text-xs font-bold text-slate-900">
                      {a.product_name} {#if a.variant_label}({a.variant_label}){/if}
                    </span>
                    <span class="text-[9px] font-bold px-1.5 py-0.5 rounded-md {a.adjustment_type === 'OWNER_CONSUMPTION' ? 'bg-amber-100 text-amber-800' : a.adjustment_type === 'WASTE_DAMAGE' ? 'bg-rose-100 text-rose-800' : 'bg-slate-100 text-slate-700'}">
                      {a.adjustment_type === 'OWNER_CONSUMPTION' ? 'Ngemil' : a.adjustment_type === 'WASTE_DAMAGE' ? 'Rusak' : a.adjustment_type}
                    </span>
                  </div>
                  <p class="text-[10px] text-slate-400">
                    {new Date(a.created_at).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })}
                    {#if a.notes}• "{a.notes}"{/if}
                  </p>
                </div>

                <div class="text-right">
                  <p class="text-xs font-black font-mono text-slate-800">{a.quantity} {a.bulk_lot_id ? 'gram' : 'pack'}</p>
                  <p class="text-[10px] text-slate-500 font-mono font-medium">{formatRupiah(a.cost_amount)}</p>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  {/if}
</div>
