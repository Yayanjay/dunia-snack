import { getAuthToken, isAuthenticated } from './auth.js';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8081/api';

async function request(path, options = {}) {
  const url = `${API_BASE}${path}`;
  const token = getAuthToken();
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  };

  try {
    const res = await fetch(url, {
      ...options,
      headers,
      credentials: 'include',
    });

    if (res.status === 401 && !path.startsWith('/auth/')) {
      // Session expired or unauthorized
      isAuthenticated.set(false);
      localStorage.removeItem('dunia_token');
      throw new Error('Sesi telah berakhir atau PIN belum diverifikasi. Silakan masukkan PIN kembali.');
    }

    const json = await res.json();
    if (!res.ok) {
      throw new Error(json.error?.message || json.message || `Request failed with status ${res.status}`);
    }
    return json.data;
  } catch (err) {
    console.error(`API Error [${options.method || 'GET'} ${path}]:`, err);
    throw err;
  }
}

// Products
export function getProducts(activeOnly = true) {
  return request(`/products?active_only=${activeOnly}`);
}

export function createProduct(data) {
  return request('/products', { method: 'POST', body: JSON.stringify(data) });
}

export function updateProduct(id, data) {
  return request(`/products/${id}`, { method: 'PATCH', body: JSON.stringify(data) });
}

export function deleteProduct(id) {
  return request(`/products/${id}`, { method: 'DELETE' });
}

// Variants
export function getVariants(productId = null, activeOnly = true) {
  const q = new URLSearchParams({ active_only: String(activeOnly) });
  if (productId) q.set('product_id', productId);
  return request(`/variants?${q.toString()}`);
}

export function createVariant(data) {
  return request('/variants', { method: 'POST', body: JSON.stringify(data) });
}

export function updateVariant(id, data) {
  return request(`/variants/${id}`, { method: 'PATCH', body: JSON.stringify(data) });
}

export function deleteVariant(id) {
  return request(`/variants/${id}`, { method: 'DELETE' });
}

export function setVariantRecipe(variantId, recipe) {
  return request(`/variants/${variantId}/recipe`, { method: 'PUT', body: JSON.stringify({ recipe }) });
}

// Packaging Materials
export function getPackagingMaterials(activeOnly = true) {
  return request(`/packaging-materials?active_only=${activeOnly}`);
}

export function createPackagingMaterial(data) {
  return request('/packaging-materials', { method: 'POST', body: JSON.stringify(data) });
}

export function updatePackagingMaterial(id, data) {
  return request(`/packaging-materials/${id}`, { method: 'PATCH', body: JSON.stringify(data) });
}

export function deletePackagingMaterial(id) {
  return request(`/packaging-materials/${id}`, { method: 'DELETE' });
}

// Bulk Purchases
export function getBulkPurchases(availableOnly = true) {
  return request(`/bulk-purchases?available_only=${availableOnly}`);
}

export function createBulkPurchase(data) {
  return request('/bulk-purchases', { method: 'POST', body: JSON.stringify(data) });
}

// Repackaging
export function getRepackagingBatches() {
  return request('/repackaging');
}

export function executeRepackaging(data) {
  return request('/repackaging', { method: 'POST', body: JSON.stringify(data) });
}

// Sales & POS
export function checkoutSale(data, idempotencyKey = null) {
  const headers = {};
  if (idempotencyKey) {
    headers['Idempotency-Key'] = idempotencyKey;
  }
  return request('/sales', { method: 'POST', body: JSON.stringify(data), headers });
}

export function getSales(page = 1, limit = 20, from = null, to = null, isVoid = null) {
  const q = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (from) q.set('from', from);
  if (to) q.set('to', to);
  if (isVoid !== null) q.set('is_void', String(isVoid));
  return request(`/sales?${q.toString()}`);
}

export function getSale(id) {
  return request(`/sales/${id}`);
}

export function voidSale(id, reason) {
  return request(`/sales/${id}/void`, { method: 'POST', body: JSON.stringify({ reason }) });
}

// Inventory & Opname
export function createStockAdjustment(data) {
  return request('/stock-adjustments', { method: 'POST', body: JSON.stringify(data) });
}

export function getStockAdjustments(page = 1, limit = 20, type = null) {
  const q = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (type) q.set('type', type);
  return request(`/stock-adjustments?${q.toString()}`);
}

export function createStockOpname(data) {
  return request('/stock-opnames', { method: 'POST', body: JSON.stringify(data) });
}

export function getStockOpnames(page = 1, limit = 20) {
  return request(`/stock-opnames?page=${page}&limit=${limit}`);
}

// Dashboard & Analytics
export function getDashboardSummary(from = null, to = null) {
  const q = new URLSearchParams();
  if (from) q.set('from', from);
  if (to) q.set('to', to);
  const qs = q.toString();
  return request(`/dashboard/summary${qs ? `?${qs}` : ''}`);
}

export function getBestSellers(from = null, to = null, limit = 10) {
  const q = new URLSearchParams({ limit: String(limit) });
  if (from) q.set('from', from);
  if (to) q.set('to', to);
  return request(`/dashboard/best-sellers?${q.toString()}`);
}

export function getLowStockAlerts() {
  return request('/dashboard/low-stock');
}
