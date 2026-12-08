<script>
  import { api } from '../api.js';
  import BrandMonogram from './BrandMonogram.svelte';
  import Icon from './Icon.svelte';

  let { onSuccess } = $props();

  let pin = $state('');
  let loading = $state(false);
  let errorMsg = $state('');

  function pressDigit(d) {
    if (loading || pin.length >= 6) return;
    errorMsg = '';
    pin += d;
    if (pin.length === 6) {
      submit();
    }
  }

  function backspace() {
    if (loading || pin.length === 0) return;
    errorMsg = '';
    pin = pin.slice(0, -1);
  }

  function clearPin() {
    if (loading) return;
    errorMsg = '';
    pin = '';
  }

  async function submit() {
    if (pin.length < 4 || loading) {
      errorMsg = 'Masukkan minimal 4 digit PIN';
      return;
    }
    loading = true;
    errorMsg = '';
    try {
      await api.login(pin);
      onSuccess?.();
    } catch (err) {
      errorMsg = err?.message || 'PIN salah';
      pin = '';
    } finally {
      loading = false;
    }
  }

  function handleKeydown(e) {
    if (/^[0-9]$/.test(e.key)) {
      pressDigit(e.key);
    } else if (e.key === 'Backspace') {
      backspace();
    } else if (e.key === 'Enter' && pin.length >= 4) {
      submit();
    } else if (e.key === 'Escape') {
      clearPin();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="ds-app min-h-screen ds-bg ds-ink flex items-center justify-center p-4">
  <div class="w-full max-w-sm ds-surface rounded-2xl ds-card p-6 space-y-6">
    <div class="flex flex-col items-center text-center space-y-2">
      <BrandMonogram class="w-10 h-10" />
      <div>
        <h1 class="text-lg font-semibold ds-ink">Dunia Snack</h1>
        <p class="text-xs ds-ink-2 mt-0.5">Masukkan PIN pemilik untuk membuka kasir & stok</p>
      </div>
    </div>

    <!-- 6-dot PIN display -->
    <div class="space-y-2">
      <div class="flex items-center justify-center gap-3 py-2" aria-label="Indikator PIN">
        {#each [0, 1, 2, 3, 4, 5] as idx}
          <span
            class="w-3.5 h-3.5 rounded-full ds-ease {idx < pin.length
              ? 'ds-btn-chip scale-110'
              : 'ds-muted-bg ds-border'}"
          ></span>
        {/each}
      </div>
      {#if errorMsg}
        <p class="text-xs text-center font-medium ds-danger-text">{errorMsg}</p>
      {:else}
        <p class="text-xs text-center ds-ink-3">Ketik di keyboard atau ketuk keypad di bawah</p>
      {/if}
    </div>

    <!-- Tactile Keypad -->
    <div class="grid grid-cols-3 gap-2.5">
      {#each ['1', '2', '3', '4', '5', '6', '7', '8', '9'] as digit}
        <button
          type="button"
          disabled={loading}
          onclick={() => pressDigit(digit)}
          class="min-h-[52px] rounded-xl ds-subtle ds-border text-base font-semibold tabular-nums ds-ink ds-nav-hover ds-ease"
        >
          {digit}
        </button>
      {/each}

      <button
        type="button"
        disabled={loading}
        onclick={clearPin}
        class="min-h-[52px] rounded-xl ds-surface ds-border text-xs font-medium ds-ink-2 ds-nav-hover ds-ease"
      >
        Hapus
      </button>

      <button
        type="button"
        disabled={loading}
        onclick={() => pressDigit('0')}
        class="min-h-[52px] rounded-xl ds-subtle ds-border text-base font-semibold tabular-nums ds-ink ds-nav-hover ds-ease"
      >
        0
      </button>

      <button
        type="button"
        disabled={loading}
        onclick={backspace}
        aria-label="Hapus 1 digit"
        class="min-h-[52px] rounded-xl ds-surface ds-border text-xs font-medium ds-ink-2 ds-nav-hover ds-ease flex items-center justify-center"
      >
        <Icon name="minus" class="w-4 h-4" />
      </button>
    </div>

    <button
      type="button"
      disabled={loading || pin.length < 4}
      onclick={submit}
      class="w-full min-h-[48px] rounded-xl text-xs font-semibold ds-ease {pin.length >= 4 && !loading
        ? 'ds-btn-accent'
        : 'ds-btn-disabled'}"
    >
      {loading ? 'Memeriksa PIN...' : 'Masuk Kasir'}
    </button>
  </div>
</div>
