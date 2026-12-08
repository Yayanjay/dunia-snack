<script>
  import { api } from '../lib/api.js';
  import { numStr, rp, fmtWeight, todayLocalISO, getFlavorArt } from '../lib/format.js';
  import { showToast } from '../lib/stores/toast.svelte.js';
  import Icon from '../lib/components/Icon.svelte';

  let {
    products = [],
    materials = [],
    bulkPurchases = [],
    packagingPurchases = [],
    composer = $bindable(null), // null | 'bulk' | 'pkg'
    onSaved,
    onGoRepack,
  } = $props();

  let bulkProductId = $state('');
  let packWeight = $state(1000);
  let packQty = $state(3);
  let unitPackPrice = $state(35000);
  let shippingCost = $state(15000);
  let purchaseDate = $state(todayLocalISO());
  let vendorNotes = $state('');
  let savingBulk = $state(false);

  let pkgMaterialId = $state('');
  let pkgQty = $state(100);
  let pkgTotalCost = $state(35000);
  let pkgDate = $state(todayLocalISO());
  let pkgVendor = $state('');
  let savingPkg = $state(false);

  $effect(() => {
    if (!bulkProductId && products.length > 0) bulkProductId = products[0].id;
    if (!pkgMaterialId && materials.length > 0) pkgMaterialId = materials[0].id;
  });

  let bulkTotalGrams = $derived((Number(packWeight) || 0) * (Number(packQty) || 0));
  let bulkTotalCost = $derived((Number(unitPackPrice) || 0) * (Number(packQty) || 0) + (Number(shippingCost) || 0));
  let bulkCpg = $derived(bulkTotalGrams > 0 ? Math.round((bulkTotalCost / bulkTotalGrams) * 100) / 100 : 0);

  async function saveBulk() {
    if (!bulkProductId || bulkTotalGrams <= 0 || bulkTotalCost <= 0 || savingBulk) {
      showToast('Input kulakan belum valid', 'Periksa berat, jumlah bungkus, dan harga.', 'error');
      return;
    }
    savingBulk = true;
    try {
      const created = await api.createBulkPurchase({
        product_id: bulkProductId,
        purchase_date: purchaseDate,
        pack_weight_grams: Number(packWeight),
        pack_qty: Number(packQty),
        unit_pack_price: Number(unitPackPrice),
        shipping_cost: Number(shippingCost) || 0,
        vendor_notes: vendorNotes.trim(),
      });
      vendorNotes = '';
      composer = null;
      showToast('Lot kulakan tersimpan', `${created.pack_qty} × ${fmtWeight(created.pack_weight_grams)} (${rp(created.cost_per_gram)}/g).`);
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menyimpan kulakan', err?.message || 'Coba ulangi.', 'error');
    } finally {
      savingBulk = false;
    }
  }

  async function savePkg() {
    if (!pkgMaterialId || Number(pkgQty) <= 0 || savingPkg) {
      showToast('Input kemasan belum valid', 'Periksa jumlah beli bahan.', 'error');
      return;
    }
    savingPkg = true;
    try {
      const created = await api.createPackagingPurchase({
        material_id: pkgMaterialId,
        purchase_date: pkgDate,
        quantity_added: Number(pkgQty),
        total_cost: Number(pkgTotalCost) || 0,
        vendor_notes: pkgVendor.trim(),
      });
      pkgVendor = '';
      composer = null;
      showToast('Stok kemasan bertambah', `${created.material_name} +${created.quantity_added}.`);
      await onSaved?.();
    } catch (err) {
      showToast('Gagal menyimpan restok kemasan', err?.message || 'Coba ulangi.', 'error');
    } finally {
      savingPkg = false;
    }
  }

  function handleKey(e) {
    if (e.key === 'Escape' && composer) composer = null;
  }
</script>

<svelte:window onkeydown={handleKey} />

<div class="p-6 space-y-6 overflow-y-auto ds-scroll">
  {#if composer === 'bulk'}
    <div class="rounded-2xl ds-surface ds-card ds-accent-border p-5 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold ds-ink">Catat Beli Karung Multi-Pack</h3>
        <button type="button" onclick={() => (composer = null)} class="text-xs font-medium ds-ink-2 ds-nav-hover px-2 py-1 rounded-md">
          Tutup
        </button>
      </div>

      <div class="grid grid-cols-12 gap-3 items-end">
        <div class="col-span-4">
          <label for="bulk-prod" class="block text-xs font-medium ds-ink-2 mb-1">Produk Snack</label>
          <select id="bulk-prod" bind:value={bulkProductId} class="w-full px-3 py-2 text-xs rounded-lg ds-input">
            {#each products as pr (pr.id)}
              <option value={pr.id}>{pr.name}</option>
            {/each}
          </select>
        </div>

        <div class="col-span-3">
          <div class="flex items-center justify-between mb-1">
            <label for="bulk-pw" class="text-xs font-medium ds-ink-2">Berat/bungkus (g)</label>
            <div class="flex gap-1">
              {#each [1000, 2000, 5000] as w}
                <button
                  type="button"
                  onclick={() => (packWeight = w)}
                  class="px-1.5 py-0.5 rounded text-xs font-medium {Number(packWeight) === w ? 'ds-btn-chip' : 'ds-muted-bg ds-ink-2'}"
                >
                  {w / 1000}kg
                </button>
              {/each}
            </div>
          </div>
          <input id="bulk-pw" type="number" min="100" bind:value={packWeight} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
        </div>

        <div class="col-span-2">
          <label for="bulk-qty" class="block text-xs font-medium ds-ink-2 mb-1">Jumlah bungkus</label>
          <div class="flex items-center gap-1">
            <button type="button" onclick={() => (packQty = Math.max(1, Number(packQty) - 1))} aria-label="Kurangi" class="w-9 h-9 rounded-lg ds-btn-muted flex items-center justify-center">
              <Icon name="minus" class="w-3.5 h-3.5" />
            </button>
            <input id="bulk-qty" type="number" min="1" bind:value={packQty} class="w-full text-center py-2 text-xs font-semibold tabular-nums rounded-lg ds-input" />
            <button type="button" onclick={() => (packQty = Number(packQty) + 1)} aria-label="Tambah" class="w-9 h-9 rounded-lg ds-btn-chip flex items-center justify-center">
              <Icon name="plus" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <div class="col-span-3">
          <label for="bulk-price" class="block text-xs font-medium ds-ink-2 mb-1">Harga per bungkus (Rp)</label>
          <input id="bulk-price" type="number" min="0" bind:value={unitPackPrice} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
        </div>
      </div>

      <div class="grid grid-cols-12 gap-3 items-end">
        <div class="col-span-2">
          <label for="bulk-date" class="block text-xs font-medium ds-ink-2 mb-1">Tanggal Nota</label>
          <input id="bulk-date" type="date" bind:value={purchaseDate} class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
        </div>

        <div class="col-span-2">
          <label for="bulk-ship" class="block text-xs font-medium ds-ink-2 mb-1">Ongkir (Rp)</label>
          <input id="bulk-ship" type="number" min="0" bind:value={shippingCost} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
        </div>

        <div class="col-span-3">
          <label for="bulk-vendor" class="block text-xs font-medium ds-ink-2 mb-1">Supplier / Catatan</label>
          <input id="bulk-vendor" type="text" bind:value={vendorNotes} placeholder="Mis. Pasar Induk / Shopee" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
        </div>

        <div class="col-span-5 flex items-center justify-between gap-3 ds-accent-soft ds-accent-border rounded-xl px-3.5 py-2">
          <div class="text-xs ds-ink-2 tabular-nums">
            <span>{numStr(bulkTotalGrams)}g · {rp(bulkTotalCost)} · </span>
            <strong class="ds-accent-text">{rp(bulkCpg)}/g</strong>
          </div>
          <button type="button" disabled={savingBulk} onclick={saveBulk} class="px-4 py-2 rounded-lg ds-btn-accent text-xs font-semibold shrink-0 ds-ease">
            {savingBulk ? 'Menyimpan...' : 'Simpan Lot'}
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if composer === 'pkg'}
    <div class="rounded-2xl ds-surface ds-card p-5 space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold ds-ink">Restok Bahan Kemasan</h3>
        <button type="button" onclick={() => (composer = null)} class="text-xs font-medium ds-ink-2 ds-nav-hover px-2 py-1 rounded-md">
          Tutup
        </button>
      </div>

      <div class="grid grid-cols-12 gap-3 items-end">
        <div class="col-span-4">
          <label for="pkg-mat" class="block text-xs font-medium ds-ink-2 mb-1">Bahan Kemasan</label>
          <select id="pkg-mat" bind:value={pkgMaterialId} class="w-full px-3 py-2 text-xs rounded-lg ds-input">
            {#each materials as m (m.id)}
              <option value={m.id}>{m.name} (Sisa {m.current_stock})</option>
            {/each}
          </select>
        </div>
        <div class="col-span-2">
          <label for="pkg-qty" class="block text-xs font-medium ds-ink-2 mb-1">Jumlah beli</label>
          <input id="pkg-qty" type="number" min="1" bind:value={pkgQty} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
        </div>
        <div class="col-span-2">
          <label for="pkg-cost" class="block text-xs font-medium ds-ink-2 mb-1">Total Harga (Rp)</label>
          <input id="pkg-cost" type="number" min="0" bind:value={pkgTotalCost} class="w-full px-3 py-2 text-xs tabular-nums rounded-lg ds-input" />
        </div>
        <div class="col-span-2">
          <label for="pkg-vendor" class="block text-xs font-medium ds-ink-2 mb-1">Supplier</label>
          <input id="pkg-vendor" type="text" bind:value={pkgVendor} placeholder="Toko kemasan" class="w-full px-3 py-2 text-xs rounded-lg ds-input" />
        </div>
        <div class="col-span-2">
          <button type="button" disabled={savingPkg} onclick={savePkg} class="w-full min-h-[38px] rounded-lg ds-btn-chip text-xs font-semibold ds-ease">
            {savingPkg ? 'Menyimpan...' : 'Simpan Restok'}
          </button>
        </div>
      </div>
    </div>
  {/if}

  <div class="grid grid-cols-12 gap-6 items-start">
    <div class="col-span-7 space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold ds-ink">Karung Curah Aktif</h3>
        <span class="text-xs ds-ink-2">{bulkPurchases.length} lot terdaftar</span>
      </div>

      {#if bulkPurchases.length === 0}
        <div class="ds-surface rounded-2xl ds-card p-8 text-center text-xs ds-ink-2">
          Belum ada karung kulakan. Klik <strong>+ Beli Karung</strong> di kanan atas untuk mencatat kulakan pertama.
        </div>
      {:else}
        <div class="ds-surface rounded-2xl ds-card ds-divide">
          {#each bulkPurchases as b (b.id)}
            {@const pct = b.gross_weight_grams > 0 ? Math.round((b.remaining_weight_grams / b.gross_weight_grams) * 100) : 0}
            {@const sw = getFlavorArt(b.product_name, '').bandTop}
            <div class="p-4 space-y-2.5">
              <div class="flex items-start justify-between gap-3">
                <div>
                  <div class="flex items-center gap-2">
                    <span class="w-2.5 h-2.5 rounded-full shrink-0" style="background:{sw}"></span>
                    <span class="text-sm font-semibold ds-ink">{b.product_name}</span>
                  </div>
                  <div class="text-xs ds-ink-2 mt-1 tabular-nums">
                    {b.pack_qty} × {fmtWeight(b.pack_weight_grams)} (@ {rp(b.unit_pack_price)}) + ongkir {rp(b.shipping_cost)} =
                    <strong class="ds-ink">{rp(b.total_cost)}</strong>
                  </div>
                  <div class="text-xs ds-ink-3 mt-0.5">{b.purchase_date}{b.vendor_notes ? ` · ${b.vendor_notes}` : ''}</div>
                </div>
                <span class="text-sm font-semibold tabular-nums ds-accent-text shrink-0">{rp(b.cost_per_gram)}/g</span>
              </div>

              <div class="w-full h-1.5 rounded-full ds-muted-bg overflow-hidden">
                <div class="h-full rounded-full" style="width:{pct}%;background-color:var(--ds-ink)"></div>
              </div>

              <div class="flex items-center justify-between text-xs tabular-nums ds-ink-2">
                <span>Sisa {numStr(b.remaining_weight_grams)} g dari {numStr(b.gross_weight_grams)} g ({pct}%)</span>
                {#if b.remaining_weight_grams > 0}
                  <button type="button" onclick={() => onGoRepack?.(b.id)} class="font-semibold ds-accent-text hover:underline">
                    Repack lot ini →
                  </button>
                {:else}
                  <span class="ds-ink-3">Habis</span>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <div class="col-span-5 space-y-5">
      <div class="space-y-3">
        <h3 class="text-sm font-semibold ds-ink">Stok Bahan Kemasan</h3>
        <div class="ds-surface rounded-2xl ds-card ds-divide">
          {#each materials as m (m.id)}
            {@const low = m.current_stock <= m.min_stock_alert}
            <div class="px-4 py-3 flex items-center justify-between gap-2">
              <div>
                <div class="text-xs font-semibold ds-ink">{m.name}</div>
                <div class="text-xs ds-ink-2 tabular-nums">{rp(m.avg_unit_cost)}/{m.unit}</div>
              </div>
              <span class="text-xs font-semibold tabular-nums {low ? 'ds-warn-text' : 'ds-ink'}">
                {m.current_stock} {m.unit}{low ? ' · Tipis' : ''}
              </span>
            </div>
          {/each}
        </div>
      </div>

      <div class="space-y-3">
        <h3 class="text-sm font-semibold ds-ink">Log Kulakan Kemasan</h3>
        <div class="ds-surface rounded-2xl ds-card ds-divide">
          {#if packagingPurchases.length === 0}
            <p class="px-4 py-4 text-xs ds-ink-2">Belum ada riwayat restok kemasan.</p>
          {:else}
            {#each packagingPurchases.slice(0, 6) as pp (pp.id)}
              <div class="px-4 py-2.5 flex items-center justify-between text-xs">
                <div>
                  <div class="font-medium ds-ink">{pp.material_name} (+{pp.quantity_added})</div>
                  <div class="ds-ink-2">{pp.purchase_date}{pp.vendor_notes ? ` · ${pp.vendor_notes}` : ''}</div>
                </div>
                <span class="font-semibold tabular-nums ds-ink">{rp(pp.total_cost)}</span>
              </div>
            {/each}
          {/if}
        </div>
      </div>
    </div>
  </div>
</div>
