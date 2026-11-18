<script>
  export let onPriveClick = () => {};
</script>

<header class="sticky top-0 z-30 bg-surface-container-lowest/90 backdrop-blur-md border-b border-outline-variant/30 px-4 py-3 flex items-center justify-between pt-safe">
  <div class="flex items-center gap-2">
    <div class="w-8 h-8 rounded-xl bg-amber-brand text-white font-bold flex items-center justify-center text-sm shadow-sm">
      <span class="material-symbols-outlined text-lg">storefront</span>
    </div>
    <div>
      <h1 class="text-base font-extrabold text-on-surface tracking-tight leading-none">Dunia Snack</h1>
      <span class="text-[10px] font-semibold text-amber-brand">Executive Portal</span>
    </div>
  </div>

  <button 
    on:click={onPriveClick}
    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-surface-container-low hover:bg-amber-100 text-on-surface border border-outline-variant/40 text-xs font-bold active:scale-95 transition-all"
  >
    <span class="material-symbols-outlined text-sm text-amber-brand">cookie</span>
    <span>Ngemil (Prive)</span>
  </button>
</header>
