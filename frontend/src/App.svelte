<script>
  import { onMount } from 'svelte';
  import { api } from './lib/api.js';
  import { rp, todayLocalISO, daysAgoLocalISO, monthStartLocalISO } from './lib/format.js';
  import { getToasts, dismissToast, showToast } from './lib/stores/toast.svelte.js';

  import Icon from './lib/components/Icon.svelte';
  import BrandMonogram from './lib/components/BrandMonogram.svelte';
  import PinLogin from './lib/components/PinLogin.svelte';
  import QuickAdjustmentModal from './lib/components/QuickAdjustmentModal.svelte';
  import VoidSaleModal from './lib/components/VoidSaleModal.svelte';

  import PosView from './views/PosView.svelte';
  import SalesHistoryView from './views/SalesHistoryView.svelte';
  import KulakanView from './views/KulakanView.svelte';
  import RepackView from './views/RepackView.svelte';
  import OpnameView from './views/OpnameView.svelte';
  import KatalogView from './views/KatalogView.svelte';
  import LaporanView from './views/LaporanView.svelte';

  const DESKTOP_ONLY = ['kulakan', 'repack', 'katalog'];

  let authenticated = $state(null); // null = checking, false = login, true = ready
  let isMobile = $state(typeof window !== 'undefined' ? window.innerWidth < 900 : false);
  let activeScreen = $state('pos');
  let expandedMenus = $state({ kasir: true, produksi: true, inventaris: false });

  // Live SQLite Data
  let products = $state([]);
  let variants = $state([]);
  let materials = $state([]);
  let bulkPurchases = $state([]);
  let packagingPurchases = $state([]);
  let repackingBatches = $state([]);
  let sales = $state([]);
  let reportSummary = $state(null);
  let loadingReport = $state(false);

  // Shared UI Sub-state
  let cart = $state({});
  let posPayment = $state('QRIS');
  let posChannel = $state('DIRECT');
  let posNote = $state('');
  let mobileCheckoutOpen = $state(false);

  let kulakanComposer = $state(null);
  let selectedRepackBulkId = $state('');
  let opnameMode = $state(false);
  let opnameViewRef = $state(null);
  let reportPeriod = $state('today');

  let quickAdjOpen = $state(false);
  let voidTarget = $state(null);

  let cartTotals = $derived.by(() => {
    let totalItems = 0;
    let totalAmount = 0;
    for (const [vid, qty] of Object.entries(cart)) {
      if (!qty || qty <= 0) continue;
      const v = variants.find((x) => x.id === vid);
      if (!v) continue;
      totalItems += qty;
      totalAmount += v.selling_price * qty;
    }
    return { totalItems, totalAmount };
  });

  let validSaleCount = $derived(sales.filter((s) => !s.is_void).length);
  let mobTab = $derived(
    activeScreen === 'pos' || activeScreen === 'sales_history'
      ? 'kasir'
      : activeScreen === 'opname'
      ? 'opname'
      : 'laporan'
  );

  const screenTitles = {
    pos: 'Kasir & Point of Sale',
    sales_history: 'Riwayat Penjualan Hari Ini',
    kulakan: 'Kulakan Karung & Bahan Kemasan',
    repack: 'Studio Repack & Kalkulator HPP',
    opname: 'Stok Meja & Tutup Meja',
    katalog: 'Katalog Varian & Resep BOM',
    laporan: 'Laporan Laba Rugi & Analitik',
  };

  function getPeriodDates(period) {
    const today = todayLocalISO();
    if (period === '7d') return { from: daysAgoLocalISO(6), to: today };
    if (period === 'month') return { from: monthStartLocalISO(), to: today };
    return { from: today, to: today };
  }

  async function fetchReport(period = reportPeriod) {
    loadingReport = true;
    try {
      reportSummary = await api.getReportSummary(getPeriodDates(period));
    } catch (err) {
      showToast('Gagal memuat laporan', err?.message || 'Coba muat ulang.', 'error');
    } finally {
      loadingReport = false;
    }
  }

  async function loadAllData() {
    try {
      const today = todayLocalISO();
      const [prods, vars, mats, sls, bulks, pkgBuys, repks] = await Promise.all([
        api.listProducts(),
        api.listVariants(),
        api.listMaterials(),
        api.listSales({ from: today, to: today, limit: 50 }),
        api.listBulkPurchases(false),
        api.listPackagingPurchases(),
        api.listRepackingBatches(20),
      ]);
      products = prods || [];
      variants = vars || [];
      materials = mats || [];
      sales = sls || [];
      bulkPurchases = bulks || [];
      packagingPurchases = pkgBuys || [];
      repackingBatches = repks || [];
      await fetchReport(reportPeriod);
    } catch (err) {
      if (err?.status === 401) {
        authenticated = false;
        return;
      }
      showToast('Gagal memuat data', err?.message || 'Periksa server API.', 'error');
    }
  }

  onMount(() => {
    const mq = window.matchMedia('(max-width: 899px)');
    const syncVp = () => {
      isMobile = mq.matches;
      if (isMobile && DESKTOP_ONLY.includes(activeScreen)) {
        activeScreen = 'pos';
      }
    };
    syncVp();
    mq.addEventListener('change', syncVp);

    api
      .me()
      .then((res) => {
        if (res?.authenticated) {
          authenticated = true;
          loadAllData();
        } else {
          authenticated = false;
        }
      })
      .catch(() => {
        authenticated = false;
      });

    return () => mq.removeEventListener('change', syncVp);
  });

  function goScreen(screen, extra = {}) {
    if (isMobile && DESKTOP_ONLY.includes(screen)) {
      activeScreen = 'pos';
    } else {
      activeScreen = screen;
    }
    if (screen === 'pos' || screen === 'sales_history') expandedMenus.kasir = true;
    if (screen === 'kulakan' || screen === 'repack') expandedMenus.produksi = true;
    if (screen === 'opname' || screen === 'katalog') expandedMenus.inventaris = true;

    kulakanComposer = extra.composer ?? null;
    if (extra.bulkId) selectedRepackBulkId = extra.bulkId;
    if (screen === 'laporan') fetchReport(reportPeriod);
  }

  async function handleLogout() {
    try {
      await api.logout();
    } catch {
      // ignore
    }
    authenticated = false;
  }

  function clearCart() {
    cart = {};
  }
</script>

{#if authenticated === null}
  <div class="ds-app min-h-screen ds-bg ds-ink flex items-center justify-center">
    <div class="text-xs ds-ink-2">Menyiapkan Dunia Snack ERP...</div>
  </div>
{:else if !authenticated}
  <PinLogin
    onSuccess={() => {
      authenticated = true;
      loadAllData();
    }}
  />
{:else}
  <div class="ds-app ds-bg ds-ink min-h-screen flex flex-col">
    {#if isMobile}
      <!-- MOBILE OPERATIONAL MODE: STRICTLY 3 TABS + HEADER RIWAYAT & NGEMIL -->
      <div class="flex-1 flex flex-col max-w-md w-full mx-auto min-h-screen ds-bg">
        <header class="sticky top-0 z-30 ds-surface ds-border-b px-4 py-2.5 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <BrandMonogram class="w-7 h-7" />
            <span class="text-sm font-semibold tracking-tight ds-ink">Dunia Snack</span>
          </div>

          <div class="flex items-center gap-1.5">
            <button
              type="button"
              onclick={() => goScreen('sales_history')}
              aria-label="Riwayat transaksi"
              class="min-h-[36px] px-2.5 py-1.5 rounded-lg ds-border ds-subtle text-xs font-medium ds-ink flex items-center gap-1 ds-nav-hover"
            >
              <Icon name="history" class="w-3.5 h-3.5 ds-ink-2" />
              <span class="tabular-nums">{validSaleCount}</span>
            </button>

            <button
              type="button"
              onclick={() => (quickAdjOpen = true)}
              class="min-h-[36px] px-2.5 py-1.5 rounded-lg ds-accent-soft ds-accent-border ds-accent-text text-xs font-semibold flex items-center gap-1 ds-ease"
            >
              <Icon name="cookie" class="w-3.5 h-3.5 ds-accent-text" />
              <span>Ngemil</span>
            </button>
          </div>
        </header>

        <main class="flex-1 p-3.5 pb-28 overflow-y-auto ds-scroll">
          {#if activeScreen === 'pos'}
            <PosView
              {variants}
              isMobile={true}
              bind:cart
              bind:posPayment
              bind:posChannel
              bind:posNote
              bind:mobileCheckoutOpen
              onSaleComplete={loadAllData}
            />
          {:else if activeScreen === 'sales_history'}
            <SalesHistoryView
              {sales}
              isMobile={true}
              onBackPos={() => goScreen('pos')}
              onRequestVoid={(s) => (voidTarget = s)}
            />
          {:else if activeScreen === 'opname'}
            <OpnameView
              bind:this={opnameViewRef}
              {variants}
              isMobile={true}
              bind:opnameMode
              onSaved={loadAllData}
            />
          {:else}
            <LaporanView
              summary={reportSummary}
              loading={loadingReport}
              isMobile={true}
              bind:reportPeriod
              onPeriodChange={(p) => fetchReport(p)}
              onGoRepack={() => goScreen('repack')}
            />
          {/if}
        </main>

        <div class="fixed bottom-0 inset-x-0 z-30 max-w-md mx-auto">
          {#if activeScreen === 'pos' && cartTotals.totalItems > 0}
            <div class="px-3 pb-2 ds-mobile-fade">
              <div class="ds-dock rounded-2xl p-2.5 pl-3 flex items-center justify-between shadow-xl">
                <div class="flex items-center gap-2.5">
                  <span class="min-w-[32px] h-8 px-2 rounded-lg ds-dock-pill text-xs font-semibold tabular-nums flex items-center justify-center">
                    {cartTotals.totalItems}
                  </span>
                  <div>
                    <div class="text-xs ds-dock-sub">Total tagihan</div>
                    <div class="text-sm font-semibold tabular-nums">{rp(cartTotals.totalAmount)}</div>
                  </div>
                </div>
                <div class="flex items-center gap-1.5">
                  <button type="button" onclick={clearCart} class="px-2 min-h-[38px] text-xs font-medium ds-dock-sub hover:opacity-100">
                    Batal
                  </button>
                  <button
                    type="button"
                    onclick={() => (mobileCheckoutOpen = true)}
                    class="px-3.5 min-h-[40px] rounded-xl ds-btn-accent text-xs font-semibold flex items-center gap-1 ds-ease"
                  >
                    <span>Bayar</span>
                    <Icon name="arrowRight" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          {/if}

          <nav class="ds-mobile-bottom grid grid-cols-3 px-2 py-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))]">
            {#each [
              { id: 'kasir', target: 'pos', label: 'Kasir', ic: 'kasir' },
              { id: 'opname', target: 'opname', label: 'Stok Meja', ic: 'stok' },
              { id: 'laporan', target: 'laporan', label: 'Ringkasan', ic: 'laporan' },
            ] as n (n.id)}
              <button
                type="button"
                onclick={() => goScreen(n.target)}
                class="min-h-[46px] flex flex-col items-center justify-center gap-1 rounded-xl ds-ease {mobTab === n.id
                  ? 'ds-accent-text font-semibold'
                  : 'ds-ink-2 font-medium ds-nav-hover'}"
              >
                <Icon name={n.ic} class="w-5 h-5" />
                <span class="text-xs leading-none">{n.label}</span>
              </button>
            {/each}
          </nav>
        </div>
      </div>
    {:else}
      <!-- DESKTOP / LAPTOP WORKSPACE: EXPANDABLE ARCHITECTURAL SIDEBAR -->
      <div class="flex-1 flex min-h-screen max-h-screen overflow-hidden">
        <aside class="w-60 ds-sidebar ds-border-r flex flex-col justify-between shrink-0 select-none">
          <div class="overflow-y-auto">
            <div class="px-4 py-4 ds-border-b flex items-center gap-2.5">
              <BrandMonogram class="w-7 h-7" />
              <span class="text-sm font-semibold tracking-tight ds-ink">Dunia Snack</span>
            </div>

            <nav class="p-3 space-y-1">
              {#each [
                {
                  key: 'kasir',
                  label: 'Kasir',
                  ic: 'kasir',
                  children: [
                    { id: 'pos', label: 'Point of Sale' },
                    { id: 'sales_history', label: `Riwayat Penjualan (${validSaleCount})` },
                  ],
                },
                {
                  key: 'produksi',
                  label: 'Produksi',
                  ic: 'produksi',
                  children: [
                    { id: 'kulakan', label: 'Kulakan & Kemasan' },
                    { id: 'repack', label: 'Repack & HPP' },
                  ],
                },
                {
                  key: 'inventaris',
                  label: 'Inventaris',
                  ic: 'stok',
                  children: [
                    { id: 'opname', label: 'Stok & Tutup Meja' },
                    { id: 'katalog', label: 'Katalog & Resep BOM' },
                  ],
                },
              ] as g (g.key)}
                {@const open = expandedMenus[g.key]}
                {@const hasChild = g.children.some((c) => c.id === activeScreen)}
                <div>
                  <button
                    type="button"
                    onclick={() => (expandedMenus[g.key] = !expandedMenus[g.key])}
                    class="w-full min-h-[38px] px-2.5 py-1.5 rounded-lg flex items-center justify-between text-left text-xs ds-ease {hasChild
                      ? 'ds-ink font-semibold'
                      : 'ds-ink-2 ds-nav-hover font-medium'}"
                  >
                    <span class="flex items-center gap-2.5">
                      <Icon name={g.ic} class="w-4 h-4 {hasChild ? 'ds-accent-text' : 'ds-ink-2'}" />
                      <span>{g.label}</span>
                    </span>
                    <span class="ds-ease {open ? 'rotate-180' : ''}">
                      <Icon name="chevron" class="w-3.5 h-3.5 ds-ink-3" />
                    </span>
                  </button>

                  {#if open}
                    <div class="ml-4 pl-3 ds-border-l mt-0.5 mb-1.5 space-y-0.5">
                      {#each g.children as c (c.id)}
                        {@const act = activeScreen === c.id}
                        <button
                          type="button"
                          onclick={() => goScreen(c.id)}
                          class="w-full min-h-[34px] px-2.5 py-1.5 rounded-lg text-left text-xs flex items-center justify-between ds-ease {act
                            ? 'ds-surface ds-ink font-semibold ds-pill-active'
                            : 'ds-ink-2 ds-nav-hover'}"
                        >
                          <span>{c.label}</span>
                          {#if act}
                            <span class="w-1.5 h-1.5 rounded-full ds-accent-dot"></span>
                          {/if}
                        </button>
                      {/each}
                    </div>
                  {/if}
                </div>
              {/each}

              <button
                type="button"
                onclick={() => goScreen('laporan')}
                class="w-full min-h-[38px] px-2.5 py-1.5 rounded-lg flex items-center justify-between text-left text-xs ds-ease {activeScreen === 'laporan'
                  ? 'ds-surface ds-ink font-semibold ds-pill-active'
                  : 'ds-ink-2 ds-nav-hover font-medium'}"
              >
                <span class="flex items-center gap-2.5">
                  <Icon name="laporan" class="w-4 h-4 {activeScreen === 'laporan' ? 'ds-accent-text' : 'ds-ink-2'}" />
                  <span>Laporan Laba & Stok</span>
                </span>
                {#if activeScreen === 'laporan'}
                  <span class="w-1.5 h-1.5 rounded-full ds-accent-dot"></span>
                {/if}
              </button>
            </nav>
          </div>

          <div class="p-3 ds-border-t space-y-2">
            <button
              type="button"
              onclick={() => (quickAdjOpen = true)}
              class="w-full min-h-[42px] px-3 py-2 rounded-xl ds-surface ds-card ds-accent-soft-hover ds-ink flex items-center justify-between text-xs font-medium ds-ease"
            >
              <span class="flex items-center gap-2">
                <Icon name="cookie" class="w-4 h-4 ds-accent-text" />
                <span>Ngemil / Rusak</span>
              </span>
              <span class="text-xs ds-ink-3">2-tap</span>
            </button>

            <button
              type="button"
              onclick={handleLogout}
              class="w-full min-h-[34px] px-3 py-1.5 rounded-lg ds-ink-2 ds-nav-hover flex items-center gap-2 text-xs font-medium ds-ease"
            >
              <Icon name="logout" class="w-3.5 h-3.5" />
              <span>Kunci Kasir</span>
            </button>
          </div>
        </aside>

        <div class="flex-1 flex flex-col min-w-0 ds-bg">
          <header class="px-6 py-3.5 ds-border-b flex items-center justify-between gap-4 shrink-0 ds-surface">
            <h2 class="text-base font-semibold ds-ink">{screenTitles[activeScreen]}</h2>

            {#if activeScreen === 'kulakan'}
              <div class="flex gap-2">
                <button
                  type="button"
                  onclick={() => (kulakanComposer = kulakanComposer === 'bulk' ? null : 'bulk')}
                  class="min-h-[36px] px-3.5 py-1.5 rounded-lg ds-btn-accent text-xs font-semibold flex items-center gap-1.5 ds-ease"
                >
                  <Icon name="plus" class="w-3.5 h-3.5" />
                  <span>Beli Karung</span>
                </button>
                <button
                  type="button"
                  onclick={() => (kulakanComposer = kulakanComposer === 'pkg' ? null : 'pkg')}
                  class="min-h-[36px] px-3.5 py-1.5 rounded-lg ds-surface ds-card ds-nav-hover ds-ink text-xs font-semibold flex items-center gap-1.5 ds-ease"
                >
                  <Icon name="plus" class="w-3.5 h-3.5" />
                  <span>Restok Kemasan</span>
                </button>
              </div>
            {:else if activeScreen === 'opname'}
              {#if opnameMode}
                <button
                  type="button"
                  onclick={() => (opnameMode = false)}
                  class="min-h-[36px] px-3.5 py-1.5 rounded-lg ds-surface ds-card ds-ink text-xs font-semibold ds-nav-hover"
                >
                  Batal Tutup Meja
                </button>
              {:else}
                <button
                  type="button"
                  onclick={() => { opnameMode = true; opnameViewRef?.beginOpname(); }}
                  class="min-h-[36px] px-4 py-1.5 rounded-lg ds-btn-accent text-xs font-semibold ds-ease"
                >
                  Mulai Tutup Meja
                </button>
              {/if}
            {:else if activeScreen === 'laporan'}
              <div class="inline-flex rounded-lg ds-muted-bg p-0.5 text-xs font-medium">
                {#each [['today', 'Hari Ini'], ['7d', '7 Hari'], ['month', 'Bulan Ini']] as [k, lbl] (k)}
                  <button
                    type="button"
                    onclick={() => { reportPeriod = k; fetchReport(k); }}
                    class="px-3 py-1.5 rounded-md ds-ease {reportPeriod === k ? 'ds-surface ds-ink font-semibold ds-pill-active' : 'ds-ink-2 ds-nav-hover'}"
                  >
                    {lbl}
                  </button>
                {/each}
              </div>
            {/if}
          </header>

          <div class="flex-1 min-h-0 flex flex-col">
            {#if activeScreen === 'pos'}
              <PosView
                {variants}
                isMobile={false}
                bind:cart
                bind:posPayment
                bind:posChannel
                bind:posNote
                onSaleComplete={loadAllData}
              />
            {:else if activeScreen === 'sales_history'}
              <SalesHistoryView
                {sales}
                isMobile={false}
                onRequestVoid={(s) => (voidTarget = s)}
              />
            {:else if activeScreen === 'kulakan'}
              <KulakanView
                {products}
                {materials}
                {bulkPurchases}
                {packagingPurchases}
                bind:composer={kulakanComposer}
                onSaved={loadAllData}
                onGoRepack={(bulkId) => goScreen('repack', { bulkId })}
              />
            {:else if activeScreen === 'repack'}
              <RepackView
                {bulkPurchases}
                {variants}
                {materials}
                {repackingBatches}
                bind:selectedBulkId={selectedRepackBulkId}
                onCompleted={loadAllData}
                onOpenKulakan={() => goScreen('kulakan', { composer: 'bulk' })}
              />
            {:else if activeScreen === 'opname'}
              <OpnameView
                bind:this={opnameViewRef}
                {variants}
                isMobile={false}
                bind:opnameMode
                onSaved={loadAllData}
              />
            {:else if activeScreen === 'katalog'}
              <KatalogView {products} {variants} {materials} onSaved={loadAllData} />
            {:else}
              <LaporanView
                summary={reportSummary}
                loading={loadingReport}
                isMobile={false}
                bind:reportPeriod
                onPeriodChange={(p) => fetchReport(p)}
                onGoRepack={() => goScreen('repack')}
              />
            {/if}
          </div>
        </div>
      </div>
    {/if}

    {#if quickAdjOpen}
      <QuickAdjustmentModal
        {variants}
        onClose={() => (quickAdjOpen = false)}
        onSaved={loadAllData}
      />
    {/if}

    {#if voidTarget}
      <VoidSaleModal
        sale={voidTarget}
        onClose={() => (voidTarget = null)}
        onVoided={loadAllData}
      />
    {/if}

    <!-- Global Toast Stack -->
    <div
      class={isMobile
        ? `fixed left-4 right-4 z-50 space-y-2 max-w-md mx-auto pointer-events-none ${activeScreen === 'pos' && cartTotals.totalItems > 0 ? 'bottom-[140px]' : 'bottom-[72px]'}`
        : 'fixed bottom-5 left-[256px] z-50 space-y-2 w-80 max-w-[calc(100vw-280px)] pointer-events-none'}
    >
      {#each getToasts() as t (t.id)}
        <div
          class="pointer-events-auto rounded-xl {t.tone === 'error'
            ? 'ds-danger-soft ds-danger-border ds-danger-text'
            : 'ds-dock'} shadow-xl px-3.5 py-2.5 flex items-start gap-3 ds-ease"
        >
          <span
            class="w-2 h-2 rounded-full mt-1.5 shrink-0"
            style={t.tone === 'error' ? 'background-color:var(--ds-danger)' : 'background-color:var(--ds-dock-profit)'}
          ></span>
          <div class="flex-1 min-w-0">
            <p class="text-xs font-semibold">{t.title}</p>
            {#if t.subtitle}
              <p class="text-xs opacity-80 mt-0.5">{t.subtitle}</p>
            {/if}
          </div>
          <button type="button" onclick={() => dismissToast(t.id)} class="text-xs font-medium opacity-75 hover:opacity-100 px-1">
            Tutup
          </button>
        </div>
      {/each}
    </div>
  </div>
{/if}
