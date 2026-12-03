import React from 'react';
import { Text, View } from 'react-native';
import { useRoute } from '@react-navigation/native';
import { api, enc } from '../api/client';
import { Card, Chip, ErrorBox, H2, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors, serifJP } from '../theme';
import { Kanji } from '../types';

export default function KanjiScreen() {
  const { character } = useRoute<any>().params;
  const { data: k, loading, error, reload } = useLoad(() => api<Kanji>(`/v1/kanji/${enc(character)}`, { auth: false }), [character], false);
  if (loading) return <Screen top={false}><Loading /></Screen>;
  if (error || !k) return <Screen top={false}><ErrorBox message={error ?? 'Kanji bulunamadı'} onRetry={reload} /></Screen>;
  const row = (label: string, items: string[] | null) => (
    <View style={{ marginTop: 14 }}>
      <Muted>{label}</Muted>
      <Text style={{ fontSize: 20, color: colors.ink, marginTop: 2 }}>{(items ?? []).join('、') || 'yok'}</Text>
    </View>
  );
  return (
    <Screen top={false} scroll>
      <View style={{ alignItems: 'center', marginVertical: 16 }}>
        <Text style={{ fontFamily: serifJP, fontSize: 120, color: colors.indigo }}>{k.character}</Text>
        <View style={{ flexDirection: 'row' }}>
          {k.jlpt_level ? <Chip label={`N${k.jlpt_level}`} active /> : null}
          <Chip label={`${k.stroke_count} çizgi`} />
          {k.grade ? <Chip label={`${k.grade}. sınıf`} /> : null}
        </View>
      </View>
      <Card>
        <H2>Anlamlar</H2>
        <Text style={{ fontSize: 18, color: colors.ink, marginTop: 6 }}>{(k.meanings ?? []).join(', ')}</Text>
        {row('On okuma (音読み)', k.on_readings)}
        {row('Kun okuma (訓読み)', k.kun_readings)}
      </Card>
    </Screen>
  );
}
