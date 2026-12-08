<script>
  import { api } from '../lib/api.js';
  import { rp, getFlavorArt } from '../lib/format.js';
  import { showToast } from '../lib/stores/toast.svelte.js';
  import Icon from '../lib/components/Icon.svelte';

  let {
    products = [],
    variants = [],
    materials = [],
    onSaved,
  } = $props();

  let expandedId = $state(null);
  let draftPrice = $state(0);
  let draftMinAlert = $state(5);
  let draftBom = $state([]);
  let savingBom = $state(false);

  let showNewComposer = $state(null); // null | 'product' | 'variant' | 'material'
  let newProdName = $state('');
  let newProdCat = $state('Basreng');
  let newProdNotes = $state('');

  let newVarProdId = $state('');
  let newVarLabel = $state('');
  let newVarWeight = $state(50);
  let newVarPrice = $state(5000);

  let newMatName = $state('');
  let newMatUnit = $state('pcs');
  let newMatAlert = $state(20);

  $effect(() => {
    if (!newVarProdId && products.length > 0) newVarProdId = products[0].id;
  });

  function toggleBom(v) {
    if (expandedId === v.id) {
      expandedId = null;
      return;
    }
    expandedId = v.id;
    draftPrice = v.selling_price;
    draftMinAlert = v.min_stock_alert;
    draftBom = (v.bom || []).map((b) => ({ material_id: b.material_id, quantity: b.quantity }));
  }

  let draftBomCost = $derived(
    draftBom.reduce((s, b) => {
      const m = materials.find((x) => x.id === b.material_id);
      return s + (m ? Number(m.avg_unit_cost) * (Number(b.quantity) || 0) : 0);
    }, 0)
  );

  async function saveBom(v) {
    if (savingBom) return;
    savingBom = true;
    try {
      await api.updateVariant(v.id, {
        selling_price: Math.max(500, Number(draftPrice) || 500),
        min_stock_alert: Math.max(0, Number(draftMinAlert) || 0),
        bom: draftBom.map((b) => ({
          material_id: b.material_id,
          quantity: Math.max(1, Number(b.quantity) || 1),
        })),
      });
      expandedId = null;
      showToast('Resep & harga diperbarui', `${v.product_name} ${v.label} disimpan.`);
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menyimpan resep', err?.message || 'Coba ulangi.', 'error');
    } finally {
      savingBom = false;
    }
  }

  async function createProduct() {
    if (!newProdName.trim()) return;
    try {
      await api.createProduct({
        name: newProdName.trim(),
        category: newProdCat.trim() || 'Umum',
        notes: newProdNotes.trim(),
      });
      newProdName = '';
      newProdNotes = '';
      showNewComposer = null;
      showToast('Produk ditambahkan', 'Silakan tambah varian kemasannya.');
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menambah produk', err?.message || 'Coba ulangi.', 'error');
    }
  }

  async function createVariant() {
    if (!newVarProdId || !newVarLabel.trim()) return;
    try {
      await api.createVariant({
        product_id: newVarProdId,
        label: newVarLabel.trim(),
        target_weight_grams: Math.max(1, Number(newVarWeight) || 50),
        selling_price: Math.max(500, Number(newVarPrice) || 5000),
        min_stock_alert: 5,
        bom: materials[0] ? [{ material_id: materials[0].id, quantity: 1 }] : [],
      });
      newVarLabel = '';
      showNewComposer = null;
      showToast('Varian baru ditambahkan', 'Atur resep BOM jika diperlukan.');
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menambah varian', err?.message || 'Coba ulangi.', 'error');
    }
  }

  async function createMaterial() {
    if (!newMatName.trim()) return;
    try {
      await api.createMaterial({
        name: newMatName.trim(),
        unit: newMatUnit.trim() || 'pcs',
        min_stock_alert: Math.max(0, Number(newMatAlert) || 20),
      });
      newMatName = '';
      showNewComposer = null;
      showToast('Bahan kemasan ditambahkan', 'Siap dipakai di resep BOM.');
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menambah bahan', err?.message || 'Coba ulangi.', 'error');
    }
  }
</script>

<div class="p-6 space-y-5 overflow-y-auto ds-scroll">
  <!-- Inline Quick-Add Bar -->
  <div class="flex flex-wrap items-center justify-between gap-2">
    <p class="text-xs ds-ink-2">{products.length} produk induk · {variants.length} varian jual · {materials.length} bahan kemasan</p>
    <div class="flex flex-wrap gap-2">
      <button type="button" onclick={() => (showNewComposer = showNewComposer === 'product' ? null : 'product')} class="px-3 py-1.5 rounded-lg ds-surface ds-card ds-nav-hover text-xs font-medium ds-ink">
        + Produk Snack
      </button>
      <button type="button" onclick={() => (showNewComposer = showNewComposer === 'variant' ? null : 'variant')} class="px-3 py-1.5 rounded-lg ds-surface ds-card ds-nav-hover text-xs font-medium ds-ink">
        + Varian Pack
      </button>
      <button type="button" onclick={() => (showNewComposer = showNewComposer === 'material' ? null : 'material')} class="px-3 py-1.5 rounded-lg ds-surface ds-card ds-nav-hover text-xs font-medium ds-ink">
        + Bahan Kemasan
      </button>
    </div>
  </div>

  {#if showNewComposer === 'product'}
    <div class="ds-surface rounded-2xl ds-card ds-accent-border p-4 grid grid-cols-12 gap-3 items-end">
      <div class="col-span-4">
        <label for="np-name" class="block text-xs font-medium ds-ink-2 mb-1">Nama Snack Baru</label>
        <input id="np-name" type="text" bind:value={newProdName} placeholder="Mis. Makaroni Bantat Pedas" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-3">
        <label for="np-cat" class="block text-xs font-medium ds-ink-2 mb-1">Kategori</label>
        <input id="np-cat" type="text" bind:value={newProdCat} placeholder="Basreng / Kripik" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-3">
        <label for="np-notes" class="block text-xs font-medium ds-ink-2 mb-1">Catatan Supplier</label>
        <input id="np-notes" type="text" bind:value={newProdNotes} placeholder="Opsional" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-2 flex gap-2">
        <button type="button" onclick={createProduct} class="flex-1 min-h-[36px] rounded-lg ds-btn-accent text-xs font-semibold">Simpan</button>
      </div>
    </div>
  {:else if showNewComposer === 'variant'}
    <div class="ds-surface rounded-2xl ds-card ds-accent-border p-4 grid grid-cols-12 gap-3 items-end">
      <div class="col-span-4">
        <label for="nv-prod" class="block text-xs font-medium ds-ink-2 mb-1">Produk Induk</label>
        <select id="nv-prod" bind:value={newVarProdId} class="w-full px-3 py-2 text-xs rounded-lg ds-input">
          {#each products as pr (pr.id)}
            <option value={pr.id}>{pr.name}</option>
          {/each}
        </select>
      </div>
      <div class="col-span-3">
        <label for="nv-lbl" class="block text-xs font-medium ds-ink-2 mb-1">Label Varian</label>
        <input id="nv-lbl" type="text" bind:value={newVarLabel} placeholder="Mis. Large 200g" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-1">
        <label for="nv-wt" class="block text-xs font-medium ds-ink-2 mb-1">Gram</label>
        <input id="nv-wt" type="number" min="1" bind:value={newVarWeight} class="w-full px-2 py-2 text-xs tabular-nums rounded-lg ds-input" />
      </div>
      <div class="col-span-2">
        <label for="nv-pr" class="block text-xs font-medium ds-ink-2 mb-1">Harga Jual</label>
        <input id="nv-pr" type="number" min="500" bind:value={newVarPrice} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
      </div>
      <div class="col-span-2">
        <button type="button" onclick={createVariant} class="w-full min-h-[36px] rounded-lg ds-btn-accent text-xs font-semibold">Tambah Varian</button>
      </div>
    </div>
  {:else if showNewComposer === 'material'}
    <div class="ds-surface rounded-2xl ds-card ds-accent-border p-4 grid grid-cols-12 gap-3 items-end">
      <div class="col-span-5">
        <label for="nm-name" class="block text-xs font-medium ds-ink-2 mb-1">Nama Bahan Kemasan</label>
        <input id="nm-name" type="text" bind:value={newMatName} placeholder="Mis. Standing Pouch 14x22" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-2">
        <label for="nm-unit" class="block text-xs font-medium ds-ink-2 mb-1">Satuan</label>
        <input id="nm-unit" type="text" bind:value={newMatUnit} placeholder="pcs" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
      </div>
      <div class="col-span-3">
        <label for="nm-al" class="block text-xs font-medium ds-ink-2 mb-1">Batas Alert Tipis</label>
        <input id="nm-al" type="number" min="0" bind:value={newMatAlert} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
      </div>
      <div class="col-span-2">
        <button type="button" onclick={createMaterial} class="w-full min-h-[36px] rounded-lg ds-btn-accent text-xs font-semibold">Simpan</button>
      </div>
    </div>
  {/if}

  <div class="ds-surface rounded-2xl ds-card ds-divide">
    <div class="px-4 py-3 grid grid-cols-12 gap-3 text-xs font-semibold ds-ink-2 ds-subtle rounded-t-2xl">
      <div class="col-span-4">Produk & Varian</div>
      <div class="col-span-2 text-right">Harga Jual</div>
      <div class="col-span-2 text-right">HPP Avg</div>
      <div class="col-span-1 text-right">Margin</div>
      <div class="col-span-3 text-right">Resep Kemasan</div>
    </div>

    {#each variants as v (v.id)}
      {@const margin = v.selling_price > 0 && v.hpp_avg > 0 ? Math.round(((v.selling_price - v.hpp_avg) / v.selling_price) * 100) : 0}
      {@const bomCost = (v.bom || []).reduce((s, b) => s + Number(b.avg_unit_cost || 0) * b.quantity, 0)}
      {@const sw = getFlavorArt(v.product_name, v.category).bandTop}
      {@const isOpen = expandedId === v.id}
      <div>
        <div class="px-4 py-3.5 grid grid-cols-12 gap-3 items-center ds-nav-hover ds-ease">
          <div class="col-span-4 flex items-center gap-2.5 min-w-0">
            <span class="w-2.5 h-2.5 rounded-full shrink-0" style="background:{sw}"></span>
            <div class="min-w-0">
              <div class="text-xs font-semibold ds-ink truncate">{v.product_name}</div>
              <div class="text-xs ds-ink-2">{v.label} · {v.target_weight_grams}g</div>
            </div>
          </div>
          <div class="col-span-2 text-right text-xs font-semibold tabular-nums ds-ink">{rp(v.selling_price)}</div>
          <div class="col-span-2 text-right text-xs tabular-nums ds-ink-2">{rp(v.hpp_avg)}</div>
          <div class="col-span-1 text-right text-xs font-semibold tabular-nums {v.hpp_avg === 0 ? 'ds-ink-3' : margin > 0 ? 'ds-profit-text' : 'ds-danger-text'}">
            {v.hpp_avg > 0 ? `${margin}%` : '—'}
          </div>
          <div class="col-span-3 flex items-center justify-end gap-2">
            <span class="text-xs ds-ink-2 tabular-nums">{(v.bom || []).length} bahan ({rp(bomCost)})</span>
            <button type="button" onclick={() => toggleBom(v)} class="px-2.5 py-1.5 rounded-lg ds-surface ds-card ds-nav-hover text-xs font-medium ds-ink flex items-center gap-1">
              <Icon name="edit" class="w-3.5 h-3.5" />
              <span>{isOpen ? 'Tutup' : 'Atur'}</span>
            </button>
          </div>
        </div>

        {#if isOpen}
          <div class="px-5 py-4 ds-subtle ds-border-t space-y-3">
            <div class="grid grid-cols-12 gap-4 items-start">
              <div class="col-span-4 space-y-2.5">
                <div>
                  <label for="bom-price" class="block text-xs font-medium ds-ink-2 mb-1">Harga Jual (Rp)</label>
                  <input id="bom-price" type="number" min="500" bind:value={draftPrice} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input-surface" />
                </div>
                <div>
                  <label for="bom-alert" class="block text-xs font-medium ds-ink-2 mb-1">Batas Alert Stok Tipis</label>
                  <input id="bom-alert" type="number" min="0" bind:value={draftMinAlert} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input-surface" />
                </div>
                {#if v.hpp_avg > 0 && draftPrice <= v.hpp_avg}
                  <p class="text-xs font-medium ds-danger-text">Peringatan: Harga jual ≤ HPP Avg ({rp(v.hpp_avg)}).</p>
                {/if}
              </div>

              <div class="col-span-8 space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-semibold ds-ink">Komposisi Kemasan per 1 Pack</span>
                  <span class="text-xs font-semibold tabular-nums ds-accent-text">Total kemasan: {rp(draftBomCost)}/pack</span>
                </div>

                <div class="space-y-1.5">
                  {#each draftBom as b, i (i)}
                    <div class="flex items-center gap-2">
                      <select bind:value={b.material_id} class="flex-1 text-xs px-2.5 py-2 rounded-lg ds-input-surface">
                        {#each materials as m (m.id)}
                          <option value={m.id}>{m.name} ({rp(m.avg_unit_cost)})</option>
                        {/each}
                      </select>
                      <input type="number" min="1" bind:value={b.quantity} class="w-16 text-xs text-center tabular-nums px-2 py-2 rounded-lg ds-input-surface" />
                      <button
                        type="button"
                        onclick={() => (draftBom = draftBom.filter((_, idx) => idx !== i))}
                        aria-label="Hapus bahan"
                        class="p-2 rounded-lg ds-danger-text ds-nav-hover"
                      >
                        <Icon name="trash" class="w-4 h-4" />
                      </button>
                    </div>
                  {/each}
                </div>

                <div class="flex items-center justify-between pt-2">
                  <button
                    type="button"
                    onclick={() => { if (materials[0]) draftBom = [...draftBom, { material_id: materials[0].id, quantity: 1 }]; }}
                    class="text-xs font-semibold ds-accent-text hover:underline flex items-center gap-1"
                  >
                    <Icon name="plus" class="w-3.5 h-3.5" />
                    <span>Tambah Bahan</span>
                  </button>
                  <div class="flex gap-2">
                    <button type="button" onclick={() => (expandedId = null)} class="px-3.5 py-1.5 rounded-lg ds-surface ds-card text-xs font-medium ds-ink">
                      Batal
                    </button>
                    <button type="button" disabled={savingBom} onclick={() => saveBom(v)} class="px-4 py-1.5 rounded-lg ds-btn-accent text-xs font-semibold ds-ease">
                      {savingBom ? 'Menyimpan...' : 'Simpan Resep'}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        {/if}
      </div>
    {/each}
  </div>
</div>
