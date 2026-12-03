import React from 'react';
import { Text, View } from 'react-native';
import { useRoute } from '@react-navigation/native';
import { api } from '../api/client';
import { normalizeEntry } from '../api/normalize';
import { Card, Chip, ErrorBox, H2, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors, serifJP } from '../theme';

export default function EntryScreen() {
  const { id } = useRoute<any>().params;
  const { data, loading, error, reload } = useLoad(() => api<any>(`/v1/dictionary/${id}`, { auth: false }), [id], false);
  if (loading) return <Screen top={false}><Loading /></Screen>;
  if (error || !data) return <Screen top={false}><ErrorBox message={error ?? 'Kayıt bulunamadı'} onRetry={reload} /></Screen>;
  const e = normalizeEntry(data);
  return (
    <Screen top={false} scroll>
      <Text style={{ fontFamily: serifJP, fontSize: 44, color: colors.ink }}>{e.kanji[0] ?? e.readings[0]}</Text>
      {e.kanji[0] ? <Text style={{ fontSize: 20, color: colors.indigo, marginBottom: 8 }}>{e.readings.join('、')}</Text> : null}
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginBottom: 12 }}>
        {e.jlpt ? <Chip label={`N${e.jlpt}`} active /> : null}
        {e.common ? <Chip label="Yaygın" /> : null}
        {e.pos.map((p) => <Chip key={p} label={p} />)}
      </View>
      {e.kanji.length > 1 ? <Muted style={{ marginBottom: 12 }}>Diğer yazılışlar: {e.kanji.slice(1).join('、')}</Muted> : null}
      <Card>
        <H2>Anlamlar</H2>
        {e.senses.length === 0 ? <Muted style={{ marginTop: 6 }}>Anlam alanı okunamadı. src/api/normalize.ts dosyasını şemana göre düzenle.</Muted> : null}
        {e.senses.map((s, i) => (
          <Text key={i} style={{ color: colors.ink, fontSize: 16, marginTop: 8 }}>{i + 1}. {s}</Text>
        ))}
      </Card>
    </Screen>
  );
}
