<script>
  import { onMount } from 'svelte';
  import { getDashboardSummary, getBestSellers, getLowStockAlerts, getSales } from '../api.js';
  import { formatRupiah } from '../utils.js';

  export let onNavigate = (tab) => {};

  let timeFilter = 'today'; // 'today' | '7days' | 'month' | 'all'
  let summary = null;
  let bestSellers = [];
  let lowStockItems = [];
  let recentSales = [];
  let loading = true;
  let error = null;

  onMount(async () => {
    await fetchDashboardData();
  });

  function getDateRange() {
    const now = new Date();
    let from = null;
    let to = null;

    if (timeFilter === 'today') {
      from = now.toISOString().split('T')[0];
      to = from;
    } else if (timeFilter === '7days') {
      const past7 = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
      from = past7.toISOString().split('T')[0];
      to = now.toISOString().split('T')[0];
    } else if (timeFilter === 'month') {
      from = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-01`;
      to = now.toISOString().split('T')[0];
    }
    return { from, to };
  }

  async function fetchDashboardData() {
    loading = true;
    error = null;
    try {
      const { from, to } = getDateRange();
      const [sumData, bestData, lowData, salesData] = await Promise.all([
        getDashboardSummary(from, to),
        getBestSellers(from, to, 5),
        getLowStockAlerts(),
        getSales(1, 5, from, to).catch(() => ({ items: [] }))
      ]);

      summary = sumData;
      bestSellers = bestData || [];
      lowStockItems = lowData || [];
      recentSales = salesData?.items || [];
    } catch (err) {
      error = err.message || 'Gagal memuat ringkasan dashboard';
    } finally {
      loading = false;
    }
  }

  function getGreeting() {
    const hour = new Date().getHours();
    if (hour < 11) return 'Selamat Pagi';
    if (hour < 15) return 'Selamat Siang';
    if (hour < 18) return 'Selamat Sore';
    return 'Selamat Malam';
  }

  function handleFilterChange(filter) {
    timeFilter = filter;
    fetchDashboardData();
  }

  function formatTimeAgo(isoString) {
    if (!isoString) return 'Baru saja';
    try {
      const diffMin = Math.round((new Date() - new Date(isoString)) / 60000);
      if (diffMin < 1) return 'Baru saja';
      if (diffMin < 60) return `${diffMin} menit lalu`;
      const diffHour = Math.floor(diffMin / 60);
      return `${diffHour} jam lalu`;
    } catch {
      return 'Hari ini';
    }
  }
</script>

<div class="space-y-6">
  <!-- Top Greeting & Live Sync Header -->
  <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4 bg-surface-container-lowest p-5 rounded-xl border border-outline-variant/40 shadow-sm">
    <div>
      <div class="flex items-center gap-2">
        <h2 class="text-xl sm:text-2xl font-bold text-on-surface tracking-tight">{getGreeting()}, Zayyan!</h2>
        <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-bg text-emerald-success border border-emerald-200">
          <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
          Live Sync
        </span>
      </div>
      <p class="text-xs text-stone-500 mt-1">Toko offline & rak kejujuran meja kantor berjalan lancar</p>
    </div>

    <!-- Date Range Filter Pills -->
    <div class="flex items-center gap-1 bg-surface-container-low p-1 rounded-xl text-xs font-medium self-start md:self-auto border border-outline-variant/30">
      <button 
        type="button"
        on:click={() => handleFilterChange('today')}
        class="px-3.5 py-1.5 rounded-lg transition-all text-center {timeFilter === 'today' ? 'bg-surface-container-lowest text-on-surface font-bold shadow-xs' : 'text-stone-500 hover:text-on-surface'}"
      >
        Hari Ini
      </button>
      <button 
        type="button"
        on:click={() => handleFilterChange('7days')}
        class="px-3.5 py-1.5 rounded-lg transition-all text-center {timeFilter === '7days' ? 'bg-surface-container-lowest text-on-surface font-bold shadow-xs' : 'text-stone-500 hover:text-on-surface'}"
      >
        7 Hari
      </button>
      <button 
        type="button"
        on:click={() => handleFilterChange('month')}
        class="px-3.5 py-1.5 rounded-lg transition-all text-center {timeFilter === 'month' ? 'bg-surface-container-lowest text-on-surface font-bold shadow-xs' : 'text-stone-500 hover:text-on-surface'}"
      >
        Bulan Ini
      </button>
      <button 
        type="button"
        on:click={() => handleFilterChange('all')}
        class="px-3.5 py-1.5 rounded-lg transition-all text-center {timeFilter === 'all' ? 'bg-surface-container-lowest text-on-surface font-bold shadow-xs' : 'text-stone-500 hover:text-on-surface'}"
      >
        Semua
      </button>
    </div>
  </div>

  {#if loading}
    <div class="py-24 text-center text-stone-400 text-sm bg-surface-container-lowest rounded-xl border border-outline-variant/40 shadow-sm">
      <div class="w-8 h-8 border-3 border-amber-brand border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
      Menghitung metrik performa toko dan laba riil...
    </div>
  {:else if error}
    <div class="p-5 bg-rose-50 border border-rose-200 rounded-xl text-rose-700 text-sm flex items-center justify-between">
      <span>{error}</span>
      <button on:click={fetchDashboardData} class="font-bold underline ml-3">Coba Lagi</button>
    </div>
  {:else if summary}
    <!-- Top 4 Clean KPI Summary Cards Grid (Stitch v3 Blueprint) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <!-- 1. Penjualan Hari Ini (Omset) -->
      <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-5 shadow-sm hover:shadow-md transition-shadow flex flex-col justify-between">
        <div>
          <div class="flex items-center justify-between text-stone-500 mb-2">
            <span class="text-xs font-semibold uppercase tracking-wider text-stone-500">
              {timeFilter === 'today' ? 'Penjualan Hari Ini' : 'Total Penjualan'}
            </span>
            <div class="w-8 h-8 rounded-lg bg-amber-50 flex items-center justify-center text-amber-brand">
              <span class="material-symbols-outlined text-lg">receipt_long</span>
            </div>
          </div>
          <div class="text-2xl lg:text-3xl font-bold text-on-surface tracking-tight">
            {formatRupiah(summary.revenue)}
          </div>
        </div>
        <div class="mt-3 pt-3 border-t border-outline-variant/20 flex items-center justify-between">
          <span class="inline-flex items-center gap-1 text-xs font-semibold text-emerald-700 bg-emerald-50 px-2 py-0.5 rounded">
            <span class="material-symbols-outlined text-xs font-bold">trending_up</span>
            HPP Modal: {formatRupiah(summary.cogs)}
          </span>
        </div>
      </div>

      <!-- 2. Laba Bersih Riil -->
      <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-5 shadow-sm hover:shadow-md transition-shadow flex flex-col justify-between">
        <div>
          <div class="flex items-center justify-between text-stone-500 mb-2">
            <span class="text-xs font-semibold uppercase tracking-wider text-stone-500">Laba Bersih Riil</span>
            <div class="w-8 h-8 rounded-lg bg-emerald-50 flex items-center justify-center text-emerald-600">
              <span class="material-symbols-outlined text-lg">account_balance_wallet</span>
            </div>
          </div>
          <div class="text-2xl lg:text-3xl font-bold text-emerald-700 tracking-tight">
            {formatRupiah(summary.net_profit)}
          </div>
        </div>
        <div class="mt-3 pt-3 border-t border-outline-variant/20">
          <span class="text-xs text-stone-500">setelah susut &amp; prive modal</span>
        </div>
      </div>

      <!-- 3. Margin Bersih -->
      <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-5 shadow-sm hover:shadow-md transition-shadow flex flex-col justify-between">
        <div>
          <div class="flex items-center justify-between text-stone-500 mb-2">
            <span class="text-xs font-semibold uppercase tracking-wider text-stone-500">Margin Bersih</span>
            <div class="w-8 h-8 rounded-lg bg-amber-50 flex items-center justify-center text-amber-brand">
              <span class="material-symbols-outlined text-lg">pie_chart</span>
            </div>
          </div>
          <div class="text-2xl lg:text-3xl font-bold text-on-surface tracking-tight">
            {summary.gross_margin_percent}%
          </div>
        </div>
        <div class="mt-3 pt-3 border-t border-outline-variant/20 flex items-center justify-between">
          <span class="text-xs text-stone-500">Target sehat: &gt;35%</span>
          <span class="inline-flex items-center text-xs font-bold text-emerald-700 bg-emerald-50 px-2 py-0.5 rounded">
            Aman
          </span>
        </div>
      </div>

      <!-- 4. Perlu Repack Segera -->
      <div 
        role="button"
        tabindex="0"
        on:click={() => onNavigate('repack')}
        on:keydown={(e) => { if (e.key === 'Enter') onNavigate('repack'); }}
        class="bg-surface-container-lowest border {lowStockItems.length > 0 ? 'border-amber-brand/60 bg-amber-50/30' : 'border-outline-variant/40'} rounded-xl p-5 shadow-sm hover:shadow-md cursor-pointer transition-all flex flex-col justify-between"
      >
        <div>
          <div class="flex items-center justify-between text-stone-500 mb-2">
            <span class="text-xs font-semibold uppercase tracking-wider {lowStockItems.length > 0 ? 'text-amber-900' : 'text-stone-500'}">Perlu Repack Segera</span>
            <div class="w-8 h-8 rounded-lg {lowStockItems.length > 0 ? 'bg-amber-100 text-amber-brand' : 'bg-surface-container-low text-stone-500'} flex items-center justify-center">
              <span class="material-symbols-outlined text-lg">notification_important</span>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <div class="text-2xl lg:text-3xl font-bold {lowStockItems.length > 0 ? 'text-amber-900' : 'text-on-surface'} tracking-tight">
              {lowStockItems.length > 0 ? `${lowStockItems.length} Varian` : 'Stok Aman'}
            </div>
            {#if lowStockItems.length > 0}
              <span class="inline-flex items-center text-[11px] font-bold text-amber-900 bg-amber-100 px-2 py-0.5 rounded">
                Pouch Kritis
              </span>
            {/if}
          </div>
        </div>
        <div class="mt-3 pt-3 border-t border-outline-variant/20 flex items-center justify-between">
          <span class="text-xs text-stone-600 truncate font-medium">
            {lowStockItems.length > 0 
              ? lowStockItems.map(i => i.product_name).slice(0, 2).join(' & ') 
              : 'Semua varian meja tercukupi'}
          </span>
        </div>
      </div>
    </div>

    <!-- Main Workspace (60/40 Split: 7 cols vs 5 cols) -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Left Column (7 cols): Leaderboard & Non-Sale Breakdown -->
      <div class="lg:col-span-7 space-y-6">
        <!-- Snack Terlaris Minggu Ini (Clean Tabular Ranking, NO MISLEADING PROGRESS BARS) -->
        <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-6 shadow-sm space-y-4">
          <div class="flex items-center justify-between border-b border-outline-variant/20 pb-3">
            <div>
              <h3 class="text-base font-bold text-on-surface">Snack Terlaris Minggu Ini</h3>
              <p class="text-xs text-stone-500 mt-0.5">Performa penjualan standing pouch di toko & rak kejujuran mitra</p>
            </div>
            <span class="text-xs font-bold text-amber-brand bg-amber-50 px-2.5 py-1 rounded-full border border-amber-200/60">
              Paling Laris
            </span>
          </div>

          {#if bestSellers.length === 0}
            <div class="text-xs text-stone-400 py-10 text-center bg-surface-container-low/40 rounded-xl border border-dashed border-outline-variant/40">
              Belum ada data penjualan pada rentang tanggal ini.
            </div>
          {:else}
            <!-- Clean Tabular Ranking List (No Progress Bars) -->
            <div class="space-y-2.5">
              {#each bestSellers as item, idx}
                <div class="p-3.5 rounded-xl bg-surface-container-low/60 hover:bg-surface-container-low transition-all border border-outline-variant/30 flex items-center justify-between gap-3">
                  <!-- Rank & Name -->
                  <div class="flex items-center gap-3 min-w-0">
                    <span class="w-7 h-7 rounded-full {idx === 0 ? 'bg-amber-brand text-white shadow-xs' : 'bg-stone-200 text-stone-700'} font-bold text-xs flex items-center justify-center shrink-0">
                      {idx + 1}
                    </span>
                    <div class="min-w-0">
                      <div class="font-bold text-sm text-on-surface truncate">
                        {item.product_name} {item.variant_label ? `(${item.variant_label})` : ''}
                      </div>
                      <div class="text-xs text-stone-500 mt-0.5">
                        {item.units_sold} pouch terjual
                      </div>
                    </div>
                  </div>

                  <!-- Stock Status, Margin & Revenue -->
                  <div class="flex items-center gap-2.5 shrink-0">
                    {#if item.current_stock !== undefined}
                      <span class="hidden sm:inline-block text-xs font-semibold {item.current_stock <= 15 ? 'text-amber-900 bg-amber-100/80 border border-amber-200' : 'text-stone-600 bg-stone-100 border border-stone-200'} px-2.5 py-0.5 rounded-full">
                        Sisa {item.current_stock} pouch
                      </span>
                    {/if}
                    <span class="text-xs font-bold text-stone-700 bg-white border border-outline-variant/30 px-2 py-0.5 rounded shadow-2xs">
                      Margin {item.margin_percent}%
                    </span>
                    <div class="text-right min-w-[95px]">
                      <span class="font-bold text-sm text-on-surface font-mono">
                        {formatRupiah(item.total_revenue)}
                      </span>
                    </div>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </div>

        <!-- Wholesale Price Intelligence Banner Alert -->
        <div class="bg-surface-container-low border border-outline-variant/40 rounded-xl p-4 shadow-sm flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div class="flex items-start gap-3">
            <div class="w-9 h-9 rounded-xl bg-amber-100 text-amber-brand flex items-center justify-center shrink-0 mt-0.5 text-lg">
              <span class="material-symbols-outlined text-xl">storefront</span>
            </div>
            <div>
              <h4 class="text-xs font-bold text-on-surface uppercase tracking-wide">Tingkat Grosir & Bal-Balan</h4>
              <p class="text-xs text-stone-500 mt-0.5">
                Pantau harga kulakan bal mentah untuk menjaga HPP standing pouch tetap kompetitif.
              </p>
            </div>
          </div>
          <button 
            type="button"
            on:click={() => onNavigate('catalog')}
            class="px-3.5 py-2 bg-amber-brand hover:bg-amber-600 active:scale-95 text-white rounded-lg text-xs font-bold transition-all shadow-sm shrink-0 self-start sm:self-auto"
          >
            Cek Katalog Bahan →
          </button>
        </div>

        <!-- Rincian Biaya Non-Jual & Prive Card -->
        <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-6 shadow-sm space-y-4">
          <div class="flex items-center justify-between border-b border-outline-variant/20 pb-3">
            <div>
              <h4 class="text-sm font-bold text-on-surface uppercase tracking-wider">Rincian Biaya Non-Jual & Prive</h4>
              <p class="text-xs text-stone-500">Klasifikasi kerugian non-jual yang dikurangkan dari laba kotor</p>
            </div>
            <span class="text-xs font-bold font-mono text-rose-700 bg-rose-50 px-2.5 py-1 rounded-full border border-rose-200">
              Total: -{formatRupiah(summary.loss_breakdown.total_loss_cost)}
            </span>
          </div>

          <div class="space-y-2.5">
            <!-- Prive Varian Meja -->
            <div class="p-3 rounded-xl bg-surface-container-low/60 border border-outline-variant/30 flex items-center justify-between">
              <div class="flex items-center gap-3">
                <span class="w-8 h-8 rounded-lg bg-amber-100 text-amber-brand flex items-center justify-center">
                  <span class="material-symbols-outlined text-base">cookie</span>
                </span>
                <div>
                  <h5 class="text-xs font-bold text-on-surface">Ngemil Varian di Meja (Prive)</h5>
                  <p class="text-[11px] text-stone-500">Snack kemasan yang dikonsumsi sendiri oleh owner</p>
                </div>
              </div>
              <span class="text-xs font-bold font-mono text-on-surface">
                {formatRupiah(summary.loss_breakdown.owner_variant_prive_cost)}
              </span>
            </div>

            <!-- Icip Karung saat Repack -->
            <div class="p-3 rounded-xl bg-surface-container-low/60 border border-outline-variant/30 flex items-center justify-between">
              <div class="flex items-center gap-3">
                <span class="w-8 h-8 rounded-lg bg-amber-50 text-amber-brand flex items-center justify-center">
                  <span class="material-symbols-outlined text-base">soup_kitchen</span>
                </span>
                <div>
                  <h5 class="text-xs font-bold text-on-surface">Icip Karung saat Repack (Prive QC)</h5>
                  <p class="text-[11px] text-stone-500">Quality control saat menimbang dari karung mentah</p>
                </div>
              </div>
              <span class="text-xs font-bold font-mono text-on-surface">
                {formatRupiah(summary.loss_breakdown.owner_tasting_bulk_cost)}
              </span>
            </div>

            <!-- Kemasan Rusak / Bocor -->
            <div class="p-3 rounded-xl bg-surface-container-low/60 border border-outline-variant/30 flex items-center justify-between">
              <div class="flex items-center gap-3">
                <span class="w-8 h-8 rounded-lg bg-stone-100 text-stone-600 flex items-center justify-center">
                  <span class="material-symbols-outlined text-base">broken_image</span>
                </span>
                <div>
                  <h5 class="text-xs font-bold text-on-surface">Kemasan Rusak / Bocor</h5>
                  <p class="text-[11px] text-stone-500">Bungkus bocor, basi, atau kemasan rusak di rak meja</p>
                </div>
              </div>
              <span class="text-xs font-bold font-mono text-on-surface">
                {formatRupiah(summary.loss_breakdown.waste_damage_cost)}
              </span>
            </div>

            <!-- Selisih Meja Kejujuran (Shrinkage) -->
            <div class="p-3 rounded-xl bg-rose-50/60 border border-rose-200/80 flex items-center justify-between">
              <div class="flex items-center gap-3">
                <span class="w-8 h-8 rounded-lg bg-rose-100 text-rose-900 flex items-center justify-center">
                  <span class="material-symbols-outlined text-base">search_check</span>
                </span>
                <div>
                  <h5 class="text-xs font-bold text-rose-950">Selisih Meja Kejujuran (Shrinkage)</h5>
                  <p class="text-[11px] text-rose-800/80">Barang hilang saat ditinggal di meja (hasil audit opname)</p>
                </div>
              </div>
              <span class="text-xs font-bold font-mono text-rose-700">
                {formatRupiah(summary.loss_breakdown.opname_shrinkage_cost)}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Column (5 cols): Quick Actions & Transaction Activity Feed -->
      <div class="lg:col-span-5 space-y-6">
        <!-- Aksi Cepat Kasir & Toko Card -->
        <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-6 shadow-sm space-y-4">
          <div>
            <h3 class="text-base font-bold text-on-surface">Aksi Cepat Kasir & Toko</h3>
            <p class="text-xs text-stone-500">Operasional harian toko & rak kejujuran</p>
          </div>

          <div class="space-y-3">
            <!-- 1. Buka Kasir POS (Amber Prominent CTA) -->
            <button 
              type="button"
              on:click={() => onNavigate('pos')}
              class="w-full p-4 rounded-xl bg-amber-brand hover:bg-amber-600 active:scale-[0.98] transition-all text-white flex items-center justify-between gap-3 shadow-sm shadow-amber-600/20 group text-left"
            >
              <div class="flex items-center gap-3.5">
                <div class="w-10 h-10 rounded-lg bg-white/20 flex items-center justify-center text-xl shrink-0">
                  <span class="material-symbols-outlined text-2xl">point_of_sale</span>
                </div>
                <div>
                  <div class="font-bold text-sm">Buka Kasir POS</div>
                  <div class="text-xs text-amber-100 mt-0.5">Mode sentuh cepat toko offline & warung</div>
                </div>
              </div>
              <span class="text-lg group-hover:translate-x-1 transition-transform font-bold">→</span>
            </button>

            <!-- 2. Input Repacking Baru -->
            <button 
              type="button"
              on:click={() => onNavigate('repack')}
              class="w-full p-4 rounded-xl bg-surface-container-low/60 hover:bg-surface-container-low border border-outline-variant/30 active:scale-[0.98] transition-all flex items-center justify-between gap-3 text-left group"
            >
              <div class="flex items-center gap-3.5">
                <div class="w-10 h-10 rounded-lg bg-amber-100 text-amber-brand flex items-center justify-center shrink-0">
                  <span class="material-symbols-outlined text-2xl">package_2</span>
                </div>
                <div>
                  <div class="font-bold text-sm text-on-surface">Input Repacking Baru</div>
                  <div class="text-xs text-stone-500 mt-0.5">Catat penimbangan bal-balan ke standing pouch</div>
                </div>
              </div>
              <span class="text-stone-400 group-hover:translate-x-1 transition-transform font-bold">→</span>
            </button>

            <!-- 3. Catat Ngemil Sendiri / Prive -->
            <button 
              type="button"
              on:click={() => onNavigate('audit')}
              class="w-full p-4 rounded-xl bg-surface-container-low/60 hover:bg-surface-container-low border border-outline-variant/30 active:scale-[0.98] transition-all flex items-center justify-between gap-3 text-left group"
            >
              <div class="flex items-center gap-3.5">
                <div class="w-10 h-10 rounded-lg bg-surface-container text-amber-brand flex items-center justify-center shrink-0">
                  <span class="material-symbols-outlined text-2xl">cookie</span>
                </div>
                <div>
                  <div class="font-bold text-sm text-on-surface">Catat Ngemil Sendiri / Prive</div>
                  <div class="text-xs text-stone-500 mt-0.5">Rekap konsumsi internal tanpa merusak pembukuan</div>
                </div>
              </div>
              <span class="text-stone-400 group-hover:translate-x-1 transition-transform font-bold">→</span>
            </button>
          </div>
        </div>

        <!-- Aktivitas Transaksi & Kejujuran (Real-time Feed) -->
        <div class="bg-surface-container-lowest border border-outline-variant/40 rounded-xl p-6 shadow-sm space-y-4">
          <div class="flex items-center justify-between border-b border-outline-variant/20 pb-3">
            <div>
              <h3 class="text-base font-bold text-on-surface">Aktivitas Transaksi & Kejujuran</h3>
              <p class="text-xs text-stone-500">Pencatatan real-time kasir & mitra</p>
            </div>
            <span class="text-xs font-semibold text-stone-600 bg-surface-container-low px-2 py-0.5 rounded border border-outline-variant/30">
              Hari ini
            </span>
          </div>

          <div class="space-y-3">
            {#if recentSales.length > 0}
              {#each recentSales as sale}
                <div class="p-3 rounded-xl bg-surface-container-low/50 border border-outline-variant/30 flex items-start justify-between gap-3">
                  <div class="flex items-start gap-3">
                    <div class="w-8 h-8 rounded-lg {sale.payment_method === 'QRIS' ? 'bg-blue-50 text-blue-600' : 'bg-emerald-50 text-emerald-600'} flex items-center justify-center shrink-0 mt-0.5">
                      <span class="material-symbols-outlined text-base">{sale.payment_method === 'QRIS' ? 'qr_code_2' : 'payments'}</span>
                    </div>
                    <div>
                      <div class="flex items-center gap-1.5">
                        <span class="text-xs font-bold text-on-surface">
                          {sale.payment_method === 'QRIS' ? 'QRIS Pembayaran' : 'Kotak Kejujuran Tunai'}
                        </span>
                        <span class="text-[10px] font-bold {sale.payment_method === 'QRIS' ? 'text-blue-700 bg-blue-100' : 'text-emerald-800 bg-emerald-100'} px-1.5 py-0.2 rounded">
                          {sale.payment_method}
                        </span>
                      </div>
                      <div class="text-xs text-stone-500 mt-0.5">
                        {sale.items?.length ? `${sale.items.length} item snack` : 'Transaksi Meja'}
                      </div>
                      <div class="text-[11px] text-stone-400 mt-0.5">
                        {formatTimeAgo(sale.created_at)}
                      </div>
                    </div>
                  </div>
                  <div class="text-right shrink-0">
                    <div class="text-xs font-bold font-mono text-emerald-600">
                      +{formatRupiah(sale.total_amount)}
                    </div>
                  </div>
                </div>
              {/each}
            {:else}
              <div class="text-xs text-stone-400 py-6 text-center bg-surface-container-low/40 rounded-xl border border-dashed border-outline-variant/40">
                Belum ada transaksi terekam hari ini.
              </div>
            {/if}
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>
