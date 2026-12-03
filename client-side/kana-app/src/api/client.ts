import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';
import { API_URL } from '../config';

const storage = {
  get: async (key: string) =>
    Platform.OS === 'web' ? window.localStorage.getItem(key) : SecureStore.getItemAsync(key),
  set: async (key: string, val: string) => {
    if (Platform.OS === 'web') window.localStorage.setItem(key, val);
    else await SecureStore.setItemAsync(key, val);
  },
  del: async (key: string) => {
    if (Platform.OS === 'web') window.localStorage.removeItem(key);
    else await SecureStore.deleteItemAsync(key);
  },
};

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) { super(message); this.status = status; }
}

let access: string | null = null;
let refresh: string | null = null;
let onAuthLost: (() => void) | null = null;
export const setAuthLostHandler = (fn: () => void) => { onAuthLost = fn; };

export async function loadTokens() {
  access = await storage.get('access_token');
  refresh = await storage.get('refresh_token');
  return !!refresh;
}
export async function saveTokens(a: string, r: string) {
  access = a; refresh = r;
  await storage.set('access_token', a);
  await storage.set('refresh_token', r);
}
export async function clearTokens() {
  access = null; refresh = null;
  await storage.del('access_token');
  await storage.del('refresh_token');
}
export const getRefreshToken = () => refresh;

// Refresh token rotasyonlu: eşzamanlı 401'lerde tek bir yenileme isteği yapılır.
let refreshing: Promise<boolean> | null = null;
function refreshOnce(): Promise<boolean> {
  if (!refreshing) {
    refreshing = (async () => {
      try {
        const res = await fetch(`${API_URL}/v1/auth/refresh`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ refresh_token: refresh }),
        });
        if (!res.ok) return false;
        const d = await res.json();
        await saveTokens(d.access_token, d.refresh_token);
        return true;
      } catch { return false; }
      finally { setTimeout(() => { refreshing = null; }, 0); }
    })();
  }
  return refreshing;
}

type Opts = { method?: string; body?: unknown; auth?: boolean };

export async function api<T = void>(path: string, { method = 'GET', body, auth = true }: Opts = {}): Promise<T> {
  const doFetch = () =>
    fetch(`${API_URL}${path}`, {
      method,
      headers: {
        'Content-Type': 'application/json',
        ...(auth && access ? { Authorization: `Bearer ${access}` } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });

  let res: Response;
  try {
    res = await doFetch();
    if (res.status === 401 && auth && refresh) {
      if (await refreshOnce()) res = await doFetch();
      else { await clearTokens(); onAuthLost?.(); }
    }
  } catch {
    throw new ApiError(0, 'Sunucuya ulaşılamadı. API adresini ve ağ bağlantını kontrol et.');
  }

  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let data: any;
  try { data = text ? JSON.parse(text) : undefined; } catch { data = undefined; }
  if (!res.ok) throw new ApiError(res.status, data?.error ?? `İstek başarısız (HTTP ${res.status})`);
  return data as T;
}

export const enc = encodeURIComponent;
