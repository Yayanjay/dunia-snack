<script>
  import { onMount } from 'svelte';
  import Header from './lib/components/Header.svelte';
  import Navbar from './lib/components/Navbar.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import CatalogView from './lib/components/CatalogView.svelte';
  import RepackView from './lib/components/RepackView.svelte';
  import PosView from './lib/components/PosView.svelte';
  import InventoryView from './lib/components/InventoryView.svelte';
  import DashboardView from './lib/components/DashboardView.svelte';
  import PinLockView from './lib/components/PinLockView.svelte';
  import { isAuthenticated, isCheckingAuth, checkAuth, logout } from './lib/auth.js';

  let currentTab = 'dashboard';
  let isOnline = navigator.onLine;

  const viewMetadata = {
    dashboard: { title: 'Laporan & Laba Usaha', subtitle: 'Ringkasan finansial, omzet penjualan, dan analisis kerugian' },
    pos: { title: 'Kasir & Point of Sale', subtitle: 'Pencatatan transaksi cepat (<5s) dan rekonsiliasi kejujuran meja' },
    repack: { title: 'Sesi Repacking & Hitung HPP', subtitle: 'Kalkulasi HPP otomatis, serap remah waste, dan potong stok kemasan' },
    audit: { title: 'Inventaris & Stock Opname', subtitle: 'Hitung fisik meja, catat snack owner (prive), dan selisih kehilangan' },
    catalog: { title: 'Katalog Produk & Resep BOM', subtitle: 'Kelola master snack, varian berat, harga jual, dan stok bahan kemasan' }
  };

  onMount(() => {
    checkAuth();

    const handleOnline = () => { isOnline = true; };
    const handleOffline = () => { isOnline = false; };
    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);

    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  });

  function handlePrive() {
    currentTab = 'audit';
  }

  function handleLock() {
    logout();
  }
</script>

{#if $isCheckingAuth}
  <div class="min-h-screen bg-slate-900 flex flex-col items-center justify-center text-white">
    <div class="w-12 h-12 border-4 border-amber-500 border-t-transparent rounded-full animate-spin mb-4"></div>
    <p class="text-sm font-semibold tracking-wide text-slate-300">Memuat Sesi Dunia Snack...</p>
  </div>
{:else}
  <!-- PIN Lock Screen Overlay if unauthenticated -->
  {#if !$isAuthenticated}
    <PinLockView />
  {/if}

  <div class="min-h-screen bg-slate-100/70 flex flex-col md:flex-row w-full text-slate-900 {$isAuthenticated ? '' : 'filter blur-xs pointer-events-none select-none'}">
    <!-- Offline Alert Banner -->
    {#if !isOnline}
      <div class="fixed top-0 left-0 right-0 bg-rose-600 text-white text-xs font-bold text-center py-1.5 px-4 z-50 shadow-md flex items-center justify-center gap-2">
        <span>📡</span>
        <span>Mode Offline: Anda sedang terputus dari jaringan. Data lokal tersimpan di cache.</span>
      </div>
    {/if}

    <!-- Desktop Sidebar (Desktop & Laptop screens: md and up) -->
    <div class="hidden md:flex md:w-64 lg:w-72 md:flex-col md:fixed md:inset-y-0 z-30">
      <Sidebar 
        {currentTab} 
        onTabChange={(tab) => currentTab = tab}
        onPriveClick={handlePrive}
        {isOnline}
      />
    </div>

    <!-- Mobile Top Header (Mobile screens only: < md) -->
    <div class="md:hidden">
      <Header onPriveClick={handlePrive} />
    </div>

    <!-- Main Application Content Area -->
    <div class="flex-1 md:pl-64 lg:pl-72 flex flex-col min-w-0">
      <!-- Desktop Top Header Bar (md and up) -->
      <header class="hidden md:flex sticky top-0 z-20 bg-surface-container-lowest/90 backdrop-blur-md border-b border-outline-variant/30 px-8 py-4 items-center justify-between">
        <div>
          <h1 class="text-xl font-bold text-on-surface tracking-tight leading-tight">
            {viewMetadata[currentTab]?.title || 'Dunia Snack'}
          </h1>
          <p class="text-xs text-stone-500 mt-0.5">
            {viewMetadata[currentTab]?.subtitle || 'ERP & Kasir Meja Kantor'}
          </p>
        </div>

        <div class="flex items-center gap-3">
          <button
            type="button"
            on:click={handleLock}
            title="Kunci Akses Sistem (Logout)"
            class="px-3 py-2 rounded-xl bg-surface-container-low hover:bg-rose-50 hover:text-rose-700 hover:border-rose-200 border border-outline-variant/40 text-on-surface text-xs font-bold transition-all shadow-xs flex items-center gap-1.5 active:scale-95"
          >
            <span class="material-symbols-outlined text-base text-stone-500">lock</span>
            <span>Kunci</span>
          </button>

          <div class="h-6 w-px bg-outline-variant/40"></div>
          <span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold {isOnline ? 'bg-emerald-bg text-emerald-success border border-emerald-200' : 'bg-rose-50 text-rose-700 border border-rose-200/60'}">
            <span class="w-2 h-2 rounded-full {isOnline ? 'bg-emerald-500' : 'bg-rose-500'}"></span>
            <span>{isOnline ? 'Live Online' : 'Offline'}</span>
          </span>
        </div>
      </header>

      <!-- Main View Container -->
      <main class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto pb-28 md:pb-12">
        <!-- Mobile View Title (Mobile only) -->
        <div class="md:hidden mb-3">
          <h2 class="text-xl font-extrabold text-slate-900 tracking-tight">
            {viewMetadata[currentTab]?.title}
          </h2>
          <p class="text-xs text-slate-500">
            {viewMetadata[currentTab]?.subtitle}
          </p>
        </div>

        {#if currentTab === 'dashboard'}
          <DashboardView onNavigate={(tab) => currentTab = tab} />
        {:else if currentTab === 'pos'}
          <PosView />
        {:else if currentTab === 'repack'}
          <RepackView />
        {:else if currentTab === 'audit'}
          <InventoryView />
        {:else if currentTab === 'catalog'}
          <CatalogView />
        {/if}
      </main>
    </div>

    <!-- Mobile Bottom Navigation (Mobile only: < md) -->
    <div class="md:hidden">
      <Navbar {currentTab} onTabChange={(tab) => currentTab = tab} />
    </div>
  </div>
{/if}
