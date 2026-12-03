import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { api, clearTokens, getRefreshToken, loadTokens, saveTokens, setAuthLostHandler } from '../api/client';
import { AuthResponse, User } from '../types';

type Ctx = {
  user: User | null; ready: boolean;
  signIn: (idToken: string) => Promise<void>;
  signOut: () => Promise<void>;
  setUser: (u: User) => void;
};
const AuthCtx = createContext<Ctx>(null as any);
export const useAuth = () => useContext(AuthCtx);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setAuthLostHandler(() => setUser(null));
    (async () => {
      try {
        if (await loadTokens()) setUser(await api<User>('/v1/me'));
      } catch { await clearTokens(); }
      setReady(true);
    })();
  }, []);

  const signIn = useCallback(async (idToken: string) => {
    const r = await api<AuthResponse>('/v1/auth/google', { method: 'POST', body: { id_token: idToken }, auth: false });
    await saveTokens(r.access_token, r.refresh_token);
    setUser(r.user);
  }, []);

  const signOut = useCallback(async () => {
    const rt = getRefreshToken();
    try { if (rt) await api('/v1/auth/logout', { method: 'DELETE', body: { refresh_token: rt }, auth: false }); } catch {}
    await clearTokens();
    setUser(null);
  }, []);

  return <AuthCtx.Provider value={{ user, ready, signIn, signOut, setUser }}>{children}</AuthCtx.Provider>;
}
