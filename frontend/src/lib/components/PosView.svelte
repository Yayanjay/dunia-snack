<script>
  import { onMount } from 'svelte';
  import { getVariants, checkoutSale, getSales, voidSale } from '../api.js';
  import { formatRupiah } from '../utils.js';

  let variants = [];
  let loading = true;
  let error = null;
  let activeTab = 'pos'; // 'pos' | 'history'

  // Cart state: map variantId -> quantity
  let cart = {};

  // Checkout modal
  let showCheckoutModal = false;
  let paymentMethod = 'CASH'; // 'CASH' | 'QRIS' | 'TRANSFER'
  let note = '';
  let submitting = false;
  let successNotice = null;

  // History state
  let todaySales = [];
  let historyLoading = false;

  onMount(async () => {
    await loadCatalog();
  });

  async function loadCatalog() {
    loading = true;
    error = null;
    try {
      const data = await getVariants(null, true);
      variants = data || [];
    } catch (err) {
      error = err.message || 'Gagal memuat katalog snack';
    } finally {
      loading = false;
    }
  }

  async function loadTodaySales() {
    historyLoading = true;
    try {
      const today = new Date().toISOString().split('T')[0];
      const data = await getSales(1, 50, today, today);
      todaySales = data.items || [];
    } catch (err) {
      console.error('Failed to load today sales:', err);
    } finally {
      historyLoading = false;
    }
  }

  function addToCart(variant) {
    if (variant.current_stock <= 0) return;
    const current = cart[variant.id] || 0;
    if (current < variant.current_stock) {
      cart[variant.id] = current + 1;
      cart = { ...cart };
    }
  }

  function removeFromCart(variantId) {
    if (!cart[variantId]) return;
    if (cart[variantId] <= 1) {
      delete cart[variantId];
    } else {
      cart[variantId] -= 1;
    }
    cart = { ...cart };
  }

  function clearCart() {
    cart = {};
  }

  $: cartItems = Object.entries(cart).map(([variantId, qty]) => {
    const v = variants.find(item => item.id === variantId);
    return {
      variantId,
      quantity: qty,
      label: v ? `${v.product_name} - ${v.label}` : 'Snack',
      unitPrice: v ? Number(v.selling_price) : 0,
      subtotal: v ? Number(v.selling_price) * qty : 0,
      maxStock: v ? v.current_stock : 0
    };
  });

  $: totalItems = cartItems.reduce((acc, it) => acc + it.quantity, 0);
  $: totalAmount = cartItems.reduce((acc, it) => acc + it.subtotal, 0);

  async function handleCheckout() {
    if (totalItems === 0 || submitting) return;

    submitting = true;
    error = null;

    try {
      const idempotencyKey = `pos_${Date.now()}_${Math.random().toString(36).substring(2, 9)}`;
      const payload = {
        payment_method: paymentMethod,
        notes: note.trim() ? note.trim() : null,
        idempotency_key: idempotencyKey,
        items: cartItems.map(it => ({
          variant_id: it.variantId,
          quantity: it.quantity
        }))
      };

      const result = await checkoutSale(payload, idempotencyKey);

      // Trigger lightweight haptic feedback if available
      if (navigator.vibrate) {
        navigator.vibrate([40, 30, 60]);
      }

      successNotice = {
        saleId: result.id,
        total: totalAmount,
        method: paymentMethod,
        itemsCount: totalItems
      };

      cart = {};
      note = '';
      showCheckoutModal = false;

      // Refresh catalog to get latest stock
      await loadCatalog();

      setTimeout(() => {
        successNotice = null;
      }, 4000);
    } catch (err) {
      alert('Gagal transaksi: ' + (err.message || 'Terjadi kesalahan'));
    } finally {
      submitting = false;
    }
  }

  async function handleVoid(sale) {
    const reason = prompt('Masukkan alasan pembatalan (void) transaksi ini:', 'Salah input kasir / batal beli');
    if (!reason) return;

    try {
      await voidSale(sale.id, reason);
      alert('Transaksi berhasil dibatalkan dan stok telah dikembalikan.');
      await loadTodaySales();
      await loadCatalog();
    } catch (err) {
      alert('Gagal membatalkan transaksi: ' + (err.message || 'Error'));
    }
  }

  function quickAddHonestyBatch() {
    // Quick add 1 of every active snack
    variants.forEach(v => {
      if (v.current_stock > 0 && !cart[v.id]) {
        cart[v.id] = 1;
      }
    });
    cart = { ...cart };
    note = 'Rekonsiliasi Kejujuran Meja Siang';
  }
</script>

<div class="space-y-6">
  <!-- View Header & Controls -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 bg-white p-4 sm:p-5 rounded-2xl border border-slate-200/80 shadow-xs">
    <div>
      <h3 class="text-sm font-bold text-slate-800">Kasir & Point of Sale</h3>
      <p class="text-xs text-slate-500">Pencatatan transaksi kasir kilat dan rekonsiliasi kejujuran meja</p>
    </div>

    <div class="flex items-center gap-2 self-start sm:self-auto">
      <div class="flex bg-slate-100 p-1 rounded-xl text-xs font-bold">
        <button 
          type="button"
          on:click={() => activeTab = 'pos'}
          class="px-3.5 py-1.5 rounded-lg transition-all {activeTab === 'pos' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          Kasir Penjualan
        </button>
        <button 
          type="button"
          on:click={() => { activeTab = 'history'; loadTodaySales(); }}
          class="px-3.5 py-1.5 rounded-lg transition-all {activeTab === 'history' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-900'}"
        >
          Riwayat Hari Ini
        </button>
      </div>

      {#if activeTab === 'pos'}
        <button 
          type="button"
          on:click={quickAddHonestyBatch}
          class="text-xs font-bold text-amber-700 bg-amber-50 hover:bg-amber-100 border border-amber-200/80 px-3 py-1.5 rounded-xl active:scale-95 transition-all shadow-xs flex items-center gap-1.5"
          title="Pintasan cepat untuk rekonsiliasi stok kejujuran meja"
        >
          <span>⚡</span>
          <span>Batch Kejujuran</span>
        </button>
      {/if}
    </div>
  </div>

  {#if successNotice}
    <div class="p-3 bg-emerald-50 border border-emerald-300 rounded-xl flex items-center justify-between text-emerald-800 text-xs shadow-sm animate-pulse">
      <div class="flex items-center gap-2">
        <span class="text-base">✅</span>
        <div>
          <p class="font-bold">Transaksi Sukses! {formatRupiah(successNotice.total)}</p>
          <p class="text-[10px] text-emerald-600">{successNotice.itemsCount} pack via {successNotice.method}</p>
        </div>
      </div>
      <button on:click={() => successNotice = null} class="text-emerald-500 hover:text-emerald-700 font-bold px-1">✕</button>
    </div>
  {/if}

  {#if activeTab === 'pos'}
    <!-- Responsive Desktop & Mobile POS Layout -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Snack Products Grid (Left: 8 cols on desktop) -->
      <div class="lg:col-span-8 space-y-4">
        {#if loading}
          <div class="py-20 text-center text-slate-400 text-xs bg-white rounded-3xl border border-slate-200">
            <div class="w-7 h-7 border-2 border-amber-600 border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
            Memuat katalog snack...
          </div>
        {:else if error}
          <div class="p-4 bg-rose-50 border border-rose-200 rounded-2xl text-rose-700 text-xs">
            {error}
          </div>
        {:else if variants.length === 0}
          <div class="py-20 text-center text-slate-400 text-xs bg-white rounded-3xl border border-slate-200">
            Belum ada varian snack aktif di katalog.
          </div>
        {:else}
          <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-4">
            {#each variants as variant}
              {@const inCart = cart[variant.id] || 0}
              {@const isOutOfStock = variant.current_stock <= 0}
              {@const isLowStock = !isOutOfStock && variant.current_stock <= variant.min_stock_alert}

              <div 
                class="bg-white border rounded-2xl p-5 flex flex-col justify-between shadow-xs transition-all min-h-[195px] relative {isOutOfStock ? 'opacity-50 border-slate-200 bg-slate-50' : inCart > 0 ? 'border-amber-500 ring-2 ring-amber-500/20 shadow-amber-100' : 'border-slate-200/80 hover:border-amber-300'}"
              >
                <div>
                  <!-- Stock pill & grammage -->
                  <div class="flex items-center justify-between mb-2.5">
                    <span class="text-xs font-semibold px-2.5 py-0.5 rounded-full {isOutOfStock ? 'bg-rose-100 text-rose-700' : isLowStock ? 'bg-orange-100 text-orange-700' : 'bg-emerald-100 text-emerald-800'}">
                      {isOutOfStock ? 'Habis' : `Sisa ${variant.current_stock}`}
                    </span>
                    <span class="text-xs text-slate-400 font-mono font-medium">
                      {variant.target_weight_grams}g
                    </span>
                  </div>

                  <h4 class="text-base font-bold text-slate-900 leading-snug line-clamp-1">{variant.product_name}</h4>
                  <p class="text-xs text-slate-500 mt-0.5">{variant.label}</p>
                </div>

                <div class="pt-3 border-t border-slate-100 flex items-center justify-between mt-auto">
                  <div>
                    <span class="text-[10px] text-slate-400 block font-mono">Harga Jual</span>
                    <span class="text-base font-extrabold font-mono text-slate-900">
                      {formatRupiah(variant.selling_price)}
                    </span>
                  </div>

                  {#if isOutOfStock}
                    <span class="text-xs font-semibold text-slate-400 py-1.5 px-3 bg-slate-100 rounded-xl">Kosong</span>
                  {:else if inCart > 0}
                    <div class="flex items-center gap-1.5 bg-amber-50 rounded-xl p-1 border border-amber-200">
                      <button 
                        type="button"
                        on:click|stopPropagation={() => removeFromCart(variant.id)}
                        aria-label={`Kurangi ${variant.product_name} ${variant.label}`}
                        class="w-8 h-8 rounded-lg bg-white text-slate-700 font-extrabold text-sm flex items-center justify-center shadow-xs active:scale-90"
                      >
                        -
                      </button>
                      <span class="text-xs font-black text-amber-900 px-1.5 min-w-[20px] text-center">{inCart}</span>
                      <button 
                        type="button"
                        on:click|stopPropagation={() => addToCart(variant)}
                        disabled={inCart >= variant.current_stock}
                        aria-label={`Tambah ${variant.product_name} ${variant.label}`}
                        class="w-8 h-8 rounded-lg bg-amber-600 text-white font-extrabold text-sm flex items-center justify-center shadow-xs active:scale-90 disabled:opacity-40"
                      >
                        +
                      </button>
                    </div>
                  {:else}
                    <button 
                      type="button"
                      on:click={() => addToCart(variant)}
                      aria-label={`Beli ${variant.product_name} ${variant.label}`}
                      class="min-h-[38px] px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white rounded-xl text-xs font-bold active:scale-95 transition-all shadow-xs flex items-center justify-center gap-1"
                    >
                      <span>+</span> Beli
                    </button>
                  {/if}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Desktop Persistent Order Panel (Right: 4 cols on desktop) -->
      <div class="hidden lg:block lg:col-span-4 sticky top-24">
        <div class="bg-white rounded-2xl p-6 border border-slate-200/80 shadow-xs space-y-4">
          <div class="flex items-center justify-between border-b border-slate-100 pb-3">
            <div>
              <h3 class="text-sm font-black text-slate-900 uppercase tracking-wider">Pesanan Aktif</h3>
              <p class="text-[11px] text-slate-400">{totalItems} pack snack dipilih</p>
            </div>
            {#if totalItems > 0}
              <button 
                type="button"
                on:click={clearCart}
                class="text-xs font-bold text-rose-600 hover:text-rose-700 active:scale-95 transition-all"
              >
                Kosongkan
              </button>
            {/if}
          </div>

          {#if totalItems === 0}
            <div class="py-12 text-center text-slate-400 text-xs space-y-2">
              <span class="text-3xl block">🛒</span>
              <p class="font-medium">Keranjang masih kosong.</p>
              <p class="text-[11px] text-slate-400">Klik tombol <b>+ Beli</b> pada snack di sebelah kiri untuk memulai transaksi kasir.</p>
            </div>
          {:else}
            <!-- Items list in cart -->
            <div class="max-h-60 overflow-y-auto space-y-2 pr-1">
              {#each cartItems as it}
                <div class="flex items-center justify-between p-2.5 rounded-2xl bg-slate-50 border border-slate-100 text-xs">
                  <div class="flex-1 min-w-0 pr-2">
                    <p class="font-bold text-slate-900 truncate">{it.label}</p>
                    <p class="text-[10px] text-slate-400 font-mono">{formatRupiah(it.unitPrice)} / pack</p>
                  </div>
                  <div class="flex items-center gap-2">
                    <div class="flex items-center gap-1 bg-white rounded-lg p-0.5 border border-slate-200">
                      <button 
                        type="button" 
                        on:click={() => removeFromCart(it.variantId)} 
                        class="w-6 h-6 rounded bg-slate-100 font-bold text-xs"
                      >
                        -
                      </button>
                      <span class="text-xs font-bold px-1.5 min-w-[16px] text-center">{it.quantity}</span>
                      <button 
                        type="button" 
                        on:click={() => {
                          const v = variants.find(x => x.id === it.variantId);
                          if (v) addToCart(v);
                        }} 
                        disabled={it.quantity >= it.maxStock}
                        class="w-6 h-6 rounded bg-amber-600 text-white font-bold text-xs disabled:opacity-40"
                      >
                        +
                      </button>
                    </div>
                    <span class="font-extrabold font-mono text-slate-900 min-w-[65px] text-right">
                      {formatRupiah(it.subtotal)}
                    </span>
                  </div>
                </div>
              {/each}
            </div>

            <!-- Total Banner -->
            <div class="p-3.5 bg-amber-50 rounded-2xl border border-amber-200/80 flex items-center justify-between">
              <span class="text-xs font-bold text-amber-950 uppercase">Total Tagihan</span>
              <span class="text-lg font-black font-mono text-amber-700">{formatRupiah(totalAmount)}</span>
            </div>

            <!-- Payment Method Radio Buttons -->
            <div class="space-y-1.5">
              <span class="text-xs font-bold text-slate-800 block">Metode Pembayaran</span>
              <div role="radiogroup" aria-label="Pilih metode pembayaran desktop" class="grid grid-cols-3 gap-2">
                <button 
                  type="button"
                  on:click={() => paymentMethod = 'CASH'}
                  class="py-2 px-1 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'CASH' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
                >
                  💵 Tunai
                </button>
                <button 
                  type="button"
                  on:click={() => paymentMethod = 'QRIS'}
                  class="py-2 px-1 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'QRIS' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
                >
                  📱 QRIS
                </button>
                <button 
                  type="button"
                  on:click={() => paymentMethod = 'TRANSFER'}
                  class="py-2 px-1 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'TRANSFER' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
                >
                  🏦 Transfer
                </button>
              </div>
            </div>

            <!-- Notes input -->
            <div class="space-y-1">
              <label for="pos-desktop-note" class="text-xs font-bold text-slate-800 block">Catatan Transaksi</label>
              <input 
                id="pos-desktop-note"
                type="text" 
                bind:value={note}
                placeholder="Misal: Meja Zayyan, Kejujuran Sore"
                class="w-full text-xs p-2.5 bg-slate-50 border border-slate-200 rounded-xl focus:border-amber-600 outline-none"
              />
            </div>

            <!-- Checkout CTA Button -->
            <button 
              type="button"
              on:click={handleCheckout}
              disabled={submitting}
              class="w-full py-3.5 bg-amber-600 hover:bg-amber-700 text-white font-black rounded-2xl text-xs shadow-lg shadow-amber-600/30 active:scale-98 transition-all disabled:opacity-50 flex items-center justify-center gap-2"
            >
              {#if submitting}
                <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                <span>Memproses Pembayaran...</span>
              {:else}
                <span>✓ Selesaikan Transaksi ({formatRupiah(totalAmount)})</span>
              {/if}
            </button>
          {/if}
        </div>
      </div>
    </div>

    <!-- Sticky Bottom Cart Bar (Mobile screens only: lg:hidden) -->
    {#if totalItems > 0}
      <div class="lg:hidden fixed bottom-20 left-4 right-4 max-w-md mx-auto z-30">
        <div class="bg-slate-900 text-white rounded-2xl p-3.5 shadow-2xl flex items-center justify-between border border-slate-800 animate-slide-up">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-xl bg-amber-500 text-white flex items-center justify-center font-bold text-base shadow-sm">
              {totalItems}
            </div>
            <div>
              <p class="text-[10px] text-slate-400 uppercase tracking-wider font-semibold">Total Pembelian</p>
              <p class="text-sm font-black text-amber-400">{formatRupiah(totalAmount)}</p>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <button 
              on:click={clearCart}
              class="px-2.5 py-2 text-slate-400 hover:text-white text-xs font-medium active:scale-95"
            >
              Batal
            </button>
            <button 
              on:click={() => showCheckoutModal = true}
              class="px-4 py-2 bg-amber-500 hover:bg-amber-400 text-slate-950 font-black rounded-xl text-xs flex items-center gap-1 active:scale-95 transition-all shadow-md shadow-amber-500/20"
            >
              Bayar Sekarang →
            </button>
          </div>
        </div>
      </div>
    {/if}

  {:else}
    <!-- Today Sales History Tab -->
    <div class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-bold text-slate-800">Transaksi Hari Ini</h3>
        <button on:click={loadTodaySales} class="text-xs text-amber-700 font-semibold hover:underline">
          🔄 Muat Ulang
        </button>
      </div>

      {#if historyLoading}
        <div class="py-12 text-center text-slate-400 text-xs">Memuat riwayat penjualan...</div>
      {:else if todaySales.length === 0}
        <div class="py-12 text-center text-slate-400 text-xs bg-white rounded-2xl border border-slate-200">
          Belum ada transaksi penjualan hari ini.
        </div>
      {:else}
        <div class="space-y-2">
          {#each todaySales as sale}
            <div class="bg-white border rounded-2xl p-4 shadow-xs {sale.is_void ? 'opacity-60 bg-slate-50 border-dashed' : 'border-slate-200/80'}">
              <div class="flex items-start justify-between">
                <div>
                  <div class="flex items-center gap-2 mb-1">
                    <span class="text-xs font-black text-slate-900">{formatRupiah(sale.total_amount)}</span>
                    <span class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-slate-100 text-slate-700">
                      {sale.payment_method}
                    </span>
                    {#if sale.is_void}
                      <span class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-rose-100 text-rose-700">
                        VOID
                      </span>
                    {/if}
                  </div>
                  <p class="text-[10px] text-slate-400">
                    {new Date(sale.sale_time).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })}
                    {#if sale.notes}• "{sale.notes}"{/if}
                  </p>
                </div>

                {#if !sale.is_void}
                  <button 
                    on:click={() => handleVoid(sale)}
                    class="text-[10px] font-bold text-rose-600 hover:text-rose-800 bg-rose-50 border border-rose-200 px-2 py-1 rounded-lg active:scale-95"
                  >
                    Batalkan (Void)
                  </button>
                {/if}
              </div>

              <!-- Item details -->
              {#if sale.items && sale.items.length > 0}
                <div class="mt-2 pt-2 border-t border-slate-100 text-[11px] text-slate-600 space-y-0.5">
                  {#each sale.items as it}
                    <div class="flex justify-between">
                      <span>{it.quantity}x {it.product_name} ({it.variant_label})</span>
                      <span class="font-medium text-slate-800">{formatRupiah(it.subtotal_amount)}</span>
                    </div>
                  {/each}
                </div>
              {/if}

              {#if sale.is_void && sale.void_reason}
                <p class="mt-1 text-[10px] text-rose-500 italic">Alasan void: {sale.void_reason}</p>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<!-- Checkout Bottom Sheet Modal -->
{#if showCheckoutModal}
  <div class="fixed inset-0 !m-0 bg-slate-900/60 backdrop-blur-xs z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
    <div class="bg-white w-full max-w-md rounded-t-3xl sm:rounded-2xl p-5 sm:p-6 shadow-2xl space-y-4 max-h-[90vh] overflow-y-auto animate-slide-up sm:animate-none border border-slate-100">
      <div class="flex items-center justify-between border-b pb-3">
        <div>
          <h3 class="text-base font-extrabold text-slate-900">Konfirmasi Pembayaran</h3>
          <p class="text-xs text-slate-500">{totalItems} pack snack dipilih</p>
        </div>
        <button on:click={() => showCheckoutModal = false} class="text-slate-400 hover:text-slate-600 font-bold p-1">✕</button>
      </div>

      <!-- Item review list -->
      <div class="max-h-36 overflow-y-auto space-y-1.5 pr-1">
        {#each cartItems as it}
          <div class="flex items-center justify-between text-xs py-1 border-b border-slate-50">
            <span class="text-slate-700 font-medium">{it.quantity}x {it.label}</span>
            <span class="text-slate-900 font-bold">{formatRupiah(it.subtotal)}</span>
          </div>
        {/each}
      </div>

      <!-- Total banner -->
      <div class="p-3 bg-amber-50 rounded-xl border border-amber-200 flex items-center justify-between">
        <span class="text-xs font-bold text-amber-900">Total Tagihan</span>
        <span class="text-base font-black text-amber-700">{formatRupiah(totalAmount)}</span>
      </div>

      <!-- Payment Method -->
      <div class="space-y-1.5">
        <span class="block text-xs font-bold text-slate-800">Metode Pembayaran</span>
        <div id="pos-payment-method" role="radiogroup" aria-label="Pilih metode pembayaran" class="grid grid-cols-3 gap-2">
          <button 
            type="button"
            on:click={() => paymentMethod = 'CASH'}
            class="py-2.5 px-2 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'CASH' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600'}"
          >
            💵 Tunai (Kotak)
          </button>
          <button 
            type="button"
            on:click={() => paymentMethod = 'QRIS'}
            class="py-2.5 px-2 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'QRIS' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600'}"
          >
            📱 QRIS Statis
          </button>
          <button 
            type="button"
            on:click={() => paymentMethod = 'TRANSFER'}
            class="py-2.5 px-2 rounded-xl text-xs font-bold border text-center transition-all {paymentMethod === 'TRANSFER' ? 'border-amber-600 bg-amber-50 text-amber-900 ring-2 ring-amber-500/20' : 'border-slate-200 text-slate-600'}"
          >
            🏦 Transfer
          </button>
        </div>
      </div>

      <!-- Notes input -->
      <div class="space-y-1">
        <label for="pos-note-input" class="text-xs font-bold text-slate-800">Catatan (Opsional)</label>
        <input 
          id="pos-note-input"
          type="text" 
          bind:value={note}
          placeholder="Misal: Kejujuran Meja, Titip Zayyan, dll."
          class="w-full text-xs p-2.5 bg-slate-50 border border-slate-200 rounded-xl focus:outline-hidden focus:border-amber-500"
        />
      </div>

      <!-- Submit button -->
      <button 
        type="button"
        on:click={handleCheckout}
        disabled={submitting}
        class="w-full py-3 bg-amber-600 hover:bg-amber-700 text-white font-extrabold rounded-xl text-xs shadow-md active:scale-98 transition-all disabled:opacity-50"
      >
        {submitting ? 'Memproses Transaksi...' : `Selesaikan Transaksi (${formatRupiah(totalAmount)})`}
      </button>
    </div>
  </div>
{/if}
