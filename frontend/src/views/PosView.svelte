<script>
  import { api, createIdempotencyKey } from '../lib/api.js';
  import { numStr, rp, getFlavorArt } from '../lib/format.js';
  import { showToast } from '../lib/stores/toast.svelte.js';
  import Icon from '../lib/components/Icon.svelte';
  import PouchArt from '../lib/components/PouchArt.svelte';

  let {
    variants = [],
    isMobile = false,
    cart = $bindable({}),
    posPayment = $bindable('QRIS'),
    posChannel = $bindable('DIRECT'),
    posNote = $bindable(''),
    mobileCheckoutOpen = $bindable(false),
    onSaleComplete,
  } = $props();

  let posCategory = $state('Semua');
  let submitting = $state(false);
  let idempotencyKey = $state(createIdempotencyKey());

  let categories = $derived.by(() => {
    const uniq = Array.from(new Set(variants.map((v) => v.category).filter(Boolean)));
    return [{ val: 'Semua', label: 'Semua' }, ...uniq.map((c) => ({ val: c, label: c }))];
  });

  let visibleVariants = $derived(
    posCategory === 'Semua' ? variants : variants.filter((v) => v.category === posCategory)
  );

  let cartSummary = $derived.by(() => {
    const items = [];
    for (const [vid, qty] of Object.entries(cart)) {
      if (!qty || qty <= 0) continue;
      const v = variants.find((x) => x.id === vid);
      if (!v) continue;
      items.push({
        variant_id: vid,
        label: `${v.product_name} ${v.label}`,
        quantity: qty,
        unit_price: v.selling_price,
        unit_cost: v.hpp_avg,
        subtotal_amount: v.selling_price * qty,
        subtotal_cogs: v.hpp_avg * qty,
      });
    }
    const totalAmount = items.reduce((s, i) => s + i.subtotal_amount, 0);
    const totalCogs = items.reduce((s, i) => s + i.subtotal_cogs, 0);
    return {
      items,
      totalItems: items.reduce((s, i) => s + i.quantity, 0),
      totalAmount,
      totalCogs,
      estProfit: totalAmount - totalCogs,
    };
  });

  function addCart(vid, e) {
    if (e) e.stopPropagation();
    const v = variants.find((x) => x.id === vid);
    if (!v || v.current_stock <= 0) return;
    const cur = cart[vid] || 0;
    if (cur >= v.current_stock) {
      showToast('Stok maksimal tercapai', `${v.product_name} ${v.label} tersisa ${v.current_stock} pack.`, 'error');
      return;
    }
    cart = { ...cart, [vid]: cur + 1 };
  }

  function decCart(vid, e) {
    if (e) e.stopPropagation();
    const cur = cart[vid] || 0;
    if (cur <= 1) {
      const next = { ...cart };
      delete next[vid];
      cart = next;
    } else {
      cart = { ...cart, [vid]: cur - 1 };
    }
  }

  function clearCart() {
    cart = {};
    idempotencyKey = createIdempotencyKey();
  }

  async function submitSale() {
    if (cartSummary.totalItems === 0 || submitting) return;
    submitting = true;
    const paidAmount = cartSummary.totalAmount;
    const paidItems = cartSummary.totalItems;
    const methodUsed = posPayment;

    try {
      await api.createSale({
        sale_channel: posChannel,
        payment_method: posPayment,
        notes: posNote.trim(),
        idempotency_key: idempotencyKey,
        items: cartSummary.items.map((it) => ({
          variant_id: it.variant_id,
          quantity: it.quantity,
        })),
      });
      cart = {};
      posNote = '';
      posChannel = 'DIRECT';
      mobileCheckoutOpen = false;
      idempotencyKey = createIdempotencyKey();
      showToast(`Penjualan selesai · ${rp(paidAmount)}`, `${paidItems} pack via ${methodUsed}.`);
      await onSaleComplete?.();
    } catch (err) {
      showToast('Gagal menyelesaikan transaksi', err?.message || 'Periksa stok atau koneksi.', 'error');
    } finally {
      submitting = false;
    }
  }

  function handleKeydown(e) {
    if (mobileCheckoutOpen && e.key === 'Escape') {
      mobileCheckoutOpen = false;
      return;
    }
    const tag = document.activeElement?.tagName;
    if (mobileCheckoutOpen || tag === 'INPUT' || tag === 'SELECT' || tag === 'TEXTAREA') return;

    if (/^[1-6]$/.test(e.key)) {
      const target = visibleVariants[Number(e.key) - 1];
      if (target && target.current_stock > 0) {
        e.preventDefault();
        addCart(target.id);
      }
    } else if (e.key === 'Enter' && cartSummary.totalItems > 0 && !isMobile) {
      e.preventDefault();
      submitSale();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#snippet paymentControls()}
  <div class="space-y-2.5">
    <div class="grid grid-cols-3 gap-1.5">
      {#each [
        { id: 'CASH', label: 'Tunai', ic: 'cash', active: 'ds-pay-cash-active' },
        { id: 'QRIS', label: 'QRIS', ic: 'qr', active: 'ds-pay-qris-active' },
        { id: 'TRANSFER', label: 'Transfer', ic: 'bank', active: 'ds-pay-tf-active' },
      ] as m (m.id)}
        <button
          type="button"
          onclick={() => (posPayment = m.id)}
          class="min-h-[42px] px-2 rounded-lg text-xs font-semibold flex items-center justify-center gap-1.5 ds-ease {posPayment === m.id
            ? m.active
            : 'ds-border ds-surface ds-ink-2 ds-nav-hover'}"
        >
          <Icon name={m.ic} class="w-3.5 h-3.5" />
          <span>{m.label}</span>
        </button>
      {/each}
    </div>

    <label class="flex items-center justify-between px-3 py-2 rounded-lg ds-surface ds-border cursor-pointer">
      <span class="text-xs font-medium ds-ink">Catat sebagai Meja Kejujuran</span>
      <input
        type="checkbox"
        checked={posChannel === 'HONESTY_BOX'}
        onchange={(e) => (posChannel = e.currentTarget.checked ? 'HONESTY_BOX' : 'DIRECT')}
        class="w-4 h-4"
        style="accent-color:var(--ds-accent)"
      />
    </label>

    <input
      type="text"
      bind:value={posNote}
      placeholder="Catatan opsional (mis. Meja Mas Andi)"
      class="w-full px-3 py-2 text-xs rounded-lg ds-input-surface"
    />
  </div>
{/snippet}

{#snippet skuGrid()}
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2 overflow-x-auto">
      <div class="flex items-center gap-1.5">
        {#each categories as c (c.val)}
          <button
            type="button"
            onclick={() => (posCategory = c.val)}
            class="px-3 py-1.5 rounded-lg text-xs whitespace-nowrap ds-ease {posCategory === c.val
              ? 'ds-btn-chip font-semibold'
              : 'ds-surface ds-ink-2 ds-card ds-nav-hover font-medium'}"
          >
            {c.label}
          </button>
        {/each}
      </div>
      {#if !isMobile}
        <span class="text-xs ds-ink-3 hidden lg:inline">Tombol 1–6 tambah cepat · Enter bayar</span>
      {/if}
    </div>

    {#if visibleVariants.length === 0}
      <div class="ds-surface rounded-2xl ds-card p-8 text-center text-xs ds-ink-2">
        Belum ada varian produk aktif. Tambahkan snack melalui menu Katalog di Laptop.
      </div>
    {:else}
      <div class="grid {isMobile ? 'grid-cols-2 gap-3' : 'grid-cols-2 xl:grid-cols-3 gap-4'}">
        {#each visibleVariants as v, idx (v.id)}
          {@const qty = cart[v.id] || 0}
          {@const oos = v.current_stock <= 0}
          {@const low = !oos && v.current_stock <= v.min_stock_alert}
          {@const art = getFlavorArt(v.product_name, v.category)}
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            onclick={(e) => { if (!oos) addCart(v.id, e); }}
            class="group rounded-2xl ds-surface overflow-hidden flex flex-col justify-between ds-ease select-none {oos
              ? 'opacity-50 ds-card cursor-not-allowed'
              : qty > 0
              ? 'ds-card-selected cursor-pointer'
              : 'ds-card ds-card-interactive cursor-pointer'}"
          >
            <div class="relative {isMobile ? 'h-24' : 'h-28'} w-full overflow-hidden flex items-center justify-center" style="background:{art.stageVar}">
              <div class="w-full h-full group-hover:scale-[1.03] ds-ease">
                <PouchArt productName={v.product_name} category={v.category} weightGrams={v.target_weight_grams} />
              </div>
              <span class="absolute top-2.5 left-2.5 px-2 py-0.5 rounded-md ds-pouch-badge text-xs font-medium tabular-nums">
                {v.target_weight_grams}g
              </span>
              {#if qty > 0}
                <span class="absolute top-2.5 right-2.5 min-w-[28px] h-6 px-2 rounded-full ds-btn-chip text-xs font-semibold tabular-nums flex items-center justify-center shadow-sm">
                  ×{qty}
                </span>
              {:else if !isMobile && idx < 6}
                <span class="absolute top-2.5 right-2.5 px-1.5 py-0.5 rounded-md ds-pouch-key text-xs font-mono">
                  {idx + 1}
                </span>
              {/if}
            </div>

            <div class="p-3 sm:p-3.5 flex-1 flex flex-col justify-between gap-2.5">
              <div>
                <div class="text-sm font-semibold ds-ink leading-snug">{v.product_name}</div>
                <div class="flex items-center justify-between gap-2 mt-0.5">
                  <span class="text-xs ds-ink-2">{v.label}</span>
                  {#if oos}
                    <span class="text-xs font-medium ds-danger-text">Habis</span>
                  {:else if low}
                    <span class="inline-flex items-center gap-1.5 text-xs font-semibold ds-warn-text">
                      <span class="w-1.5 h-1.5 rounded-full ds-warn-dot"></span>
                      Sisa {v.current_stock}
                    </span>
                  {:else}
                    <span class="text-xs ds-ink-2 tabular-nums">{v.current_stock} pcs</span>
                  {/if}
                </div>
              </div>

              <div class="pt-2 ds-border-t flex items-center justify-between gap-1.5">
                <div class="{isMobile ? 'text-sm' : 'text-base'} font-semibold tabular-nums tracking-tight ds-ink whitespace-nowrap">
                  <span class="text-xs font-normal ds-ink-2">Rp </span>{numStr(v.selling_price)}
                </div>
                {#if qty > 0}
                  <!-- svelte-ignore a11y_click_events_have_key_events -->
                  <!-- svelte-ignore a11y_no_static_element_interactions -->
                  <div class="flex items-center gap-1 shrink-0" onclick={(e) => e.stopPropagation()}>
                    <button
                      type="button"
                      onclick={(e) => decCart(v.id, e)}
                      aria-label="Kurangi"
                      class="{isMobile ? 'w-7 h-7' : 'w-8 h-8'} rounded-lg ds-btn-muted flex items-center justify-center ds-ease"
                    >
                      <Icon name="minus" class="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      onclick={(e) => addCart(v.id, e)}
                      aria-label="Tambah"
                      class="{isMobile ? 'w-7 h-7' : 'w-8 h-8'} rounded-lg ds-btn-accent flex items-center justify-center ds-ease"
                    >
                      <Icon name="plus" class="w-3.5 h-3.5" />
                    </button>
                  </div>
                {:else if !oos}
                  <span class="{isMobile ? 'w-7 h-7' : 'w-8 h-8'} shrink-0 rounded-lg ds-pos-add-idle flex items-center justify-center ds-ease">
                    <Icon name="plus" class="w-4 h-4" />
                  </span>
                {/if}
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/snippet}

{#if isMobile}
  {@render skuGrid()}
{:else}
  <div class="flex-1 flex min-h-0">
    <div class="flex-1 p-6 space-y-5 overflow-y-auto ds-scroll">
      {@render skuGrid()}
    </div>

    <!-- Docked Full-Height Register Receipt Rail -->
    <aside class="w-[356px] ds-subtle ds-border-l p-5 flex flex-col justify-between shrink-0">
      <div class="space-y-4 flex-1 flex flex-col min-h-0">
        <div class="flex items-center justify-between pb-3 ds-border-b">
          <div class="flex items-center gap-2">
            <h3 class="text-sm font-semibold ds-ink">Keranjang Kasir</h3>
            {#if cartSummary.totalItems > 0}
              <span class="px-2 py-0.5 rounded-full ds-muted-bg ds-ink-2 text-xs font-medium tabular-nums">
                {cartSummary.totalItems} pack
              </span>
            {/if}
          </div>
          {#if cartSummary.totalItems > 0}
            <button type="button" onclick={clearCart} class="text-xs font-medium ds-danger-text hover:underline">
              Kosongkan
            </button>
          {:else}
            <span class="text-xs ds-ink-3">Siap</span>
          {/if}
        </div>

        {#if cartSummary.totalItems === 0}
          <div class="flex-1 flex flex-col items-center justify-center text-center py-12 ds-ink-2 space-y-2">
            <Icon name="kasir" class="w-6 h-6 ds-ink-3" />
            <p class="text-xs">Klik kartu snack atau tekan tombol 1–6 untuk memulai transaksi.</p>
          </div>
        {:else}
          <div class="flex-1 overflow-y-auto ds-divide pr-1 ds-scroll">
            {#each cartSummary.items as it (it.variant_id)}
              <div class="py-2.5 flex items-center justify-between gap-2">
                <div class="min-w-0">
                  <div class="text-xs font-semibold ds-ink truncate">{it.label}</div>
                  <div class="text-xs ds-ink-2 tabular-nums">{rp(it.unit_price)} × {it.quantity}</div>
                </div>
                <div class="flex items-center gap-2 shrink-0">
                  <button
                    type="button"
                    onclick={(e) => decCart(it.variant_id, e)}
                    aria-label="Kurangi item"
                    class="w-7 h-7 rounded-md ds-surface ds-card ds-ink flex items-center justify-center ds-nav-hover"
                  >
                    <Icon name="minus" class="w-3.5 h-3.5" />
                  </button>
                  <span class="text-xs font-semibold tabular-nums ds-ink min-w-[66px] text-right">
                    {rp(it.subtotal_amount)}
                  </span>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      {#if cartSummary.totalItems > 0}
        <div class="pt-4 ds-border-dashed-t space-y-3.5 mt-4">
          <div class="flex items-baseline justify-between">
            <div>
              <div class="text-xs ds-ink-2">Total tagihan</div>
              <div class="text-xs font-medium ds-profit-text tabular-nums mt-0.5">
                Est. laba +{rp(cartSummary.estProfit)}
              </div>
            </div>
            <span class="text-2xl font-semibold tabular-nums tracking-tight ds-ink">
              {rp(cartSummary.totalAmount)}
            </span>
          </div>

          {@render paymentControls()}

          <button
            type="button"
            disabled={submitting}
            onclick={submitSale}
            class="w-full min-h-[46px] rounded-xl ds-btn-accent text-xs font-semibold flex items-center justify-center gap-2 ds-ease"
          >
            <Icon name="check" class="w-4 h-4" />
            <span>{submitting ? 'Memproses...' : `Selesaikan (${rp(cartSummary.totalAmount)})`}</span>
          </button>
        </div>
      {/if}
    </aside>
  </div>
{/if}

{#if isMobile && mobileCheckoutOpen && cartSummary.totalItems > 0}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    onclick={(e) => { if (e.target === e.currentTarget) mobileCheckoutOpen = false; }}
    class="ds-app ds-modal-backdrop fixed inset-0 z-50 flex items-end justify-center backdrop-blur-xs"
  >
    <div class="ds-surface ds-ink ds-border w-full max-w-md rounded-t-2xl shadow-2xl max-h-[90vh] overflow-y-auto p-5 space-y-4">
      <div class="flex items-center justify-between ds-border-b pb-3">
        <div>
          <h3 class="text-base font-semibold ds-ink">Konfirmasi Pembayaran</h3>
          <p class="text-xs ds-ink-2 tabular-nums">{cartSummary.totalItems} pack · {rp(cartSummary.totalAmount)}</p>
        </div>
        <button type="button" onclick={() => (mobileCheckoutOpen = false)} aria-label="Tutup" class="p-1.5 rounded-lg ds-ink-2 ds-nav-hover">
          <Icon name="x" class="w-5 h-5" />
        </button>
      </div>

      <div class="max-h-36 overflow-y-auto ds-divide">
        {#each cartSummary.items as it (it.variant_id)}
          <div class="flex justify-between text-xs ds-ink py-1.5">
            <span>{it.quantity}× {it.label}</span>
            <span class="font-semibold tabular-nums">{rp(it.subtotal_amount)}</span>
          </div>
        {/each}
      </div>

      {@render paymentControls()}

      <button
        type="button"
        disabled={submitting}
        onclick={submitSale}
        class="w-full min-h-[48px] rounded-xl ds-btn-accent text-xs font-semibold ds-ease"
      >
        {submitting ? 'Memproses...' : `Selesaikan (${rp(cartSummary.totalAmount)})`}
      </button>
    </div>
  </div>
{/if}
