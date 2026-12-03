import React, { useEffect, useState } from 'react';
import { Text, View } from 'react-native';
import * as WebBrowser from 'expo-web-browser';
import { makeRedirectUri } from 'expo-auth-session';
import * as Google from 'expo-auth-session/providers/google';
import { useAuth } from '../auth/AuthContext';
import { Btn, ErrorBox, Field, Muted, Screen } from '../components/ui';
import { GOOGLE } from '../config';
import { colors, serifJP } from '../theme';

WebBrowser.maybeCompleteAuthSession();

export default function LoginScreen() {
  const { signIn } = useAuth();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [manual, setManual] = useState('');

  const redirectUri = makeRedirectUri();

  const [request, response, promptAsync] = Google.useIdTokenAuthRequest({
    clientId: GOOGLE.web,
    webClientId: GOOGLE.web,
    iosClientId: GOOGLE.ios,
    androidClientId: GOOGLE.android,
    redirectUri,
  });

  useEffect(() => {
    console.log('[Auth] makeRedirectUri():', redirectUri);
  }, [redirectUri]);

  const login = async (idToken: string) => {
    setBusy(true); setError(null);
    try { await signIn(idToken); } catch (e: any) { setError(e.message); setBusy(false); }
  };

  useEffect(() => {
    if (response?.type === 'success') {
      const t = response.params?.id_token;
      if (t) login(t); else setError('Google id_token döndürmedi.');
    } else if (response?.type === 'error') {
      setError(response.error?.message ?? 'Google girişi başarısız.');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [response]);

  return (
    <Screen scroll>
      <View style={{ alignItems: 'center', marginTop: 64, marginBottom: 44 }}>
        <View style={{ width: 118, height: 118, borderRadius: 40, backgroundColor: colors.tint, alignItems: 'center', justifyContent: 'center', marginBottom: 18, transform: [{ rotate: '-5deg' }] }}>
          <Text style={{ fontFamily: serifJP, fontSize: 52, color: colors.indigo, letterSpacing: 2, transform: [{ rotate: '5deg' }] }}>かな</Text>
        </View>
        <Text style={{ fontSize: 25, fontWeight: '800', color: colors.ink, marginTop: 2 }}>Kana-Kana</Text>
        <Muted style={{ marginTop: 6, textAlign: 'center' }}>Aralıklı tekrarla Japonca öğren.</Muted>
      </View>

      {error ? <ErrorBox message={error} /> : null}
      {!GOOGLE.web ? <ErrorBox message="EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID tanımlı değil (.env dosyasına bak)." /> : null}

      <Btn label="Google ile devam et" onPress={() => promptAsync()} disabled={!request} busy={busy} />

      {__DEV__ ? (
        <View style={{ marginTop: 40 }}>
          <Muted style={{ marginBottom: 8 }}>Geliştirici girişi: Google OAuth Playground vb. ile aldığın id_token'ı yapıştır.</Muted>
          <Field value={manual} onChangeText={setManual} placeholder="eyJhbGciOi..." autoCapitalize="none" autoCorrect={false} />
          <Btn label="Token ile giriş yap" kind="ghost" onPress={() => login(manual.trim())} disabled={!manual.trim()} />
        </View>
      ) : null}
    </Screen>
  );
}
