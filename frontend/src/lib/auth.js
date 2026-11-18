import { writable } from 'svelte/store';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8081/api';

export const isAuthenticated = writable(false);
export const isCheckingAuth = writable(true);
export const authError = writable(null);

export function getAuthToken() {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('dunia_token');
}

export async function checkAuth() {
  isCheckingAuth.set(true);
  try {
    const token = getAuthToken();
    const headers = { 'Content-Type': 'application/json' };
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const res = await fetch(`${API_BASE}/auth/me`, {
      method: 'GET',
      headers,
      credentials: 'include',
    });

    if (res.ok) {
      isAuthenticated.set(true);
      authError.set(null);
      return true;
    } else {
      isAuthenticated.set(false);
      return false;
    }
  } catch (err) {
    console.warn('Auth check error (possibly offline or server booting):', err);
    // In offline mode with saved token, allow optimistic login if token exists
    const token = getAuthToken();
    if (token) {
      isAuthenticated.set(true);
      return true;
    }
    isAuthenticated.set(false);
    return false;
  } finally {
    isCheckingAuth.set(false);
  }
}

export async function login(pin) {
  authError.set(null);
  try {
    const res = await fetch(`${API_BASE}/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ pin }),
      credentials: 'include',
    });

    const json = await res.json();
    if (!res.ok) {
      const msg = json.message || json.error?.message || 'PIN yang dimasukkan salah';
      authError.set(msg);
      return { success: false, error: msg };
    }

    if (json.data?.token) {
      localStorage.setItem('dunia_token', json.data.token);
    }
    isAuthenticated.set(true);
    authError.set(null);
    return { success: true };
  } catch (err) {
    const msg = 'Koneksi ke server gagal. Pastikan jaringan aktif.';
    authError.set(msg);
    return { success: false, error: msg };
  }
}

export async function logout() {
  try {
    const token = getAuthToken();
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers['Authorization'] = `Bearer ${token}`;

    await fetch(`${API_BASE}/auth/logout`, {
      method: 'POST',
      headers,
      credentials: 'include',
    });
  } catch (err) {
    console.warn('Logout server request failed:', err);
  } finally {
    localStorage.removeItem('dunia_token');
    isAuthenticated.set(false);
  }
}
