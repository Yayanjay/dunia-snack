<script>
  export let currentTab = 'pos';
  export let onTabChange = (tab) => {};
  export let onPriveClick = () => {};
  export let isOnline = true;

  const tabs = [
    { 
      id: 'dashboard', 
      label: 'Laporan & Laba', 
      desc: 'Ringkasan finansial & omzet',
      icon: 'query_stats'
    },
    { 
      id: 'pos', 
      label: 'Kasir Penjualan', 
      desc: 'POS cepat & rekonsiliasi meja',
      icon: 'point_of_sale'
    },
    { 
      id: 'repack', 
      label: 'Sesi Repacking', 
      desc: 'Hitung HPP & serap waste',
      icon: 'package_2'
    },
    { 
      id: 'audit', 
      label: 'Inventaris & Opname', 
      desc: 'Audit fisik & cek shrinkage',
      icon: 'inventory_2'
    },
    { 
      id: 'catalog', 
      label: 'Katalog & Resep', 
      desc: 'Snack, varian & bahan kemasan',
      icon: 'category'
    },
  ];
</script>

<aside class="flex flex-col h-full bg-surface-container-lowest border-r border-outline-variant/40 shadow-sm select-none">
  <!-- Brand Header -->
  <div class="p-6 border-b border-outline-variant/30 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-amber-brand text-white font-extrabold flex items-center justify-center text-xl shadow-sm">
        <span class="material-symbols-outlined text-2xl">storefront</span>
      </div>
      <div>
        <h2 class="text-base font-black text-on-surface tracking-tight leading-tight">Dunia Snack</h2>
        <div class="flex items-center gap-1.5 mt-0.5">
          <span class="w-2 h-2 rounded-full {isOnline ? 'bg-emerald-500 animate-pulse' : 'bg-rose-500'}"></span>
          <span class="text-[11px] font-semibold text-amber-brand tracking-wide">
            {isOnline ? 'Executive Portal' : 'Mode Offline'}
          </span>
        </div>
      </div>
    </div>
  </div>

  <!-- Navigation Links -->
  <nav class="flex-1 px-4 py-5 space-y-1.5 overflow-y-auto">
    <div class="text-[10px] font-extrabold text-stone-400 uppercase tracking-wider px-3 mb-2">
      Menu Utama
    </div>

    {#each tabs as tab}
      <button
        type="button"
        on:click={() => onTabChange(tab.id)}
        class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-left transition-all active:scale-98 {currentTab === tab.id ? 'bg-amber-50 text-amber-900 font-bold border-l-4 border-amber-brand shadow-xs' : 'text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface font-medium'}"
      >
        <div class="w-8 h-8 rounded-lg flex items-center justify-center {currentTab === tab.id ? 'text-amber-brand' : 'text-stone-500'}">
          <span class="material-symbols-outlined text-xl">{tab.icon}</span>
        </div>
        <div class="flex-1 min-w-0">
          <div class="text-xs leading-none">{tab.label}</div>
          <div class="text-[10px] text-stone-500 truncate mt-1">{tab.desc}</div>
        </div>
        {#if currentTab === tab.id}
          <span class="w-1.5 h-1.5 rounded-full bg-amber-brand"></span>
        {/if}
      </button>
    {/each}
  </nav>

  <!-- Quick Prive Shortcut & Footer Card -->
  <div class="p-4 border-t border-outline-variant/30 space-y-3">
    <button
      type="button"
      on:click={onPriveClick}
      class="w-full flex items-center justify-between p-3 rounded-xl bg-surface-container-low/80 border border-outline-variant/40 text-on-surface font-extrabold text-xs shadow-xs hover:border-amber-brand/50 hover:bg-surface-container-low active:scale-98 transition-all"
    >
      <div class="flex items-center gap-2">
        <span class="material-symbols-outlined text-amber-brand text-xl">cookie</span>
        <div class="text-left">
          <div class="leading-none">Ngemil (Prive)</div>
          <div class="text-[10px] font-normal text-stone-500 mt-0.5">Catat konsumsi owner di HPP</div>
        </div>
      </div>
      <span class="text-amber-brand font-bold">→</span>
    </button>

    <div class="p-2.5 bg-surface-container-low rounded-xl border border-outline-variant/30 text-stone-500 text-[11px] leading-tight flex items-center justify-between">
      <span class="font-bold text-on-surface">Dunia Snack ERP</span>
      <span class="text-[10px] text-amber-brand font-semibold">Desk Retail</span>
    </div>
  </div>
</aside>
