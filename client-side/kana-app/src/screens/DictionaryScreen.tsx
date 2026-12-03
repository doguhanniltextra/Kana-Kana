import React, { useEffect, useState } from 'react';
import { FlatList, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { api, enc } from '../api/client';
import { normalizeEntry } from '../api/normalize';
import { Card, Chip, Empty, ErrorBox, Field, H1, Loading, Muted, Screen } from '../components/ui';
import { colors, JLPT_LEVELS, KANJI_RE, serifJP } from '../theme';
import { Kanji } from '../types';

export default function DictionaryScreen() {
  const nav = useNavigation<any>();
  const [q, setQ] = useState('');
  const [jlpt, setJlpt] = useState<number | null>(null);
  const [common, setCommon] = useState(false);
  const [hits, setHits] = useState<any[]>([]);
  const [kanji, setKanji] = useState<Kanji | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [searched, setSearched] = useState(false);

  useEffect(() => {
    const term = q.trim();
    if (!term) { setHits([]); setKanji(null); setSearched(false); setError(null); return; }
    let alive = true;
    const h = setTimeout(async () => {
      setLoading(true); setError(null);
      try {
        let path = `/v1/dictionary/search?q=${enc(term)}&limit=30`;
        if (jlpt) path += `&jlpt=${jlpt}`;
        if (common) path += '&common=true';
        const r = await api<{ hits: any[] | null }>(path, { auth: false });
        if (!alive) return;
        setHits(r?.hits ?? []); setSearched(true);
        if ([...term].length === 1 && KANJI_RE.test(term)) {
          api<Kanji>(`/v1/kanji/${enc(term)}`, { auth: false }).then((k) => alive && setKanji(k)).catch(() => alive && setKanji(null));
        } else setKanji(null);
      } catch (e: any) { if (alive) setError(e.message); }
      finally { if (alive) setLoading(false); }
    }, 350);
    return () => { alive = false; clearTimeout(h); };
  }, [q, jlpt, common]);

  return (
    <Screen>
      <H1>Sözlük</H1>
      <Field value={q} onChangeText={setQ} placeholder="taberu, たべる, 食べる, eat…" autoCapitalize="none" autoCorrect={false} />
      <View style={{ flexDirection: 'row', flexWrap: 'wrap' }}>
        <Chip label="Yaygın" active={common} onPress={() => setCommon(!common)} />
        {JLPT_LEVELS.map((n) => (
          <Chip key={n} label={`N${n}`} active={jlpt === n} onPress={() => setJlpt(jlpt === n ? null : n)} />
        ))}
      </View>
      {error ? <ErrorBox message={error} /> : null}
      {loading && hits.length === 0 ? <Loading /> : (
        <FlatList
          data={hits}
          keyboardShouldPersistTaps="handled"
          keyExtractor={(h, i) => String(h?.id ?? i)}
          ListHeaderComponent={kanji ? (
            <Card onPress={() => nav.navigate('Kanji', { character: kanji.character })}>
              <View style={{ flexDirection: 'row', alignItems: 'center' }}>
                <Text style={{ fontFamily: serifJP, fontSize: 48, color: colors.indigo, marginRight: 16 }}>{kanji.character}</Text>
                <View style={{ flex: 1 }}>
                  <Text style={{ color: colors.ink, fontWeight: '600' }}>{(kanji.meanings ?? []).slice(0, 3).join(', ')}</Text>
                  <Muted>{kanji.stroke_count} çizgi, kanji ayrıntısı</Muted>
                </View>
              </View>
            </Card>
          ) : undefined}
          ListEmptyComponent={searched && !loading ? <Empty title="Sonuç bulunamadı" hint="Farklı yazım dene veya filtreleri kaldır." /> : undefined}
          renderItem={({ item }) => {
            const e = normalizeEntry(item);
            const title = e.kanji[0] ?? e.readings[0] ?? '?';
            return (
              <Card onPress={() => e.id && nav.navigate('Entry', { id: e.id })}>
                <Text style={{ fontFamily: serifJP, fontSize: 26, color: colors.ink }}>{title}</Text>
                {e.kanji[0] && e.readings[0] ? <Text style={{ color: colors.indigo, marginBottom: 4 }}>{e.readings[0]}</Text> : null}
                <Muted>{e.senses.slice(0, 2).join(' / ')}</Muted>
                <View style={{ flexDirection: 'row', marginTop: 8 }}>
                  {e.jlpt ? <Chip label={`N${e.jlpt}`} /> : null}
                  {e.common ? <Chip label="Yaygın" /> : null}
                </View>
              </Card>
            );
          }}
        />
      )}
    </Screen>
  );
}
