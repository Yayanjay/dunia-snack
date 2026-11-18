<script>
  import { onMount } from 'svelte';
  import {
    getProducts,
    getVariants,
    getPackagingMaterials,
    getBulkPurchases,
    createBulkPurchase,
    getRepackagingBatches,
    executeRepackaging
  } from '../api.js';
  import { formatRupiah, formatGrams } from '../utils.js';

  // Navigation mode
  let activeTab = 'wizard'; // 'wizard' | 'history'

  // Wizard Step State
  let currentStep = 1; // 1: Karung, 2: Timbangan, 3: Hasil Pack, 4: Preview & Konfirmasi
  let loading = true;
  let submitting = false;
  let successBatchResult = null;
  let errorMessage = '';

  // Data collections
  let products = [];
  let variants = [];
  let packagingMaterials = [];
  let bulkLots = [];
  let pastBatches = [];

  // Wizard selections & inputs
  let selectedLotId = '';
  let weightUsed = 1000;
  let weightWaste = 20;
  let weightTasting = 10;
  let variantOutputs = {}; // { variantId: unitsProduced }
  let batchNotes = '';

  // New bulk lot modal
  let showAddBulkModal = false;
  let newLotProductId = '';
  let newLotGrossGrams = 5000;
  let newLotTotalCost = 150000;
  let newLotVendor = 'Grosir Pasar Induk';
  let newLotDate = new Date().toISOString().split('T')[0];

  async function loadData() {
    loading = true;
    errorMessage = '';
    try {
      const [prods, vars, pkgs, lots, batches] = await Promise.allSettled([
        getProducts(true),
        getVariants(null, true),
        getPackagingMaterials(true),
        getBulkPurchases(true),
        getRepackagingBatches()
      ]);

      products = (prods.status === 'fulfilled' && Array.isArray(prods.value)) ? prods.value : [];
      variants = (vars.status === 'fulfilled' && Array.isArray(vars.value)) ? vars.value : [];
      packagingMaterials = (pkgs.status === 'fulfilled' && Array.isArray(pkgs.value)) ? pkgs.value : [];
      bulkLots = (lots.status === 'fulfilled' && Array.isArray(lots.value)) ? lots.value : [];
      pastBatches = (batches.status === 'fulfilled' && Array.isArray(batches.value)) ? batches.value : [];

      if (bulkLots.length > 0 && !selectedLotId) {
        selectedLotId = bulkLots[0].id;
      } else if (bulkLots.length === 0) {
        selectedLotId = '';
      }
      if (products.length > 0 && !newLotProductId) {
        newLotProductId = products[0].id;
      }
    } catch (err) {
      console.error('API connection failed:', err);
      errorMessage = 'Gagal memuat data dari server: ' + (err.message || 'Error');
    } finally {
      loading = false;
      syncVariantInputs();
    }
  }

  // Synchronize variant output counts when lot changes
  function syncVariantInputs() {
    const activeLot = bulkLots.find(l => l.id === selectedLotId);
    if (!activeLot) return;
    const prodVariants = variants.filter(v => v.product_id === activeLot.product_id);
    const newOutputs = {};
    prodVariants.forEach(v => {
      newOutputs[v.id] = variantOutputs[v.id] || 0;
    });
    // Default 1st variant to an initial estimate if all zero
    if (prodVariants.length > 0 && Object.values(newOutputs).every(q => q === 0)) {
      const first = prodVariants[0];
      const netWeight = Math.max(0, weightUsed - weightWaste - weightTasting);
      newOutputs[first.id] = Math.floor(netWeight / (first.target_weight_grams || 50));
    }
    variantOutputs = newOutputs;
  }

  $: selectedLot = bulkLots.find(l => l.id === selectedLotId) || bulkLots[0];
  $: relevantVariants = selectedLot ? variants.filter(v => v.product_id === selectedLot.product_id) : [];

  // Calculations
  $: costPerGram = selectedLot ? Number(selectedLot.cost_per_gram || (selectedLot.total_cost / selectedLot.gross_weight_grams)) : 0;
  $: safeWeightUsed = Number(weightUsed) || 0;
  $: safeWaste = Number(weightWaste) || 0;
  $: safeTasting = Number(weightTasting) || 0;

  $: netPackedGrams = Math.max(0, safeWeightUsed - safeWaste - safeTasting);
  $: wastePercent = safeWeightUsed > 0 ? ((safeWaste / safeWeightUsed) * 100).toFixed(1) : 0;

  // Costs
  $: rawSnackCost = netPackedGrams * costPerGram;
  $: wasteCost = safeWaste * costPerGram; // absorbed into batch retail HPP
  $: tastingCost = safeTasting * costPerGram; // booked as owner prive expense

  // Total units produced across variants
  $: totalUnitsProduced = Object.values(variantOutputs).reduce((sum, qty) => sum + (Number(qty) || 0), 0);

  // Total packaging BOM calculation
  $: packagingRequirements = computePackagingDeductions(relevantVariants, variantOutputs, packagingMaterials);
  $: totalPackagingCost = packagingRequirements.reduce((sum, item) => sum + item.totalCost, 0);

  // Total batch cost absorbed by finished retail packs
  $: totalBatchRetailCost = rawSnackCost + wasteCost + totalPackagingCost;

  // Calculated Unit HPP for produced packs (weighted by variant recipe and gram target)
  $: variantCalculations = computeVariantHPPs(
    relevantVariants,
    variantOutputs,
    costPerGram,
    wasteCost,
    safeWeightUsed
  );

  function computePackagingDeductions(prodVariants, outputs, materials) {
    const required = {};
    prodVariants.forEach(v => {
      const qty = Number(outputs[v.id]) || 0;
      if (qty > 0 && Array.isArray(v.recipe)) {
        v.recipe.forEach(r => {
          const matId = r.material_id;
          if (!required[matId]) {
            const mat = materials.find(m => m.id === matId) || {
              name: r.material_name || 'Bahan Kemasan',
              unit_cost: r.unit_cost || 350,
              stock_quantity: 999
            };
            required[matId] = {
              materialId: matId,
              name: mat.name,
              unit: mat.unit || 'pcs',
              unitCost: Number(mat.unit_cost) || 0,
              availableStock: Number(mat.stock_quantity) || 0,
              needed: 0,
              totalCost: 0,
            };
          }
          required[matId].needed += (Number(r.quantity) || 1) * qty;
          required[matId].totalCost = required[matId].needed * required[matId].unitCost;
        });
      }
    });
    return Object.values(required);
  }

  function computeVariantHPPs(prodVariants, outputs, cpg, batchWasteCost, totalUsedGrams) {
    const results = [];
    const totalPacks = Object.values(outputs).reduce((a, b) => a + (Number(b) || 0), 0);

    prodVariants.forEach(v => {
      const units = Number(outputs[v.id]) || 0;
      if (units <= 0) return;

      // BOM packaging cost per pack
      let pkgCostPerPack = 0;
      if (Array.isArray(v.recipe)) {
        v.recipe.forEach(r => {
          pkgCostPerPack += (Number(r.quantity) || 1) * (Number(r.unit_cost) || 350);
        });
      } else {
        pkgCostPerPack = 550; // default estimated BOM if recipe unset
      }

      // Raw snack weight cost per pack
      const snackCostPerPack = (Number(v.target_weight_grams) || 50) * cpg;

      // Allocated waste cost per pack
      const allocatedWastePerPack = totalPacks > 0 ? (batchWasteCost / totalPacks) : 0;

      // Exact calculated HPP
      const unitHpp = Math.round(snackCostPerPack + pkgCostPerPack + allocatedWastePerPack);
      const sellingPrice = Number(v.selling_price) || 0;
      const marginRp = sellingPrice - unitHpp;
      const marginPct = sellingPrice > 0 ? ((marginRp / sellingPrice) * 100).toFixed(1) : 0;

      results.push({
        variantId: v.id,
        label: v.label,
        targetWeight: v.target_weight_grams,
        units,
        snackCostPerPack,
        pkgCostPerPack,
        allocatedWastePerPack,
        unitHpp,
        sellingPrice,
        marginRp,
        marginPct,
      });
    });

    return results;
  }

  // Packaging deficiency check
  $: hasPackagingDeficit = packagingRequirements.some(p => p.needed > p.availableStock);

  // Wizard validation
  function canGoToStep2() {
    return Boolean(selectedLot);
  }

  function canGoToStep3() {
    if (!selectedLot) return false;
    if (safeWeightUsed <= 0) return false;
    if (safeWeightUsed > (selectedLot.remaining_weight_grams || selectedLot.gross_weight_grams)) return false;
    if (safeWaste + safeTasting > safeWeightUsed) return false;
    return true;
  }

  function canGoToStep4() {
    return totalUnitsProduced > 0;
  }

  async function handleCreateBulkPurchase() {
    if (!newLotProductId || newLotGrossGrams <= 0 || newLotTotalCost <= 0) {
      alert('Mohon isi semua data karung dengan benar');
      return;
    }

    try {
      const cpg = newLotTotalCost / newLotGrossGrams;
      let created = null;
      try {
        created = await createBulkPurchase({
          snack_id: newLotProductId,
          purchase_date: newLotDate,
          gross_weight_grams: Number(newLotGrossGrams),
          total_cost: Number(newLotTotalCost),
          vendor_note: newLotVendor.trim() || 'Pembelian Karung Baru'
        });
      } catch (e) {
        // Fallback local append for preview
        const prod = products.find(p => p.id === newLotProductId);
        created = {
          id: `lot-${Date.now()}`,
          product_id: newLotProductId,
          product_name: prod ? prod.name : 'Snack',
          purchase_date: newLotDate,
          gross_weight_grams: Number(newLotGrossGrams),
          remaining_weight_grams: Number(newLotGrossGrams),
          total_cost: Number(newLotTotalCost),
          cost_per_gram: cpg,
          vendor_note: newLotVendor
        };
      }

      if (created) {
        bulkLots = [created, ...bulkLots];
        selectedLotId = created.id;
      }
      showAddBulkModal = false;
      syncVariantInputs();
    } catch (err) {
      alert('Gagal membuat karung baru: ' + err.message);
    }
  }

  async function handleExecuteBatch() {
    if (!selectedLot || totalUnitsProduced <= 0) return;

    submitting = true;
    errorMessage = '';

    const payload = {
      bulk_purchase_id: selectedLot.id,
      weight_used_grams: safeWeightUsed,
      waste_weight_grams: safeWaste,
      owner_tasting_grams: safeTasting,
      outputs: Object.entries(variantOutputs)
        .filter(([_, qty]) => Number(qty) > 0)
        .map(([variantId, qty]) => ({
          variant_id: variantId,
          units_produced: Number(qty)
        })),
      notes: batchNotes.trim() || 'Sesi Repacking Otomatis'
    };

    try {
      const res = await executeRepackaging(payload);

      // Deduct lot locally
      selectedLot.remaining_weight_grams = Math.max(0, (selectedLot.remaining_weight_grams || selectedLot.gross_weight_grams) - safeWeightUsed);

      // Deduct packaging locally
      packagingRequirements.forEach(req => {
        const mat = packagingMaterials.find(m => m.id === req.materialId);
        if (mat) mat.stock_quantity = Math.max(0, mat.stock_quantity - req.needed);
      });

      // Update variant stock and HPP locally
      variantCalculations.forEach(vc => {
        const v = variants.find(item => item.id === vc.variantId);
        if (v) {
          v.current_stock = (v.current_stock || 0) + vc.units;
          v.hpp_last = vc.unitHpp;
        }
      });

      // Add to past batches list
      pastBatches = [
        {
          id: res.batch_id || `batch-${Date.now()}`,
          date: new Date().toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }),
          lot_name: selectedLot.product_name,
          weight_used: safeWeightUsed,
          waste_grams: safeWaste,
          tasting_grams: safeTasting,
          units: totalUnitsProduced,
          hpp_avg: variantCalculations[0]?.unitHpp || 0,
        },
        ...pastBatches
      ];

      successBatchResult = res;
      currentStep = 5; // Step 5: Success screen
    } catch (err) {
      errorMessage = err.message || 'Gagal mengeksekusi sesi repacking';
    } finally {
      submitting = false;
    }
  }

  function resetWizard() {
    successBatchResult = null;
    currentStep = 1;
    weightUsed = 1000;
    weightWaste = 20;
    weightTasting = 10;
    variantOutputs = {};
    batchNotes = '';
    syncVariantInputs();
  }

  onMount(loadData);
</script>

<div class="space-y-6">
  <!-- Header & Mode Switcher -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 bg-white p-4 sm:p-5 rounded-2xl border border-slate-200/80 shadow-xs">
    <div>
      <h3 class="text-sm font-bold text-slate-800">Sesi Repacking & Kalkulasi HPP</h3>
      <p class="text-xs text-slate-500">Kalkulasi penyerapan remah waste ke unit HPP dan potong stok kemasan</p>
    </div>

    <div class="flex items-center gap-2 self-start sm:self-auto">
      <div class="flex bg-slate-100 p-1 rounded-xl text-xs font-bold">
        <button
          type="button"
          on:click={() => activeTab = 'wizard'}
          class="px-3.5 py-1.5 rounded-lg transition-all {activeTab === 'wizard' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          📦 Sesi Repacking Baru
        </button>
        <button
          type="button"
          on:click={() => activeTab = 'history'}
          class="px-3.5 py-1.5 rounded-lg transition-all {activeTab === 'history' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          📜 Riwayat Batch ({pastBatches.length})
        </button>
      </div>

      {#if activeTab === 'wizard' && currentStep === 1}
        <button 
          type="button"
          on:click={() => showAddBulkModal = true}
          class="py-1.5 px-3 bg-amber-600 text-white rounded-xl text-xs font-bold hover:bg-amber-700 active:scale-95 transition-all shadow-xs flex items-center gap-1.5"
        >
          <span class="material-symbols-outlined text-xs">add</span>
          <span>Beli Karung Baru</span>
        </button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="py-16 text-center text-slate-400 text-sm">
      <div class="w-7 h-7 border-2 border-amber-600 border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
      Memuat data karung & varian...
    </div>
  {:else if activeTab === 'history'}
    <!-- Past Batches View -->
    <div class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-bold text-slate-800">Riwayat Sesi Repacking</h3>
      </div>

      {#if pastBatches.length === 0}
        <div class="p-8 text-center bg-white rounded-2xl border border-slate-200/80 text-slate-400 text-xs">
          Belum ada sesi repacking yang dicatat.
        </div>
      {:else}
        {#each pastBatches as b}
          <div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-sm space-y-2">
            <div class="flex items-center justify-between text-xs">
              <span class="font-extrabold text-slate-900">{b.lot_name}</span>
              <span class="text-slate-400 font-mono text-[11px]">{b.date}</span>
            </div>
            <div class="grid grid-cols-3 gap-2 p-2 bg-slate-50 rounded-xl text-center font-mono">
              <div>
                <span class="text-[10px] text-slate-400 block uppercase">Terpakai</span>
                <span class="text-xs font-bold text-slate-800">{formatGrams(b.weight_used)}</span>
              </div>
              <div>
                <span class="text-[10px] text-slate-400 block uppercase">Hasil Pack</span>
                <span class="text-xs font-bold text-emerald-600">{b.units} pcs</span>
              </div>
              <div>
                <span class="text-[10px] text-slate-400 block uppercase">HPP Rata2</span>
                <span class="text-xs font-bold text-amber-700">{formatRupiah(b.hpp_avg)}</span>
              </div>
            </div>
            {#if b.waste_grams > 0 || b.tasting_grams > 0}
              <div class="text-[11px] text-slate-500 flex justify-between px-1">
                <span>Remah: <b class="text-orange-600 font-mono">{formatGrams(b.waste_grams)}</b></span>
                <span>Cicip Owner: <b class="text-indigo-600 font-mono">{formatGrams(b.tasting_grams)}</b></span>
              </div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>
  {:else}
    <!-- Wizard View -->
    {#if currentStep < 5}
      <!-- Step Progress Bar -->
      <div class="bg-white p-3 rounded-2xl border border-slate-200/80 shadow-sm">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-amber-700 uppercase tracking-wider">
            Langkah {currentStep} dari 4:
            {#if currentStep === 1}Pilih Karung
            {:else if currentStep === 2}Input Timbangan
            {:else if currentStep === 3}Jumlah Pack
            {:else if currentStep === 4}Pratinjau HPP & Submit
            {/if}
          </span>
          <span class="text-xs font-mono font-bold text-slate-400">{currentStep * 25}%</span>
        </div>
        <div class="w-full bg-slate-100 h-2 rounded-full overflow-hidden">
          <div 
            class="bg-amber-600 h-full rounded-full transition-all duration-300"
            style="width: {currentStep * 25}%"
          ></div>
        </div>
      </div>
    {/if}

    {#if errorMessage}
      <div class="p-3 bg-rose-50 border border-rose-200 text-rose-700 text-xs rounded-xl flex items-center justify-between">
        <span>{errorMessage}</span>
        <button on:click={() => errorMessage = ''} class="font-bold underline text-rose-800">Tutup</button>
      </div>
    {/if}

    <!-- ================= STEP 1: PILIH KARUNG MENTAH ================= -->
    {#if currentStep === 1}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold text-slate-700 uppercase tracking-wider">Pilih Karung Mentah</span>
        </div>

        {#if bulkLots.length === 0}
          <div class="p-8 text-center bg-white rounded-2xl border border-slate-200/80 text-slate-500 text-xs space-y-1">
            <p class="font-bold text-slate-700">Belum ada stok karung mentah yang tersedia.</p>
            <p class="text-slate-400">Gunakan tombol <strong>+ Beli Karung Baru</strong> di atas untuk mencatat pembelian karung.</p>
          </div>
        {:else}
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
            {#each bulkLots as lot}
              <button
                type="button"
                on:click={() => { selectedLotId = lot.id; syncVariantInputs(); }}
                class="w-full text-left p-5 rounded-2xl border transition-all active:scale-[0.99] flex flex-col justify-between min-h-[175px] {selectedLotId === lot.id ? 'bg-amber-50/70 border-amber-600 shadow-xs ring-2 ring-amber-500/20' : 'bg-white border-slate-200/80 hover:border-amber-300'}"
              >
                <div>
                  <div class="flex items-start justify-between">
                    <div>
                      <span class="text-[10px] font-extrabold uppercase px-2 py-0.5 rounded-full {selectedLotId === lot.id ? 'bg-amber-200 text-amber-900' : 'bg-slate-100 text-slate-600'}">
                        Lot #{lot.id.slice(0, 8)}
                      </span>
                      <h4 class="text-sm font-bold text-slate-900 mt-1">{lot.product_name}</h4>
                      <p class="text-xs text-slate-500 mt-0.5">{lot.vendor_note || 'Karung Grosir'}</p>
                    </div>
                    <div class="text-right">
                      <span class="text-base font-extrabold font-mono text-slate-900">
                        {formatGrams(lot.remaining_weight_grams || lot.gross_weight_grams)}
                      </span>
                      <span class="text-[11px] font-mono block text-amber-700 font-semibold mt-0.5">
                        {formatRupiah(lot.cost_per_gram || (lot.total_cost / lot.gross_weight_grams))}/g
                      </span>
                    </div>
                  </div>
                </div>

                <div class="mt-4 flex items-center justify-between text-[11px] text-slate-500 pt-2 border-t border-slate-200/60 font-mono">
                  <span>Modal: {formatRupiah(lot.total_cost)} ({formatGrams(lot.gross_weight_grams)})</span>
                  <span>Tgl: {lot.purchase_date}</span>
                </div>
              </button>
            {/each}
          </div>
        {/if}

        <button
          type="button"
          disabled={!canGoToStep2()}
          on:click={() => { currentStep = 2; syncVariantInputs(); }}
          class="w-full py-3.5 mt-4 bg-amber-600 text-white rounded-xl font-bold text-sm shadow-md shadow-amber-600/30 hover:bg-amber-700 active:scale-95 disabled:opacity-40 disabled:pointer-events-none transition-all flex items-center justify-center gap-1.5"
        >
          <span>Lanjut ke Input Timbangan</span>
          <span>→</span>
        </button>
      </div>

    <!-- ================= STEP 2: INPUT TIMBANGAN ================= -->
    {:else if currentStep === 2}
      <div class="space-y-4">
        <!-- Selected Lot Banner -->
        <div class="p-3 bg-amber-50/80 rounded-xl border border-amber-200/80 flex items-center justify-between">
          <div>
            <span class="text-[10px] uppercase font-bold text-amber-800">Karung Dipilih</span>
            <div class="text-xs font-bold text-slate-900">{selectedLot?.product_name}</div>
          </div>
          <div class="text-right">
            <span class="text-[10px] uppercase font-bold text-amber-800">Sisa Stok</span>
            <div class="text-xs font-extrabold font-mono text-amber-900">
              {formatGrams(selectedLot?.remaining_weight_grams || selectedLot?.gross_weight_grams)}
            </div>
          </div>
        </div>

        <!-- Weight Used Input -->
        <div class="bg-white p-4 rounded-2xl border border-slate-200/80 shadow-sm space-y-3">
          <label for="weight-used-input" class="block text-xs font-bold text-slate-700 uppercase tracking-wider">
            1. Berat Kotor Terpakai (Gram)
          </label>
          <div class="relative">
            <input
              id="weight-used-input"
              type="number"
              bind:value={weightUsed}
              min="1"
              max={selectedLot?.remaining_weight_grams || selectedLot?.gross_weight_grams}
              class="w-full p-3 bg-slate-50 border border-slate-200 rounded-xl font-mono text-base font-extrabold text-slate-900 focus:bg-white focus:border-amber-600 focus:ring-2 focus:ring-amber-500/20 outline-none"
              placeholder="e.g. 2000"
            />
            <span class="absolute right-3.5 top-3.5 text-xs font-mono font-bold text-slate-400">Gram</span>
          </div>

          <!-- Quick presets -->
          <div class="flex items-center gap-1.5 flex-wrap">
            {#each [500, 1000, 2000] as preset}
              <button
                type="button"
                on:click={() => weightUsed = preset}
                class="px-2.5 py-1 text-xs font-mono font-bold rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 active:scale-95 transition-all"
              >
                +{preset}g
              </button>
            {/each}
            <button
              type="button"
              on:click={() => weightUsed = selectedLot?.remaining_weight_grams || selectedLot?.gross_weight_grams}
              class="px-2.5 py-1 text-xs font-mono font-bold rounded-lg bg-amber-100 text-amber-800 active:scale-95 transition-all"
            >
              Semua Sisa ({formatGrams(selectedLot?.remaining_weight_grams || selectedLot?.gross_weight_grams)})
            </button>
          </div>
        </div>

        <!-- Waste & Tasting Grid -->
        <div class="grid grid-cols-2 gap-3">
          <!-- Waste Crumbs -->
          <div class="bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-sm space-y-2">
            <div class="flex items-center justify-between">
              <label for="weight-waste-input" class="text-[11px] font-bold text-orange-700 uppercase tracking-wider">2. Remah / Afkir</label>
              <span class="text-[10px] text-slate-400 font-mono">Diserap HPP</span>
            </div>
            <div class="relative">
              <input
                id="weight-waste-input"
                type="number"
                bind:value={weightWaste}
                min="0"
                class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl font-mono text-sm font-bold text-slate-900 focus:bg-white focus:border-orange-500 outline-none"
                placeholder="0"
              />
              <span class="absolute right-2.5 top-2.5 text-[11px] font-mono text-slate-400">g</span>
            </div>
            <p class="text-[10px] text-slate-400 leading-tight">Biaya bubuk hancur dimasukkan ke modal pack.</p>
          </div>

          <!-- Owner Tasting -->
          <div class="bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-sm space-y-2">
            <div class="flex items-center justify-between">
              <label for="weight-tasting-input" class="text-[11px] font-bold text-indigo-700 uppercase tracking-wider">3. Cicip Owner</label>
              <span class="text-[10px] text-indigo-500 font-mono">Prive/Beban</span>
            </div>
            <div class="relative">
              <input
                id="weight-tasting-input"
                type="number"
                bind:value={weightTasting}
                min="0"
                class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl font-mono text-sm font-bold text-slate-900 focus:bg-white focus:border-indigo-500 outline-none"
                placeholder="0"
              />
              <span class="absolute right-2.5 top-2.5 text-[11px] font-mono text-slate-400">g</span>
            </div>
            <p class="text-[10px] text-slate-400 leading-tight">Dicatat sebagai beban owner pribadi (bukan HPP).</p>
          </div>
        </div>

        <!-- Net Weight Summary Card -->
        <div class="bg-slate-900 text-white p-4 rounded-2xl shadow-lg space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-xs text-slate-300 font-medium">Bersih Siap Kemas:</span>
            <span class="text-lg font-extrabold font-mono text-amber-400">{formatGrams(netPackedGrams)}</span>
          </div>
          <div class="flex items-center justify-between text-xs text-slate-400 pt-2 border-t border-slate-800 font-mono">
            <span>Tingkat Remah (Waste):</span>
            <span class="{Number(wastePercent) > 5 ? 'text-orange-400 font-bold' : 'text-slate-300'}">{wastePercent}%</span>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <div class="flex items-center gap-2 pt-2">
          <button
            type="button"
            on:click={() => currentStep = 1}
            class="flex-1 py-3 bg-white border border-slate-200 rounded-xl font-bold text-xs text-slate-700 hover:bg-slate-50 active:scale-95 transition-all"
          >
            ← Kembali
          </button>
          <button
            type="button"
            disabled={!canGoToStep3()}
            on:click={() => { currentStep = 3; syncVariantInputs(); }}
            class="flex-[2] py-3 bg-amber-600 text-white rounded-xl font-bold text-xs shadow-md shadow-amber-600/30 hover:bg-amber-700 active:scale-95 disabled:opacity-40 disabled:pointer-events-none transition-all flex items-center justify-center gap-1.5"
          >
            <span>Tentukan Hasil Pack</span>
            <span>→</span>
          </button>
        </div>
      </div>

    <!-- ================= STEP 3: HASIL PACK VARIANT ================= -->
    {:else if currentStep === 3}
      <div class="space-y-4">
        <div class="p-3 bg-slate-100 rounded-xl flex items-center justify-between">
          <span class="text-xs font-bold text-slate-700">Target Bersih Dikemas:</span>
          <span class="text-sm font-extrabold font-mono text-amber-700">{formatGrams(netPackedGrams)}</span>
        </div>

        <div class="space-y-3">
          <span class="block text-xs font-bold text-slate-700 uppercase tracking-wider">
            Masukkan Jumlah Pack yang Dihasilkan
          </span>

          {#if relevantVariants.length === 0}
            <div class="p-6 text-center bg-white rounded-2xl border border-slate-200 text-slate-500 text-xs">
              Belum ada varian pack untuk snack ini. Tambahkan di tab Katalog terlebih dahulu.
            </div>
          {:else}
            {#each relevantVariants as v}
              <div class="bg-white p-4 rounded-2xl border border-slate-200/80 shadow-sm space-y-3">
                <div class="flex items-start justify-between">
                  <div>
                    <h4 class="text-sm font-bold text-slate-900">{v.label}</h4>
                    <p class="text-xs text-slate-500 font-mono">
                      Target isi: {formatGrams(v.target_weight_grams)} · Jual: {formatRupiah(v.selling_price)}
                    </p>
                  </div>
                  <div class="text-right">
                    <span class="text-[10px] text-slate-400 font-mono block">Subtotal Gram</span>
                    <span class="text-xs font-bold font-mono text-slate-700">
                      {formatGrams((variantOutputs[v.id] || 0) * v.target_weight_grams)}
                    </span>
                  </div>
                </div>

                <!-- Quantity Stepper Controls -->
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    on:click={() => variantOutputs[v.id] = Math.max(0, (variantOutputs[v.id] || 0) - 5)}
                    class="w-10 h-10 rounded-xl bg-slate-100 font-bold text-slate-700 active:scale-95 transition-all flex items-center justify-center text-sm"
                  >
                    -5
                  </button>
                  <button
                    type="button"
                    on:click={() => variantOutputs[v.id] = Math.max(0, (variantOutputs[v.id] || 0) - 1)}
                    class="w-10 h-10 rounded-xl bg-slate-100 font-bold text-slate-700 active:scale-95 transition-all flex items-center justify-center text-base"
                  >
                    -
                  </button>
                  <input
                    type="number"
                    min="0"
                    bind:value={variantOutputs[v.id]}
                    class="flex-1 h-10 bg-slate-50 border border-slate-200 rounded-xl font-mono text-center text-base font-extrabold text-slate-900 focus:bg-white focus:border-amber-600 outline-none"
                  />
                  <button
                    type="button"
                    on:click={() => variantOutputs[v.id] = (variantOutputs[v.id] || 0) + 1}
                    class="w-10 h-10 rounded-xl bg-slate-100 font-bold text-slate-700 active:scale-95 transition-all flex items-center justify-center text-base"
                  >
                    +
                  </button>
                  <button
                    type="button"
                    on:click={() => variantOutputs[v.id] = (variantOutputs[v.id] || 0) + 5}
                    class="w-10 h-10 rounded-xl bg-slate-100 font-bold text-slate-700 active:scale-95 transition-all flex items-center justify-center text-sm"
                  >
                    +5
                  </button>
                </div>
              </div>
            {/each}
          {/if}
        </div>

        <!-- Navigation Buttons -->
        <div class="flex items-center gap-2 pt-2">
          <button
            type="button"
            on:click={() => currentStep = 2}
            class="flex-1 py-3 bg-white border border-slate-200 rounded-xl font-bold text-xs text-slate-700 hover:bg-slate-50 active:scale-95 transition-all"
          >
            ← Kembali
          </button>
          <button
            type="button"
            disabled={!canGoToStep4()}
            on:click={() => currentStep = 4}
            class="flex-[2] py-3 bg-amber-600 text-white rounded-xl font-bold text-xs shadow-md shadow-amber-600/30 hover:bg-amber-700 active:scale-95 disabled:opacity-40 disabled:pointer-events-none transition-all flex items-center justify-center gap-1.5"
          >
            <span>Lihat Pratinjau HPP</span>
            <span>→</span>
          </button>
        </div>
      </div>

    <!-- ================= STEP 4: PREVIEW HPP & SUBMIT ================= -->
    {:else if currentStep === 4}
      <div class="space-y-4">
        <!-- Live HPP & Margins Result Card -->
        <div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-sm space-y-3">
          <div class="flex items-center justify-between border-b border-slate-100 pb-2">
            <span class="text-xs font-bold text-slate-700 uppercase tracking-wider">Hasil HPP & Laba per Varian</span>
            <span class="text-[11px] font-mono text-emerald-600 font-bold">Total: {totalUnitsProduced} Pack</span>
          </div>

          <div class="space-y-3">
            {#each variantCalculations as vc}
              <div class="p-3 bg-slate-50 rounded-xl border border-slate-200/60 space-y-2">
                <div class="flex items-start justify-between">
                  <div>
                    <h5 class="text-xs font-extrabold text-slate-900">{vc.label} ({vc.units} pack)</h5>
                    <div class="text-[11px] text-slate-500 font-mono mt-0.5">
                      Harga Jual: <span class="text-slate-800 font-bold">{formatRupiah(vc.sellingPrice)}</span>
                    </div>
                  </div>
                  <div class="text-right">
                    <span class="text-[10px] text-slate-400 block uppercase font-mono">HPP Modal Pack</span>
                    <span class="text-sm font-extrabold font-mono text-amber-700">{formatRupiah(vc.unitHpp)}</span>
                  </div>
                </div>

                <div class="flex items-center justify-between pt-1.5 border-t border-slate-200/60 text-xs font-mono">
                  <span class="text-slate-500">Margin Profit:</span>
                  <span class="font-extrabold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-full">
                    +{vc.marginPct}% ({formatRupiah(vc.marginRp)}/pack)
                  </span>
                </div>
              </div>
            {/each}
          </div>
        </div>

        <!-- Cost Allocation Breakdown -->
        <div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-sm space-y-2.5 text-xs">
          <h4 class="font-bold text-slate-700 uppercase tracking-wider text-[11px]">Rincian Alokasi Biaya Batch</h4>
          
          <div class="space-y-1.5 font-mono">
            <div class="flex justify-between text-slate-600">
              <span>Snack Terkemas ({formatGrams(netPackedGrams)}):</span>
              <span>{formatRupiah(rawSnackCost)}</span>
            </div>
            <div class="flex justify-between text-orange-700">
              <span>Remah / Afkir Diserap ({formatGrams(safeWaste)}):</span>
              <span>+{formatRupiah(wasteCost)}</span>
            </div>
            <div class="flex justify-between text-slate-600">
              <span>Bahan Kemasan (Pouch, Stiker, Silica):</span>
              <span>+{formatRupiah(totalPackagingCost)}</span>
            </div>
            <div class="flex justify-between font-extrabold text-slate-900 pt-2 border-t border-slate-200">
              <span>Total Modal Batch Retail:</span>
              <span>{formatRupiah(totalBatchRetailCost)}</span>
            </div>
          </div>

          {#if safeTasting > 0}
            <div class="mt-2 p-2 bg-indigo-50 border border-indigo-100 rounded-xl text-[11px] text-indigo-900 flex justify-between font-mono">
              <span>Cicip Owner ({formatGrams(safeTasting)}):</span>
              <span>{formatRupiah(tastingCost)} (Prive / Terpisah)</span>
            </div>
          {/if}
        </div>

        <!-- Packaging Inventory Deduction Preview -->
        <div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-sm space-y-2.5">
          <div class="flex items-center justify-between">
            <h4 class="font-bold text-slate-700 uppercase tracking-wider text-[11px]">Pengurangan Stok Kemasan</h4>
            {#if hasPackagingDeficit}
              <span class="text-[10px] font-bold text-rose-600 bg-rose-50 px-2 py-0.5 rounded-full">
                ⚠️ Stok Kemasan Kurang
              </span>
            {:else}
              <span class="text-[10px] font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-full">
                ✓ Stok Cukup
              </span>
            {/if}
          </div>

          <div class="space-y-1.5 text-xs font-mono">
            {#each packagingRequirements as req}
              <div class="flex items-center justify-between p-2 rounded-xl bg-slate-50 border border-slate-200/50">
                <span class="text-slate-800 font-sans font-medium">{req.name}</span>
                <span class="text-right">
                  <b class="text-slate-900">-{req.needed}</b> {req.unit} 
                  <span class="text-slate-400 text-[10px]">({req.availableStock} sedia)</span>
                </span>
              </div>
            {/each}
          </div>
        </div>

        <!-- Optional Notes -->
        <div class="space-y-1.5">
          <label for="batch-notes-input" class="block text-xs font-bold text-slate-700 uppercase tracking-wider">Catatan Sesi (Opsional)</label>
          <input
            id="batch-notes-input"
            type="text"
            bind:value={batchNotes}
            placeholder="e.g. Batch sore, bumbu pedas rata"
            class="w-full p-3 bg-white border border-slate-200 rounded-xl text-xs text-slate-900 focus:border-amber-600 outline-none shadow-sm"
          />
        </div>

        <!-- Actions -->
        <div class="flex items-center gap-2 pt-2">
          <button
            type="button"
            on:click={() => currentStep = 3}
            class="flex-1 py-3.5 bg-white border border-slate-200 rounded-xl font-bold text-xs text-slate-700 hover:bg-slate-50 active:scale-95 transition-all"
          >
            ← Ubah Pack
          </button>
          <button
            type="button"
            disabled={submitting}
            on:click={handleExecuteBatch}
            class="flex-[2] py-3.5 bg-amber-600 text-white rounded-xl font-bold text-xs shadow-lg shadow-amber-600/30 hover:bg-amber-700 active:scale-95 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
          >
            {#if submitting}
              <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
              <span>Menyimpan Batch...</span>
            {:else}
              <span>✓ Eksekusi & Simpan Batch</span>
            {/if}
          </button>
        </div>
      </div>

    <!-- ================= STEP 5: SUCCESS STATE ================= -->
    {:else if currentStep === 5}
      <div class="bg-white rounded-3xl p-6 border border-slate-200/80 shadow-md text-center space-y-4">
        <div class="w-16 h-16 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center text-3xl mx-auto">
          ✓
        </div>
        <div class="space-y-1">
          <h3 class="text-lg font-extrabold text-slate-900">Sesi Repacking Berhasil!</h3>
          <p class="text-xs text-slate-500">Stok varian bertambah dan HPP otomatis diperbarui.</p>
        </div>

        {#if successBatchResult}
          <div class="p-3 bg-slate-50 rounded-2xl border border-slate-200/60 text-left space-y-2 text-xs font-mono">
            <div class="flex justify-between text-slate-500 text-[11px]">
              <span>ID Batch:</span>
              <span class="text-slate-900 font-bold">#{successBatchResult.batch_id?.slice(0, 10)}</span>
            </div>
            <div class="flex justify-between text-slate-500 text-[11px]">
              <span>Sisa Karung:</span>
              <span class="text-amber-800 font-bold">{formatGrams(successBatchResult.bulk_lot_remaining_grams)}</span>
            </div>
            
            <div class="pt-2 border-t border-slate-200 space-y-1">
              <span class="text-[10px] text-slate-400 uppercase font-sans font-bold">Varian Bertambah:</span>
              {#each (successBatchResult.outputs || []) as out}
                <div class="flex justify-between text-slate-800">
                  <span>{out.variant_label || 'Varian'}:</span>
                  <span class="font-bold text-emerald-600">+{out.units_produced} pack (HPP: {formatRupiah(out.calculated_unit_hpp)})</span>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <div class="space-y-2 pt-2">
          <button
            type="button"
            on:click={resetWizard}
            class="w-full py-3 bg-amber-600 text-white rounded-xl font-bold text-xs shadow-md shadow-amber-600/30 hover:bg-amber-700 active:scale-95 transition-all"
          >
            + Mulai Sesi Repacking Baru
          </button>
          <button
            type="button"
            on:click={() => activeTab = 'history'}
            class="w-full py-2.5 bg-slate-100 text-slate-700 rounded-xl font-bold text-xs hover:bg-slate-200 active:scale-95 transition-all"
          >
            Lihat Riwayat Batch
          </button>
        </div>
      </div>
    {/if}
  {/if}
</div>

<!-- Modal Beli Karung Baru -->
{#if showAddBulkModal}
  <div class="fixed inset-0 !m-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-end sm:items-center justify-center p-0 sm:p-4">
    <div class="bg-white w-full max-w-md rounded-t-[28px] sm:rounded-2xl p-5 sm:p-6 space-y-4 shadow-2xl border border-slate-100 max-h-[90vh] overflow-y-auto">
      <div class="w-10 h-1 bg-slate-300 rounded-full mx-auto mb-1 sm:hidden"></div>
      <div class="flex items-center justify-between pb-2 border-b border-slate-100">
        <h3 class="text-base font-extrabold text-slate-900">Catat Pembelian Karung Baru</h3>
        <button 
          type="button"
          on:click={() => showAddBulkModal = false} 
          class="w-7 h-7 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-600 flex items-center justify-center transition-colors font-bold text-base"
        >
          ✕
        </button>
      </div>

      <div class="space-y-3">
        <div>
          <label for="new-lot-prod" class="block text-xs font-bold text-slate-700 mb-1">Pilih Jenis Snack</label>
          <select
            id="new-lot-prod"
            bind:value={newLotProductId}
            class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none"
          >
            {#each products as p}
              <option value={p.id}>{p.name} ({p.category})</option>
            {/each}
          </select>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="new-lot-gross" class="block text-xs font-bold text-slate-700 mb-1">Berat Kotor (g)</label>
            <input
              id="new-lot-gross"
              type="number"
              bind:value={newLotGrossGrams}
              class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-mono font-bold text-slate-900 outline-none"
              placeholder="5000"
            />
          </div>
          <div>
            <label for="new-lot-cost" class="block text-xs font-bold text-slate-700 mb-1">Total Biaya Beli (Rp)</label>
            <input
              id="new-lot-cost"
              type="number"
              bind:value={newLotTotalCost}
              class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-mono font-bold text-slate-900 outline-none"
              placeholder="150000"
            />
          </div>
        </div>

        <div class="p-2.5 bg-amber-50 rounded-xl border border-amber-200 text-xs font-mono flex justify-between text-amber-900">
          <span>Modal Terhitung per Gram:</span>
          <b>{formatRupiah(newLotGrossGrams > 0 ? (newLotTotalCost / newLotGrossGrams) : 0)}/g</b>
        </div>

        <div>
          <label for="new-lot-vendor" class="block text-xs font-bold text-slate-700 mb-1">Supplier / Catatan Vendor</label>
          <input
            id="new-lot-vendor"
            type="text"
            bind:value={newLotVendor}
            class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs text-slate-900 outline-none"
            placeholder="e.g. Grosir Pasar Induk"
          />
        </div>

        <div>
          <label for="new-lot-date" class="block text-xs font-bold text-slate-700 mb-1">Tanggal Pembelian</label>
          <input
            id="new-lot-date"
            type="date"
            bind:value={newLotDate}
            class="w-full p-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-mono text-slate-900 outline-none"
          />
        </div>
      </div>

      <div class="flex items-center gap-2 pt-2">
        <button
          type="button"
          on:click={() => showAddBulkModal = false}
          class="flex-1 py-3 bg-slate-100 text-slate-700 rounded-xl font-bold text-xs"
        >
          Batal
        </button>
        <button
          type="button"
          on:click={handleCreateBulkPurchase}
          class="flex-1 py-3 bg-amber-600 text-white rounded-xl font-bold text-xs shadow-md shadow-amber-600/30"
        >
          Simpan Karung
        </button>
      </div>
    </div>
  </div>
{/if}