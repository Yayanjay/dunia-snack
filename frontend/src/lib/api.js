const API_BASE = import.meta.env.VITE_API_URL || '/api';

let authToken = '';
try {
  authToken = typeof sessionStorage !== 'undefined' ? sessionStorage.getItem('ds_session_token') || '' : '';
} catch {
  authToken = '';
}

function setAuthToken(token) {
  authToken = token || '';
  try {
    if (typeof sessionStorage !== 'undefined') {
      if (authToken) {
        sessionStorage.setItem('ds_session_token', authToken);
      } else {
        sessionStorage.removeItem('ds_session_token');
      }
    }
  } catch {
    // Ignore storage restriction errors in sandboxed iframes.
  }
}

export function tzOffsetMinutes() {
  return -new Date().getTimezoneOffset();
}

export function createIdempotencyKey() {
  if (typeof crypto !== 'undefined' && crypto.randomUUID) {
    return crypto.randomUUID();
  }
  return 'idem_' + Date.now() + '_' + Math.random().toString(36).slice(2, 10);
}

export class ApiError extends Error {
  constructor(message, status, code, details) {
    super(message);
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

async function request(path, options = {}) {
  const headers = {
    Accept: 'application/json',
    ...(options.body ? { 'Content-Type': 'application/json' } : {}),
    ...(authToken ? { Authorization: `Bearer ${authToken}` } : {}),
    ...(options.headers || {}),
  };

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
    credentials: 'include',
  });

  let payload = null;
  try {
    payload = await res.json();
  } catch {
    payload = null;
  }

  if (!res.ok) {
    if (res.status === 401) {
      setAuthToken('');
    }
    const msg = payload?.message || `Permintaan gagal (${res.status})`;
    const code = payload?.error?.code || 'HTTP_ERROR';
    throw new ApiError(msg, res.status, code, payload?.error?.details);
  }

  return payload?.data ?? payload;
}

export const api = {
  // Auth
  me: () => request('/auth/me'),
  login: async (pin) => {
    const data = await request('/auth/login', { method: 'POST', body: JSON.stringify({ pin }) });
    if (data?.token) {
      setAuthToken(data.token);
    }
    return data;
  },
  logout: async () => {
    try {
      return await request('/auth/logout', { method: 'POST' });
    } finally {
      setAuthToken('');
    }
  },

  // Master & BOM
  listProducts: () => request('/products'),
  createProduct: (body) => request('/products', { method: 'POST', body: JSON.stringify(body) }),
  updateProduct: (id, body) => request(`/products/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteProduct: (id) => request(`/products/${id}`, { method: 'DELETE' }),

  listVariants: () => request('/variants'),
  createVariant: (body) => request('/variants', { method: 'POST', body: JSON.stringify(body) }),
  updateVariant: (id, body) => request(`/variants/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteVariant: (id) => request(`/variants/${id}`, { method: 'DELETE' }),

  listMaterials: () => request('/packaging-materials'),
  createMaterial: (body) => request('/packaging-materials', { method: 'POST', body: JSON.stringify(body) }),
  updateMaterial: (id, body) => request(`/packaging-materials/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteMaterial: (id) => request(`/packaging-materials/${id}`, { method: 'DELETE' }),

  // Pre-Jualan (Desktop)
  listBulkPurchases: (onlyActive = false) =>
    request(`/bulk-purchases${onlyActive ? '?active=true' : ''}`),
  createBulkPurchase: (body) =>
    request('/bulk-purchases', { method: 'POST', body: JSON.stringify(body) }),

  listPackagingPurchases: () => request('/packaging-purchases'),
  createPackagingPurchase: (body) =>
    request('/packaging-purchases', { method: 'POST', body: JSON.stringify(body) }),

  listRepackingBatches: (limit = 20) => request(`/repackaging?limit=${limit}`),
  executeRepacking: (body) =>
    request('/repackaging', { method: 'POST', body: JSON.stringify(body) }),

  // Saat Jualan
  listSales: ({ from = '', to = '', limit = 50 } = {}) => {
    const q = new URLSearchParams();
    if (from) q.set('from', from);
    if (to) q.set('to', to);
    q.set('tz_offset', String(tzOffsetMinutes()));
    q.set('limit', String(limit));
    return request(`/sales?${q.toString()}`);
  },
  createSale: (body) =>
    request('/sales', {
      method: 'POST',
      headers: { 'X-Idempotency-Key': body.idempotency_key || createIdempotencyKey() },
      body: JSON.stringify(body),
    }),
  voidSale: (id, reason) =>
    request(`/sales/${id}/void`, { method: 'POST', body: JSON.stringify({ reason }) }),

  listAdjustments: (limit = 30) => request(`/adjustments?limit=${limit}`),
  createAdjustment: (body) =>
    request('/adjustments', { method: 'POST', body: JSON.stringify(body) }),

  // Kontrol & Tutup Meja
  listOpnames: (limit = 20) => request(`/opnames?limit=${limit}`),
  executeOpname: (body) =>
    request('/opnames', { method: 'POST', body: JSON.stringify(body) }),

  // Laporan Post-Jualan
  getReportSummary: ({ from = '', to = '' } = {}) => {
    const q = new URLSearchParams();
    if (from) q.set('from', from);
    if (to) q.set('to', to);
    q.set('tz_offset', String(tzOffsetMinutes()));
    return request(`/reports/summary?${q.toString()}`);
  },
};
