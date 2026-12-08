<script>
  import { api } from '../api.js';
  import { rp } from '../format.js';
  import { showToast } from '../stores/toast.svelte.js';
  import Icon from './Icon.svelte';

  let { sale, onClose, onVoided } = $props();

  let reason = $state('Salah input kasir');
  let submitting = $state(false);

  let totalPacks = $derived((sale?.items || []).reduce((s, it) => s + it.quantity, 0));

  async function confirmVoid() {
    if (!sale || submitting) return;
    submitting = true;
    try {
      await api.voidSale(sale.id, reason.trim() || 'Dibatalkan owner');
      showToast('Transaksi di-void', `Stok ${totalPacks} pack dikembalikan ke rak.`);
      await onVoided?.();
      onClose?.();
    } catch (err) {
      showToast('Gagal void transaksi', err?.message || 'Coba ulangi.', 'error');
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
  <div class="ds-surface ds-ink ds-border w-full max-w-md rounded-t-2xl sm:rounded-2xl shadow-2xl p-6 space-y-4">
    <div class="flex items-start justify-between gap-4 ds-border-b pb-3.5">
      <div>
        <h3 class="text-base font-semibold ds-ink">Batalkan Transaksi</h3>
        <p class="text-xs ds-ink-2 mt-1">Stok {totalPacks} pack senilai {rp(sale?.total_amount)} dikembalikan ke rak.</p>
      </div>
      <button type="button" onclick={onClose} aria-label="Tutup" class="p-1.5 rounded-lg ds-ink-2 ds-nav-hover">
        <Icon name="x" class="w-5 h-5" />
      </button>
    </div>

    <div>
      <label for="void-reason-input" class="block text-xs font-medium ds-ink mb-1.5">Alasan pembatalan</label>
      <input
        id="void-reason-input"
        type="text"
        bind:value={reason}
        class="w-full px-3.5 py-2.5 text-sm rounded-lg ds-input"
      />
    </div>

    <div class="flex gap-2.5 pt-1">
      <button
        type="button"
        onclick={onClose}
        class="flex-1 min-h-[44px] rounded-lg ds-border ds-surface ds-ink text-xs font-semibold ds-nav-hover"
      >
        Batal
      </button>
      <button
        type="button"
        disabled={submitting}
        onclick={confirmVoid}
        class="flex-1 min-h-[44px] rounded-lg ds-btn-danger text-xs font-semibold ds-ease"
      >
        {submitting ? 'Memproses...' : 'Void & Kembalikan Stok'}
      </button>
    </div>
  </div>
</div>
