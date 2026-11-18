<script>
  import { onMount } from 'svelte';
  import { login, authError } from '../auth.js';

  let pin = '';
  let isLoading = false;
  let errorMsg = '';
  let inputElement;

  $: errorMsg = $authError || '';

  onMount(() => {
    if (inputElement) inputElement.focus();

    const handleKeyDown = (e) => {
      if (isLoading) return;
      if (e.key >= '0' && e.key <= '9') {
        if (pin.length < 6) {
          pin += e.key;
          errorMsg = '';
          if (pin.length === 6) {
            submitLogin();
          }
        }
      } else if (e.key === 'Backspace') {
        pin = pin.slice(0, -1);
      } else if (e.key === 'Enter') {
        submitLogin();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  });

  function addDigit(digit) {
    if (isLoading) return;
    if (pin.length < 6) {
      pin += digit;
      errorMsg = '';
      if (pin.length === 6) {
        submitLogin();
      }
    }
  }

  function clearPin() {
    pin = '';
    errorMsg = '';
  }

  function backspacePin() {
    pin = pin.slice(0, -1);
    errorMsg = '';
  }

  async function submitLogin() {
    if (!pin || pin.length !== 6) {
      errorMsg = 'Masukkan 6 digit PIN toko';
      return;
    }

    isLoading = true;
    errorMsg = '';
    const res = await login(pin);
    isLoading = false;

    if (!res.success) {
      pin = '';
    }
  }
</script>

<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/90 backdrop-blur-md p-4 selection:bg-amber-500 selection:text-white">
  <div class="bg-white rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm overflow-hidden flex flex-col p-6 sm:p-8 animate-in fade-in zoom-in-95 duration-200">
    
    <!-- Header Brand & Lock Status -->
    <div class="flex flex-col items-center text-center mb-6">
      <div class="w-16 h-16 rounded-2xl bg-gradient-to-tr from-amber-600 to-amber-400 text-white flex items-center justify-center text-3xl shadow-md mb-3">
        🍪
      </div>
      <h1 class="text-xl font-black text-slate-900 tracking-tight">Dunia Snack ERP</h1>
      <p class="text-xs text-slate-500 mt-1">Masukkan 6 digit PIN akses kasir & toko</p>
    </div>

    <!-- PIN Visual Dots / Input -->
    <div class="mb-6 flex flex-col items-center">
      <div class="flex items-center justify-center gap-3.5 h-12 w-full px-4 rounded-2xl bg-slate-50 border border-slate-200">
        {#each Array(6) as _, i}
          <div class="w-3.5 h-3.5 rounded-full transition-all duration-150 {i < pin.length ? 'bg-amber-600 scale-125 shadow-xs' : 'bg-slate-300'}"></div>
        {/each}
      </div>

      {#if errorMsg}
        <div class="mt-2.5 px-3 py-1.5 rounded-xl bg-rose-50 border border-rose-200/80 text-rose-700 text-xs font-semibold text-center w-full animate-shake">
          {errorMsg}
        </div>
      {/if}
    </div>

    <!-- Virtual Numpad (Touch / Mobile Friendly) -->
    <div class="grid grid-cols-3 gap-2.5 mb-6">
      {#each [1, 2, 3, 4, 5, 6, 7, 8, 9] as num}
        <button
          type="button"
          on:click={() => addDigit(String(num))}
          disabled={isLoading}
          class="h-14 rounded-2xl bg-slate-100 hover:bg-slate-200 active:bg-slate-300 text-slate-800 text-xl font-bold transition-all flex items-center justify-center active:scale-95 shadow-xs disabled:opacity-50"
        >
          {num}
        </button>
      {/each}

      <button
        type="button"
        on:click={clearPin}
        disabled={isLoading || pin.length === 0}
        class="h-14 rounded-2xl bg-slate-100 hover:bg-slate-200 active:bg-slate-300 text-slate-600 text-sm font-bold transition-all flex items-center justify-center active:scale-95 disabled:opacity-40"
      >
        C
      </button>

      <button
        type="button"
        on:click={() => addDigit('0')}
        disabled={isLoading}
        class="h-14 rounded-2xl bg-slate-100 hover:bg-slate-200 active:bg-slate-300 text-slate-800 text-xl font-bold transition-all flex items-center justify-center active:scale-95 shadow-xs disabled:opacity-50"
      >
        0
      </button>

      <button
        type="button"
        on:click={backspacePin}
        disabled={isLoading || pin.length === 0}
        class="h-14 rounded-2xl bg-slate-100 hover:bg-slate-200 active:bg-slate-300 text-slate-600 text-lg font-bold transition-all flex items-center justify-center active:scale-95 disabled:opacity-40"
      >
        ⌫
      </button>
    </div>

    <!-- Unlock Button -->
    <button
      type="button"
      on:click={submitLogin}
      disabled={isLoading || pin.length < 6}
      class="w-full py-3.5 px-4 rounded-2xl bg-gradient-to-r from-amber-600 to-amber-700 hover:from-amber-700 hover:to-amber-800 text-white font-extrabold text-sm tracking-wide shadow-md transition-all active:scale-[0.98] disabled:opacity-50 flex items-center justify-center gap-2"
    >
      {#if isLoading}
        <span class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        <span>Memverifikasi PIN...</span>
      {:else}
        <span>🔓</span>
        <span>Buka Akses Sistem</span>
      {/if}
    </button>

    <div class="mt-4 text-center">
      <span class="text-[11px] text-slate-400">Default PIN: 123456 (Dapat diubah di konfigurasi .env)</span>
    </div>

  </div>
</div>
