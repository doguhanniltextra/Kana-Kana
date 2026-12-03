import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { api } from '../api/client';
import { Btn, Card, Chip, ErrorBox, Field, H1, H2, Muted, Screen } from '../components/ui';
import { colors, KANJI_RE, serifJP } from '../theme';
import { AnalyzeResponse, Token } from '../types';

export default function AnalyzeScreen() {
  const nav = useNavigation<any>();
  const [text, setText] = useState('今日は学校に行きました。');
  const [res, setRes] = useState<AnalyzeResponse | null>(null);
  const [sel, setSel] = useState<Token | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const run = async () => {
    setBusy(true); setError(null); setSel(null);
    try { setRes(await api<AnalyzeResponse>('/v1/analyze', { method: 'POST', body: { text: text.trim() } })); }
    catch (e: any) { setError(e.message); } finally { setBusy(false); }
  };

  const tokens = res?.tokens ?? [];
  const tone = (t: Token) => (t.known ? colors.good : t.jlpt ? colors.indigo : colors.hard);

  return (
    <Screen scroll>
      <H1>Metin analizi</H1>
      <Field value={text} onChangeText={setText} multiline placeholder="Japonca metni buraya yapıştır" />
      <Btn label="Analiz et" onPress={run} busy={busy} disabled={!text.trim()} />
      {error ? <ErrorBox message={error} /> : null}

      {res ? (
        <View style={{ marginTop: 20 }}>
          <Card>
            <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'flex-end' }}>
              {tokens.map((t, i) => {
                const hasKanji = KANJI_RE.test(t.surface);
                return (
                  <Pressable key={i} onPress={() => setSel(t)} style={{ alignItems: 'center', marginRight: 2, marginBottom: 8, borderBottomWidth: 2, borderBottomColor: sel === t ? colors.indigo : 'transparent' }}>
                    <Text style={{ fontSize: 11, color: colors.muted, height: 14 }}>{hasKanji && t.reading !== t.surface ? t.reading : ' '}</Text>
                    <Text style={{ fontFamily: serifJP, fontSize: 26, color: tone(t) }}>{t.surface}</Text>
                  </Pressable>
                );
              })}
            </View>
            <View style={{ flexDirection: 'row', marginTop: 8 }}>
              <Muted>Yeşil: biliyorsun. Mavi: JLPT listesinde. Turuncu: bilinmiyor.</Muted>
            </View>
          </Card>

          <Muted style={{ marginBottom: 8 }}>Bilinmeyen kelime: {res.unknown_count}</Muted>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap' }}>
            {Object.entries(res.jlpt_breakdown ?? {}).map(([k, v]) => <Chip key={k} label={`${k === 'unknown' ? 'Listede yok' : k} ${v}`} />)}
          </View>

          {sel ? (
            <Card style={{ marginTop: 8 }}>
              <H2>{sel.surface}</H2>
              <Muted style={{ marginTop: 4 }}>{sel.reading} ({sel.romaji}), {sel.pos}</Muted>
              {sel.base_form !== sel.surface ? <Muted>Sözlük formu: {sel.base_form}</Muted> : null}
              <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginTop: 10 }}>
                {sel.jlpt ? <Chip label={`N${sel.jlpt}`} active /> : null}
                {sel.known ? <Chip label="Biliyorsun" active color={colors.good} /> : null}
              </View>
              <View style={{ flexDirection: 'row', flexWrap: 'wrap' }}>
                {[...new Set([...sel.surface].filter((c) => KANJI_RE.test(c)))].map((c) => (
                  <Chip key={c} label={`${c} kanji`} onPress={() => nav.navigate('Kanji', { character: c })} />
                ))}
              </View>
              {sel.dict_entry_id ? (
                <Btn label="Sözlükte aç" kind="ghost" style={{ marginTop: 8 }} onPress={() => nav.navigate('Entry', { id: sel.dict_entry_id })} />
              ) : null}
            </Card>
          ) : null}
        </View>
      ) : null}
    </Screen>
  );
}
