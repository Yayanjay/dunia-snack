export function numStr(val) {
  return Math.round(Number(val) || 0)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

export function rp(val) {
  const n = Math.round(Number(val) || 0);
  return (n < 0 ? '-Rp ' : 'Rp ') + numStr(Math.abs(n));
}

export function fmtWeight(g) {
  const n = Number(g) || 0;
  if (n >= 1000 && n % 500 === 0) {
    return (n / 1000).toString().replace('.', ',') + ' kg';
  }
  return numStr(n) + ' g';
}

export function fmtTime(isoStr) {
  if (!isoStr) return '--:--';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', hour12: false });
}

export function fmtDate(isoStr) {
  if (!isoStr) return '-';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return isoStr;
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
}

export function todayLocalISO() {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export function daysAgoLocalISO(days) {
  const dt = new Date();
  dt.setDate(dt.getDate() - days);
  const y = dt.getFullYear();
  const m = String(dt.getMonth() + 1).padStart(2, '0');
  const d = String(dt.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export function monthStartLocalISO() {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  return `${y}-${m}-01`;
}

// Dynamic flavor-to-art matcher so user-created snacks also get tailored Monochrome pouch stages & motifs.
export function getFlavorArt(productName = '', category = '') {
  const txt = `${productName} ${category}`.toLowerCase();
  if (txt.includes('chiki') || txt.includes('jagung') || txt.includes('stick')) {
    return {
      stageVar: 'var(--ds-pouch-2)',
      pouchFill: '#FFFFFF',
      pouchStroke: '#E8DAB7',
      emblemBg: '#FEF7E4',
      bandTop: '#D97706',
      bandBottom: '#B45309',
      accent: '#F59E0B',
      leaf: '#92400E',
      motif: 'sticks',
    };
  }
  if (txt.includes('kripik') || txt.includes('keripik') || txt.includes('rujak') || txt.includes('singkong')) {
    return {
      stageVar: 'var(--ds-pouch-3)',
      pouchFill: '#FFFFFF',
      pouchStroke: '#E2CBC0',
      emblemBg: '#FBF0E9',
      bandTop: '#9A3412',
      bandBottom: '#7C2D12',
      accent: '#C2410C',
      leaf: '#B45309',
      motif: 'chips',
    };
  }
  return {
    stageVar: 'var(--ds-pouch-1)',
    pouchFill: '#FFFFFF',
    pouchStroke: '#E6CFC2',
    emblemBg: '#FFF2EA',
    bandTop: '#EA580C',
    bandBottom: '#C2410C',
    accent: '#F97316',
    leaf: '#15803D',
    motif: 'chili',
  };
}
