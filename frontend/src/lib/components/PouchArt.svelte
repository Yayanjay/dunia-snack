<script>
  import { getFlavorArt } from '../format.js';

  let { productName = '', category = '', weightGrams = 50 } = $props();

  let fl = $derived(getFlavorArt(productName, category));
  let isSmall = $derived(Number(weightGrams) <= 60);
  let scaleTransform = $derived(isSmall ? 'translate(54 20) scale(0.82)' : 'translate(48 8) scale(0.98)');
</script>

<svg class="w-full h-full" viewBox="0 0 160 96" fill="none" aria-hidden="true">
  <ellipse cx="80" cy="84" rx={isSmall ? 24 : 30} ry="4.5" fill="var(--ds-pouch-shadow)"/>
  <g transform={scaleTransform}>
    <path d="M12 6c0-2.2 1.8-4 4-4h32c2.2 0 4 1.8 4 4l3.5 64c.2 3.2-2.3 6-5.5 6H14c-3.2 0-5.7-2.8-5.5-6L12 6z" fill={fl.pouchFill} stroke={fl.pouchStroke} stroke-width="1.6"/>
    <path d="M14 71c6-2.5 30-2.5 36 0" stroke={fl.pouchStroke} stroke-width="1.2" stroke-linecap="round"/>
    <line x1="12" y1="12" x2="52" y2="12" stroke={fl.pouchStroke} stroke-width="1.2" stroke-dasharray="3 2"/>
    <rect x="13" y="21" width="38" height="40" rx="4" fill={fl.bandTop}/>
    <rect x="13" y="53" width="38" height="8" rx="2" fill={fl.bandBottom}/>

    {#if fl.motif === 'chili'}
      <circle cx="32" cy="49" r="9" fill={fl.emblemBg}/>
      <path d="M27 52c3-7 9-8 12-4-2 5-8 7-12 4z" fill={fl.bandTop}/>
      <path d="M37 46c2-2 4-2 5-1" stroke={fl.leaf} stroke-width="1.8" stroke-linecap="round"/>
      <circle cx="28" cy="46" r="1.5" fill={fl.leaf}/>
    {:else if fl.motif === 'sticks'}
      <circle cx="32" cy="49" r="9" fill={fl.emblemBg}/>
      <line x1="27" y1="53" x2="33" y2="43" stroke={fl.bandTop} stroke-width="2.6" stroke-linecap="round"/>
      <line x1="31" y1="54" x2="37" y2="44" stroke={fl.accent} stroke-width="2.6" stroke-linecap="round"/>
      <line x1="35" y1="53" x2="39" y2="47" stroke={fl.bandBottom} stroke-width="2.4" stroke-linecap="round"/>
    {:else}
      <circle cx="32" cy="49" r="9" fill={fl.emblemBg}/>
      <path d="M25 50c2-4 5-4 7 0s5 4 7 0" stroke={fl.bandTop} stroke-width="2.5" stroke-linecap="round" fill="none"/>
      <path d="M26 46c2-3 4-3 6 0s4 3 6 0" stroke={fl.accent} stroke-width="2" stroke-linecap="round" fill="none"/>
    {/if}

    <rect x="20" y="27" width="24" height="3" rx="1.5" fill="#FFFFFF" opacity="0.92"/>
    <rect x="24" y="33" width="16" height="2" rx="1" fill="#FFFFFF" opacity="0.65"/>
  </g>
</svg>
