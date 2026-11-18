export function formatRupiah(amount) {
  const num = typeof amount === 'string' ? parseFloat(amount) : (amount || 0);
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(num);
}

export function formatGrams(grams) {
  const num = typeof grams === 'string' ? parseFloat(grams) : (grams || 0);
  return `${num.toLocaleString('id-ID')} g`;
}
