<script>
  let { name, class: cls = 'w-4 h-4' } = $props();
</script>

<svg class={`${cls} shrink-0`} fill="none" stroke="currentColor" stroke-width="1.8" viewBox="0 0 24 24" aria-hidden="true">
  {#if name === 'kasir'}
    <rect x="3" y="4" width="18" height="14" rx="2"/><path stroke-linecap="round" d="M7 18v2m10-2v2M7 9h4m-4 3h2m6-3h2m-2 3h2"/>
  {:else if name === 'produksi'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M21 16V8a2 2 0 00-1-1.73l-7-4a2 2 0 00-2 0l-7 4A2 2 0 003 8v8a2 2 0 001 1.73l7 4a2 2 0 002 0l7-4A2 2 0 0021 16z"/><path stroke-linecap="round" stroke-linejoin="round" d="M3.27 6.96L12 12.01l8.73-5.05M12 22.08V12"/>
  {:else if name === 'stok'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2"/><rect x="9" y="3" width="6" height="4" rx="1"/><path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4"/>
  {:else if name === 'laporan'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M3 3v18h18"/><path stroke-linecap="round" stroke-linejoin="round" d="M7 15l4-4 3 3 5-6"/>
  {:else if name === 'cookie'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M12 2a10 10 0 1010 10 4 4 0 01-5-5 4 4 0 01-5-5"/><circle cx="8.5" cy="10.5" r="1"/><circle cx="10.5" cy="15.5" r="1"/><circle cx="15.5" cy="14.5" r="1"/>
  {:else if name === 'chevron'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M6 9l6 6 6-6"/>
  {:else if name === 'plus'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M12 5v14M5 12h14"/>
  {:else if name === 'minus'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M5 12h14"/>
  {:else if name === 'check'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7"/>
  {:else if name === 'x'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"/>
  {:else if name === 'cash'}
    <rect x="2" y="6" width="20" height="12" rx="2"/><circle cx="12" cy="12" r="2.5"/>
  {:else if name === 'qr'}
    <rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><path stroke-linecap="round" d="M14 14h3v3h-3zm4 4h3v3h-3zm0-4h3"/>
  {:else if name === 'bank'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M3 10h18M5 10v8m4-8v8m6-8v8m4-8v8M2 20h20M12 3l9 5H3l9-5z"/>
  {:else if name === 'alert'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v4m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
  {:else if name === 'edit'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/><path stroke-linecap="round" stroke-linejoin="round" d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/>
  {:else if name === 'trash'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M3 6h18M8 6V4h8v2m-9 0v14a2 2 0 002 2h6a2 2 0 002-2V6"/>
  {:else if name === 'history'}
    <circle cx="12" cy="12" r="9"/><path stroke-linecap="round" stroke-linejoin="round" d="M12 7v5l3 2"/>
  {:else if name === 'laptop'}
    <rect x="3" y="4" width="18" height="12" rx="2"/><path stroke-linecap="round" d="M2 20h20"/>
  {:else if name === 'arrowRight'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M5 12h14M13 6l6 6-6 6"/>
  {:else if name === 'logout'}
    <path stroke-linecap="round" stroke-linejoin="round" d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4m7 14l5-5-5-5m5 5H9"/>
  {/if}
</svg>
