<script>
  let { class: cls = 'w-7 h-7' } = $props();
</script>

<svg class={`${cls} shrink-0`} viewBox="0 0 28 28" fill="none" aria-hidden="true">
  <rect x="1.5" y="1.5" width="25" height="25" rx="7" fill="var(--ds-chip-bg)"/>
  <path d="M8.5 8.5h11l-1 11.2a1.5 1.5 0 01-1.5 1.3h-6a1.5 1.5 0 01-1.5-1.3L8.5 8.5z" stroke="var(--ds-chip-fg)" stroke-width="1.6" stroke-linejoin="round"/>
  <path d="M8.8 11.4h10.4" stroke="var(--ds-logo-stripe)" stroke-width="2" stroke-linecap="round"/>
</svg>
