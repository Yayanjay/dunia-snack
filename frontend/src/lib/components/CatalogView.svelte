<script>
  import { onMount } from 'svelte';
  import { 
    getProducts, getVariants, getPackagingMaterials,
    createProduct, updateProduct, deleteProduct,
    createVariant, updateVariant, deleteVariant,
    createPackagingMaterial, updatePackagingMaterial, deletePackagingMaterial
  } from '../api.js';
  import { formatRupiah, formatGrams } from '../utils.js';

  let activeSubTab = 'variants'; // 'variants' | 'products' | 'packaging'
  let products = [];
  let variants = [];
  let packagingMaterials = [];
  let loading = true;
  let errorMessage = '';

  // Modal Add / Edit States
  let showAddProduct = false;
  let showEditProduct = false;
  let editingProduct = null;
  let productForm = { name: '', category: 'Basreng', notes: '' };

  let showAddVariant = false;
  let showEditVariant = false;
  let editingVariant = null;
  let variantForm = { productId: '', label: 'Small 50g', weight: 50, price: 5000, minStock: 5 };

  let showAddPackaging = false;
  let showEditPackaging = false;
  let editingPackaging = null;
  let packagingForm = { name: '', unit: 'pcs', unitCost: 350, stock: 0 };

  async function loadData() {
    loading = true;
    errorMessage = '';
    try {
      [products, variants, packagingMaterials] = await Promise.all([
        getProducts(false),
        getVariants(null, false),
        getPackagingMaterials(false),
      ]);
      if (products.length > 0 && !variantForm.productId) {
        variantForm.productId = products[0].id;
      }
    } catch (err) {
      errorMessage = err.message || 'Gagal memuat data katalog';
    } finally {
      loading = false;
    }
  }

  // --- Product CRUD ---
  function openAddProduct() {
    productForm = { name: '', category: 'Basreng', notes: '' };
    showAddProduct = true;
  }

  function openEditProduct(p) {
    editingProduct = p;
    productForm = { name: p.name, category: p.category, notes: p.notes || '' };
    showEditProduct = true;
  }

  async function handleSaveProduct() {
    if (!productForm.name.trim()) return alert('Nama snack wajib diisi');
    try {
      if (showEditProduct && editingProduct) {
        await updateProduct(editingProduct.id, {
          name: productForm.name.trim(),
          category: productForm.category,
          notes: productForm.notes.trim() || null,
        });
        showEditProduct = false;
      } else {
        await createProduct({
          name: productForm.name.trim(),
          category: productForm.category,
          notes: productForm.notes.trim() || null,
        });
        showAddProduct = false;
      }
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menyimpan produk');
    }
  }

  async function handleDeleteProduct(p) {
    if (!confirm(`Hapus snack "${p.name}" beserta varian di dalamnya?`)) return;
    try {
      await deleteProduct(p.id);
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menghapus produk');
    }
  }

  // --- Variant CRUD ---
  function openAddVariant() {
    if (products.length === 0) return alert('Buat lini snack terlebih dahulu');
    variantForm = {
      productId: products[0].id,
      label: 'Small 50g',
      weight: 50,
      price: 5000,
      minStock: 5,
    };
    showAddVariant = true;
  }

  function openEditVariant(v) {
    editingVariant = v;
    variantForm = {
      productId: v.product_id,
      label: v.label,
      weight: parseFloat(v.target_weight_grams) || 50,
      price: parseFloat(v.selling_price) || 5000,
      minStock: v.min_stock_alert || 5,
    };
    showEditVariant = true;
  }

  async function handleSaveVariant() {
    if (!variantForm.label.trim()) return alert('Label varian wajib diisi');
    try {
      if (showEditVariant && editingVariant) {
        await updateVariant(editingVariant.id, {
          label: variantForm.label.trim(),
          target_weight_grams: parseFloat(variantForm.weight),
          selling_price: parseFloat(variantForm.price),
          min_stock_alert: parseInt(variantForm.minStock) || 5,
        });
        showEditVariant = false;
      } else {
        await createVariant({
          product_id: variantForm.productId,
          label: variantForm.label.trim(),
          target_weight_grams: parseFloat(variantForm.weight),
          selling_price: parseFloat(variantForm.price),
          recipe: [],
        });
        showAddVariant = false;
      }
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menyimpan varian');
    }
  }

  async function handleDeleteVariant(v) {
    if (!confirm(`Hapus varian "${v.product_name} - ${v.label}"?`)) return;
    try {
      await deleteVariant(v.id);
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menghapus varian');
    }
  }

  // --- Packaging Material CRUD ---
  function openAddPackaging() {
    packagingForm = { name: '', unit: 'pcs', unitCost: 350, stock: 0 };
    showAddPackaging = true;
  }

  function openEditPackaging(m) {
    editingPackaging = m;
    packagingForm = {
      name: m.name,
      unit: m.unit,
      unitCost: parseFloat(m.unit_cost) || 0,
      stock: m.stock_quantity || 0,
    };
    showEditPackaging = true;
  }

  async function handleSavePackaging() {
    if (!packagingForm.name.trim()) return alert('Nama bahan wajib diisi');
    try {
      if (showEditPackaging && editingPackaging) {
        await updatePackagingMaterial(editingPackaging.id, {
          name: packagingForm.name.trim(),
          unit: packagingForm.unit.trim(),
          unit_cost: parseFloat(packagingForm.unitCost),
          stock_quantity: parseInt(packagingForm.stock),
        });
        showEditPackaging = false;
      } else {
        await createPackagingMaterial({
          name: packagingForm.name.trim(),
          unit: packagingForm.unit.trim(),
          unit_cost: parseFloat(packagingForm.unitCost),
          stock_quantity: parseInt(packagingForm.stock),
        });
        showAddPackaging = false;
      }
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menyimpan bahan kemasan');
    }
  }

  async function handleDeletePackaging(m) {
    if (!confirm(`Hapus bahan kemasan "${m.name}"?`)) return;
    try {
      await deletePackagingMaterial(m.id);
      await loadData();
    } catch (err) {
      alert(err.message || 'Gagal menghapus bahan kemasan');
    }
  }

  // 3-dots action dropdown state
  let activeMenuId = null;
  function toggleMenu(id, event) {
    if (event) event.stopPropagation();
    activeMenuId = activeMenuId === id ? null : id;
  }
  function closeMenu() {
    activeMenuId = null;
  }

  onMount(loadData);
</script>

<svelte:window on:click={closeMenu} on:keydown={(e) => e.key === 'Escape' && closeMenu()} />

<div class="space-y-6">
  <!-- Header & Sub-tabs -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 bg-white p-4 sm:p-5 rounded-2xl border border-slate-200/80 shadow-xs">
    <div>
      <h3 class="text-sm font-bold text-slate-800">Katalog Produk & Resep BOM</h3>
      <p class="text-xs text-slate-500">Kelola master snack, varian kemasan pack, dan stok bahan kemasan</p>
    </div>

    <div class="flex flex-wrap items-center gap-2 self-start sm:self-auto">
      <div class="flex bg-slate-100 p-1 rounded-xl text-xs font-bold">
        <button
          type="button"
          on:click={() => activeSubTab = 'variants'}
          class="px-3 py-1.5 rounded-lg transition-all {activeSubTab === 'variants' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          Varian Pack (SKU)
        </button>
        <button
          type="button"
          on:click={() => activeSubTab = 'products'}
          class="px-3 py-1.5 rounded-lg transition-all {activeSubTab === 'products' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          Lini Master Snack
        </button>
        <button
          type="button"
          on:click={() => activeSubTab = 'packaging'}
          class="px-3 py-1.5 rounded-lg transition-all {activeSubTab === 'packaging' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          Bahan Kemasan
        </button>
      </div>

      {#if activeSubTab === 'variants'}
        <button 
          type="button"
          on:click={openAddVariant}
          class="py-1.5 px-3 bg-amber-600 text-white rounded-xl text-xs font-bold hover:bg-amber-700 active:scale-95 transition-all shadow-xs flex items-center gap-1.5"
        >
          <span class="material-symbols-outlined text-xs">add</span>
          <span>Tambah Varian</span>
        </button>
      {:else if activeSubTab === 'products'}
        <button 
          type="button"
          on:click={openAddProduct}
          class="py-1.5 px-3 bg-amber-600 text-white rounded-xl text-xs font-bold hover:bg-amber-700 active:scale-95 transition-all shadow-xs flex items-center gap-1.5"
        >
          <span class="material-symbols-outlined text-xs">add</span>
          <span>Tambah Snack</span>
        </button>
      {:else if activeSubTab === 'packaging'}
        <button 
          type="button"
          on:click={openAddPackaging}
          class="py-1.5 px-3 bg-amber-600 text-white rounded-xl text-xs font-bold hover:bg-amber-700 active:scale-95 transition-all shadow-xs flex items-center gap-1.5"
        >
          <span class="material-symbols-outlined text-xs">add</span>
          <span>Tambah Bahan</span>
        </button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="py-16 text-center text-slate-400 text-sm bg-white rounded-2xl border border-slate-200/80 shadow-xs">
      <div class="w-7 h-7 border-2 border-amber-600 border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
      Memuat katalog snack & kemasan...
    </div>
  {:else if errorMessage}
    <div class="p-4 bg-rose-50 border border-rose-200 rounded-xl text-rose-700 text-xs flex items-center justify-between">
      <span>{errorMessage}</span>
      <button on:click={loadData} class="font-bold underline ml-2">Coba lagi</button>
    </div>

  <!-- TAB 1: VARIAN PACK (SKU) -->
  {:else if activeSubTab === 'variants'}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      {#each variants as v}
        <div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs hover:border-amber-300 hover:shadow-md transition-all flex flex-col justify-between group relative">
          <div>
            <!-- Header: Product Title with Line Divider (No chip) -->
            <div class="flex items-center justify-between pb-2.5 border-b border-slate-100">
              <div class="flex items-center gap-1.5 min-w-0 pr-2">
                <span class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"></span>
                <span class="text-[11px] font-bold uppercase tracking-wider text-slate-500 truncate" title={v.product_name}>
                  {v.product_name}
                </span>
              </div>

              <!-- 3-Dots Action Dropdown Menu -->
              <div class="relative shrink-0">
                <button
                  type="button"
                  on:click={(e) => toggleMenu('variant-' + v.id, e)}
                  class="w-7 h-7 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-700 flex items-center justify-center transition-colors focus:outline-none"
                  title="Menu Aksi"
                  aria-label="Menu Aksi"
                >
                  <span class="material-symbols-outlined text-[17px]">more_vert</span>
                </button>

                {#if activeMenuId === 'variant-' + v.id}
                  <div 
                    class="absolute right-0 top-8 w-36 bg-white rounded-xl shadow-lg border border-slate-200/90 py-1 z-30 animate-in fade-in zoom-in-95 duration-100"
                    role="menu"
                    tabindex="-1"
                    on:click|stopPropagation
                    on:keydown|stopPropagation
                  >
                    <button
                      type="button"
                      on:click={() => { closeMenu(); openEditVariant(v); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-slate-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-amber-600">edit</span>
                      <span>Edit Varian</span>
                    </button>
                    <div class="my-1 border-t border-slate-100"></div>
                    <button
                      type="button"
                      on:click={() => { closeMenu(); handleDeleteVariant(v); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-rose-600 hover:bg-rose-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-rose-500">delete</span>
                      <span>Hapus</span>
                    </button>
                  </div>
                {/if}
              </div>
            </div>

            <!-- Body: Label, Weight, and Non-wrapping Stock Badge -->
            <div class="pt-3 pb-1">
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <h3 class="text-base font-bold text-slate-900 group-hover:text-amber-800 transition-colors leading-tight">
                    {v.label}
                  </h3>
                  <p class="text-xs text-slate-500 font-mono mt-1">
                    Target: {formatGrams(v.target_weight_grams)}
                  </p>
                </div>

                <!-- Stock Badge - never wrap -->
                <div class="shrink-0">
                  <span class="whitespace-nowrap shrink-0 inline-flex items-center gap-1.5 text-[11px] font-semibold px-2 py-0.5 rounded-md border {v.current_stock > 5 ? 'bg-emerald-50 text-emerald-700 border-emerald-200/60' : v.current_stock > 0 ? 'bg-amber-50 text-amber-700 border-amber-200/60' : 'bg-rose-50 text-rose-700 border-rose-200/60'}">
                    <span class="w-1.5 h-1.5 rounded-full {v.current_stock > 5 ? 'bg-emerald-500' : v.current_stock > 0 ? 'bg-amber-500' : 'bg-rose-500'}"></span>
                    <span>Stok {v.current_stock}</span>
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Footer: Harga & HPP Modal -->
          <div class="mt-4 pt-3 border-t border-slate-100 flex items-center justify-between">
            <div>
              <span class="text-[10px] text-slate-400 block font-mono font-medium">Harga Jual</span>
              <div class="text-base font-extrabold font-mono text-slate-900">{formatRupiah(v.selling_price)}</div>
            </div>
            <div class="text-right">
              <span class="text-[10px] text-slate-400 block font-mono font-medium">HPP Modal</span>
              <span class="text-xs font-bold font-mono text-amber-700">{formatRupiah(v.hpp_last)}</span>
            </div>
          </div>
        </div>
      {:else}
        <div class="col-span-full text-center py-12 text-slate-400 text-xs bg-white rounded-2xl border border-dashed border-slate-200">
          Belum ada varian produk. Klik "+ Tambah Varian" untuk memulai.
        </div>
      {/each}
    </div>

  <!-- TAB 2: LINI MASTER SNACK -->
  {:else if activeSubTab === 'products'}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each products as p}
        <div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs hover:border-amber-300 hover:shadow-md transition-all flex flex-col justify-between group relative">
          <div>
            <!-- Header: Category with Line Divider (No chip) -->
            <div class="flex items-center justify-between pb-2.5 border-b border-slate-100">
              <div class="flex items-center gap-1.5 min-w-0 pr-2">
                <span class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"></span>
                <span class="text-[11px] font-bold uppercase tracking-wider text-slate-500 truncate">
                  {p.category}
                </span>
              </div>

              <!-- 3-Dots Action Dropdown Menu -->
              <div class="relative shrink-0">
                <button 
                  type="button" 
                  on:click={(e) => toggleMenu('product-' + p.id, e)}
                  class="w-7 h-7 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-700 flex items-center justify-center transition-colors focus:outline-none"
                  title="Menu Aksi"
                  aria-label="Menu Aksi"
                >
                  <span class="material-symbols-outlined text-[17px]">more_vert</span>
                </button>

                {#if activeMenuId === 'product-' + p.id}
                  <div 
                    class="absolute right-0 top-8 w-36 bg-white rounded-xl shadow-lg border border-slate-200/90 py-1 z-30 animate-in fade-in zoom-in-95 duration-100"
                    role="menu"
                    tabindex="-1"
                    on:click|stopPropagation
                    on:keydown|stopPropagation
                  >
                    <button
                      type="button"
                      on:click={() => { closeMenu(); openEditProduct(p); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-slate-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-amber-600">edit</span>
                      <span>Edit Snack</span>
                    </button>
                    <div class="my-1 border-t border-slate-100"></div>
                    <button
                      type="button"
                      on:click={() => { closeMenu(); handleDeleteProduct(p); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-rose-600 hover:bg-rose-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-rose-500">delete</span>
                      <span>Hapus</span>
                    </button>
                  </div>
                {/if}
              </div>
            </div>

            <!-- Body -->
            <div class="pt-3 pb-1">
              <h3 class="text-base font-bold text-slate-900 group-hover:text-amber-800 transition-colors leading-tight">
                {p.name}
              </h3>
              {#if p.notes}
                <p class="text-xs text-slate-500 mt-1.5 flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[14px] text-slate-400">storefront</span>
                  <span>{p.notes}</span>
                </p>
              {/if}
            </div>
          </div>

          <!-- Footer -->
          <div class="mt-4 pt-3 border-t border-slate-100 flex items-center justify-between text-xs text-slate-500">
            <span class="font-medium">{p.variants_count || 0} Varian Pack aktif</span>
            <span class="text-emerald-700 font-semibold flex items-center gap-1.5">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
              Aktif
            </span>
          </div>
        </div>
      {:else}
        <div class="col-span-full text-center py-12 text-slate-400 text-xs bg-white rounded-2xl border border-dashed border-slate-200">
          Belum ada master snack. Klik "+ Tambah Snack" untuk mendaftarkan.
        </div>
      {/each}
    </div>

  <!-- TAB 3: BAHAN KEMASAN -->
  {:else if activeSubTab === 'packaging'}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      {#each packagingMaterials as m}
        <div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs hover:border-amber-300 hover:shadow-md transition-all flex flex-col justify-between group relative">
          <div>
            <!-- Header: Unit Label with Line Divider (No chip) -->
            <div class="flex items-center justify-between pb-2.5 border-b border-slate-100">
              <div class="flex items-center gap-1.5 min-w-0 pr-2">
                <span class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"></span>
                <span class="text-[11px] font-bold uppercase tracking-wider text-slate-500 truncate">
                  Bahan ({m.unit})
                </span>
              </div>

              <!-- 3-Dots Action Dropdown Menu -->
              <div class="relative shrink-0">
                <button 
                  type="button" 
                  on:click={(e) => toggleMenu('pkg-' + m.id, e)}
                  class="w-7 h-7 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-700 flex items-center justify-center transition-colors focus:outline-none"
                  title="Menu Aksi"
                  aria-label="Menu Aksi"
                >
                  <span class="material-symbols-outlined text-[17px]">more_vert</span>
                </button>

                {#if activeMenuId === 'pkg-' + m.id}
                  <div 
                    class="absolute right-0 top-8 w-36 bg-white rounded-xl shadow-lg border border-slate-200/90 py-1 z-30 animate-in fade-in zoom-in-95 duration-100"
                    role="menu"
                    tabindex="-1"
                    on:click|stopPropagation
                    on:keydown|stopPropagation
                  >
                    <button
                      type="button"
                      on:click={() => { closeMenu(); openEditPackaging(m); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-slate-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-amber-600">edit</span>
                      <span>Edit Bahan</span>
                    </button>
                    <div class="my-1 border-t border-slate-100"></div>
                    <button
                      type="button"
                      on:click={() => { closeMenu(); handleDeletePackaging(m); }}
                      class="w-full px-3 py-2 text-left text-xs font-medium text-rose-600 hover:bg-rose-50 flex items-center gap-2 transition-colors"
                    >
                      <span class="material-symbols-outlined text-[15px] text-rose-500">delete</span>
                      <span>Hapus</span>
                    </button>
                  </div>
                {/if}
              </div>
            </div>

            <!-- Body -->
            <div class="pt-3 pb-1">
              <h3 class="text-base font-bold text-slate-900 group-hover:text-amber-800 transition-colors leading-tight">
                {m.name}
              </h3>
              <span class="text-xs text-slate-500 font-mono mt-1 block">
                Biaya: {formatRupiah(m.unit_cost)} / {m.unit}
              </span>
            </div>
          </div>

          <!-- Footer with non-wrapping stock -->
          <div class="mt-4 pt-3 border-t border-slate-100 flex items-center justify-between">
            <span class="text-[10px] text-slate-400 font-mono font-medium">Stok Tersedia</span>
            <span class="whitespace-nowrap shrink-0 text-xs font-bold px-2 py-0.5 rounded-md bg-slate-100 text-slate-800 font-mono border border-slate-200/60">
              {m.stock_quantity} {m.unit}
            </span>
          </div>
        </div>
      {:else}
        <div class="col-span-full text-center py-12 text-slate-400 text-xs bg-white rounded-2xl border border-dashed border-slate-200">
          Belum ada data bahan kemasan. Klik "+ Tambah Bahan" untuk membuat.
        </div>
      {/each}
    </div>
  {/if}
</div>

<!-- ================= MODALS ================= -->

<!-- Modal Add/Edit Snack (Product) -->
{#if showAddProduct || showEditProduct}
  <div class="fixed inset-0 !m-0 bg-slate-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="bg-white w-full max-w-sm rounded-3xl p-6 shadow-2xl space-y-4 animate-in fade-in zoom-in-95 duration-150">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-900">
          {showEditProduct ? 'Edit Lini Snack' : 'Tambah Lini Snack'}
        </h3>
        <button 
          type="button"
          on:click={() => { showAddProduct = false; showEditProduct = false; }}
          class="w-7 h-7 rounded-full text-slate-400 hover:bg-slate-100 flex items-center justify-center"
        >
          <span class="material-symbols-outlined text-sm">close</span>
        </button>
      </div>
      
      <div>
        <label for="prod-name-input" class="block text-xs font-semibold text-slate-600 mb-1">Nama Snack</label>
        <input 
          id="prod-name-input"
          bind:value={productForm.name}
          type="text" 
          placeholder="e.g. Basreng Pedas Daun Jeruk"
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div>
        <label for="prod-cat-select" class="block text-xs font-semibold text-slate-600 mb-1">Kategori</label>
        <select 
          id="prod-cat-select"
          bind:value={productForm.category}
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        >
          <option value="Basreng">Basreng</option>
          <option value="Chiki Stick">Chiki Stick</option>
          <option value="Keripik Singkong">Keripik Singkong</option>
          <option value="Makaroni">Makaroni</option>
          <option value="Keripik Kaca">Keripik Kaca</option>
          <option value="Kacang">Kacang</option>
          <option value="Lainnya">Lainnya</option>
        </select>
      </div>

      <div>
        <label for="prod-notes-input" class="block text-xs font-semibold text-slate-600 mb-1">Supplier / Catatan</label>
        <input 
          id="prod-notes-input"
          bind:value={productForm.notes}
          type="text" 
          placeholder="e.g. Supplier: Basreng Barokah (TikTok Shop)"
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div class="flex items-center gap-2 pt-2">
        <button 
          type="button"
          on:click={() => { showAddProduct = false; showEditProduct = false; }}
          class="flex-1 py-2.5 text-xs font-bold text-slate-600 rounded-xl hover:bg-slate-100"
        >
          Batal
        </button>
        <button 
          type="button"
          on:click={handleSaveProduct}
          class="flex-1 py-2.5 text-xs font-bold text-white bg-amber-600 rounded-xl hover:bg-amber-700 shadow-sm shadow-amber-600/30"
        >
          {showEditProduct ? 'Simpan Perubahan' : 'Tambah Snack'}
        </button>
      </div>
    </div>
  </div>
{/if}

<!-- Modal Add/Edit Variant -->
{#if showAddVariant || showEditVariant}
  <div class="fixed inset-0 !m-0 bg-slate-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="bg-white w-full max-w-sm rounded-3xl p-6 shadow-2xl space-y-4 animate-in fade-in zoom-in-95 duration-150">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-900">
          {showEditVariant ? 'Edit Varian Pack' : 'Tambah Varian Pack'}
        </h3>
        <button 
          type="button"
          on:click={() => { showAddVariant = false; showEditVariant = false; }}
          class="w-7 h-7 rounded-full text-slate-400 hover:bg-slate-100 flex items-center justify-center"
        >
          <span class="material-symbols-outlined text-sm">close</span>
        </button>
      </div>
      
      {#if !showEditVariant}
        <div>
          <label for="var-product-select" class="block text-xs font-semibold text-slate-600 mb-1">Pilih Snack</label>
          <select 
            id="var-product-select"
            bind:value={variantForm.productId}
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
          >
            {#each products as p}
              <option value={p.id}>{p.name}</option>
            {/each}
          </select>
        </div>
      {/if}

      <div>
        <label for="var-label-input" class="block text-xs font-semibold text-slate-600 mb-1">Label Varian</label>
        <input 
          id="var-label-input"
          bind:value={variantForm.label}
          type="text" 
          placeholder="e.g. Small 50g atau Regular 100g"
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div class="grid grid-cols-2 gap-2">
        <div>
          <label for="var-weight-input" class="block text-xs font-semibold text-slate-600 mb-1">Berat (gram)</label>
          <input 
            id="var-weight-input"
            bind:value={variantForm.weight}
            type="number" 
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-amber-500/30"
          />
        </div>
        <div>
          <label for="var-price-input" class="block text-xs font-semibold text-slate-600 mb-1">Harga Jual (Rp)</label>
          <input 
            id="var-price-input"
            bind:value={variantForm.price}
            type="number" 
            step="500"
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-amber-500/30"
          />
        </div>
      </div>

      <div>
        <label for="var-minstock-input" class="block text-xs font-semibold text-slate-600 mb-1">Batas Minimum Alert Stok</label>
        <input 
          id="var-minstock-input"
          bind:value={variantForm.minStock}
          type="number" 
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div class="flex items-center gap-2 pt-2">
        <button 
          type="button"
          on:click={() => { showAddVariant = false; showEditVariant = false; }}
          class="flex-1 py-2.5 text-xs font-bold text-slate-600 rounded-xl hover:bg-slate-100"
        >
          Batal
        </button>
        <button 
          type="button"
          on:click={handleSaveVariant}
          class="flex-1 py-2.5 text-xs font-bold text-white bg-amber-600 rounded-xl hover:bg-amber-700 shadow-sm shadow-amber-600/30"
        >
          {showEditVariant ? 'Simpan Perubahan' : 'Tambah Varian'}
        </button>
      </div>
    </div>
  </div>
{/if}

<!-- Modal Add/Edit Packaging Material -->
{#if showAddPackaging || showEditPackaging}
  <div class="fixed inset-0 !m-0 bg-slate-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="bg-white w-full max-w-sm rounded-3xl p-6 shadow-2xl space-y-4 animate-in fade-in zoom-in-95 duration-150">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-bold text-slate-900">
          {showEditPackaging ? 'Edit Bahan Kemasan' : 'Tambah Bahan Kemasan'}
        </h3>
        <button 
          type="button"
          on:click={() => { showAddPackaging = false; showEditPackaging = false; }}
          class="w-7 h-7 rounded-full text-slate-400 hover:bg-slate-100 flex items-center justify-center"
        >
          <span class="material-symbols-outlined text-sm">close</span>
        </button>
      </div>
      
      <div>
        <label for="pkg-name-input" class="block text-xs font-semibold text-slate-600 mb-1">Nama Bahan</label>
        <input 
          id="pkg-name-input"
          bind:value={packagingForm.name}
          type="text" 
          placeholder="e.g. Standing Pouch 9x15 atau Label Kertas"
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div class="grid grid-cols-2 gap-2">
        <div>
          <label for="pkg-unit-input" class="block text-xs font-semibold text-slate-600 mb-1">Satuan</label>
          <input 
            id="pkg-unit-input"
            bind:value={packagingForm.unit}
            type="text" 
            placeholder="pcs / pasang"
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500/30"
          />
        </div>
        <div>
          <label for="pkg-cost-input" class="block text-xs font-semibold text-slate-600 mb-1">Biaya / Unit (Rp)</label>
          <input 
            id="pkg-cost-input"
            bind:value={packagingForm.unitCost}
            type="number" 
            step="50"
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-amber-500/30"
          />
        </div>
      </div>

      <div>
        <label for="pkg-stock-input" class="block text-xs font-semibold text-slate-600 mb-1">Jumlah Stok Saat Ini</label>
        <input 
          id="pkg-stock-input"
          bind:value={packagingForm.stock}
          type="number" 
          class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-amber-500/30"
        />
      </div>

      <div class="flex items-center gap-2 pt-2">
        <button 
          type="button"
          on:click={() => { showAddPackaging = false; showEditPackaging = false; }}
          class="flex-1 py-2.5 text-xs font-bold text-slate-600 rounded-xl hover:bg-slate-100"
        >
          Batal
        </button>
        <button 
          type="button"
          on:click={handleSavePackaging}
          class="flex-1 py-2.5 text-xs font-bold text-white bg-amber-600 rounded-xl hover:bg-amber-700 shadow-sm shadow-amber-600/30"
        >
          {showEditPackaging ? 'Simpan Perubahan' : 'Tambah Bahan'}
        </button>
      </div>
    </div>
  </div>
{/if}
