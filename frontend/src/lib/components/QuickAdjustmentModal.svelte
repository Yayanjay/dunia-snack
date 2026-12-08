<script>
  import { api } from '../api.js';
  import { rp, getFlavorArt } from '../format.js';
  import { showToast } from '../stores/toast.svelte.js';
  import Icon from './Icon.svelte';

  let { variants = [], onClose, onSaved } = $props();

  let availVariants = $derived(variants.filter((v) => v.current_stock > 0));
  let type = $state('OWNER_CONSUMPTION');
  let variantId = $state('');
  let qty = $state(1);
  let notes = $state('');
  let submitting = $state(false);

  $effect(() => {
    if (!variantId || !variants.some((v) => v.id === variantId && v.current_stock > 0)) {
      variantId = availVariants[0]?.id || variants[0]?.id || '';
    }
  });

  let selected = $derived(variants.find((v) => v.id === variantId));
  let estCost = $derived((selected?.hpp_avg || 0) * qty);

  async function submit() {
    if (!selected || selected.current_stock < qty || submitting) {
      showToast('Stok tidak mencukupi', 'Pilih varian lain yang tersedia.', 'error');
      return;
    }
    submitting = true;
    try {
      await api.createAdjustment({
        variant_id: selected.id,
        adjustment_type: type,
        quantity: qty,
        notes: notes.trim(),
      });
      const title = type === 'OWNER_CONSUMPTION' ? 'Prive ngemil dicatat' : 'Barang rusak dicatat';
      showToast(title, `${selected.product_name} ${selected.label} · ${rp(estCost)}`);
      await onSaved?.();
      onClose?.();
    } catch (err) {
      showToast('Gagal menyimpan', err?.message || 'Coba ulangi.', 'error');
    } finally {
      submitting = false;
    }
  }

  function handleKey(e) {
    if (e.key === 'Escape') onClose?.();
  }
</script>

<svelte:window onkeydown={handleKey} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  onclick={(e) => { if (e.target === e.currentTarget) onClose?.(); }}
  class="ds-app ds-modal-backdrop fixed inset-0 z-50 flex items-end sm:items-center justify-center backdrop-blur-xs p-0 sm:p-4"
>
  <div class="ds-surface ds-ink ds-border w-full max-w-md rounded-t-2xl sm:rounded-2xl shadow-2xl max-h-[90vh] overflow-y-auto p-5 sm:p-6 space-y-4">
    <div class="flex items-start justify-between gap-3 ds-border-b pb-3.5">
      <div>
        <h3 class="text-base font-semibold ds-ink">Catat Ngemil / Barang Rusak</h3>
        <p class="text-xs ds-ink-2 mt-0.5">Mengurangi stok rak di harga HPP agar pembukuan akurat</p>
      </div>
      <button type="button" onclick={onClose} aria-label="Tutup" class="p-1.5 rounded-lg ds-ink-2 ds-nav-hover">
        <Icon name="x" class="w-5 h-5" />
      </button>
    </div>

    <div class="grid grid-cols-2 gap-2">
      <button
        type="button"
        onclick={() => (type = 'OWNER_CONSUMPTION')}
        class="min-h-[48px] px-3 py-2.5 rounded-xl text-left ds-ease {type === 'OWNER_CONSUMPTION'
          ? 'ds-accent-border ds-accent-soft ds-ink'
          : 'ds-border ds-surface ds-ink-2 ds-nav-hover'}"
      >
        <div class="text-xs font-semibold flex items-center gap-1.5">
          <Icon name="cookie" class="w-4 h-4 ds-accent-text" />
          <span>Ngemil Sendiri</span>
        </div>
        <div class="text-xs opacity-75 mt-0.5">Prive pribadi owner</div>
      </button>

      <button
        type="button"
        onclick={() => (type = 'WASTE_DAMAGE')}
        class="min-h-[48px] px-3 py-2.5 rounded-xl text-left ds-ease {type === 'WASTE_DAMAGE'
          ? 'ds-danger-border ds-danger-soft ds-ink'
          : 'ds-border ds-surface ds-ink-2 ds-nav-hover'}"
      >
        <div class="text-xs font-semibold flex items-center gap-1.5">
          <Icon name="alert" class="w-4 h-4 ds-danger-text" />
          <span>Rusak / Bocor</span>
        </div>
        <div class="text-xs opacity-75 mt-0.5">Kemasan sobek / basi</div>
      </button>
    </div>

    <div>
      <p class="text-xs font-medium ds-ink-2 mb-2">Pilih varian</p>
      <div class="grid grid-cols-2 gap-2">
        {#each variants as v (v.id)}
          {@const disabled = v.current_stock <= 0}
          {@const active = variantId === v.id}
          {@const sw = getFlavorArt(v.product_name, v.category).bandTop}
          <button
            type="button"
            {disabled}
            onclick={() => { variantId = v.id; qty = Math.min(qty, Math.max(1, v.current_stock)); }}
            class="p-2.5 rounded-xl text-left ds-ease {disabled
              ? 'opacity-40 ds-muted-bg ds-border cursor-not-allowed'
              : active
              ? 'ds-selected-outline'
              : 'ds-border ds-surface ds-nav-hover'}"
          >
            <div class="flex items-center justify-between gap-1.5">
              <span class="flex items-center gap-1.5 text-xs font-semibold ds-ink truncate">
                <span class="w-2 h-2 rounded-full shrink-0" style="background:{sw}"></span>
                <span class="truncate">{v.product_name}</span>
              </span>
              <span class="text-xs tabular-nums ds-ink-2 shrink-0">{v.current_stock}</span>
            </div>
            <div class="text-xs ds-ink-2 mt-0.5">{v.label} · HPP {rp(v.hpp_avg)}</div>
          </button>
        {/each}
      </div>
    </div>

    <div class="flex items-center justify-between gap-3 py-3 ds-border-y">
      <div>
        <div class="text-xs font-semibold ds-ink">Jumlah (Pack)</div>
        <div class="text-xs ds-ink-2 tabular-nums">Nilai HPP: <strong class="ds-ink">{rp(estCost)}</strong></div>
      </div>
      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => (qty = Math.max(1, qty - 1))}
          aria-label="Kurangi"
          class="w-11 h-11 rounded-lg ds-border ds-surface ds-ink flex items-center justify-center ds-nav-hover"
        >
          <Icon name="minus" />
        </button>
        <span class="w-8 text-center text-sm font-semibold tabular-nums ds-ink">{qty}</span>
        <button
          type="button"
          onclick={() => { if (selected && qty < selected.current_stock) qty += 1; }}
          aria-label="Tambah"
          class="w-11 h-11 rounded-lg ds-btn-chip flex items-center justify-center ds-ease"
        >
          <Icon name="plus" />
        </button>
      </div>
    </div>

    <input
      type="text"
      bind:value={notes}
      placeholder="Catatan opsional (mis. ngemil lembur)"
      class="w-full px-3.5 py-2.5 text-xs rounded-lg ds-input"
    />

    <button
      type="button"
      disabled={submitting || !selected || selected.current_stock < qty}
      onclick={submit}
      class="w-full min-h-[48px] rounded-xl text-xs font-semibold ds-ease {selected && selected.current_stock >= qty && !submitting
        ? 'ds-btn-accent'
        : 'ds-btn-disabled'}"
    >
      {submitting ? 'Menyimpan...' : `Simpan (${qty} Pack · ${rp(estCost)})`}
    </button>
  </div>
</div>
