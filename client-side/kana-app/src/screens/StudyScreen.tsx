import React, { useEffect, useRef, useState } from 'react';
import { Alert, Pressable, StyleSheet, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { api } from '../api/client';
import { Btn, Chip, Empty, ErrorBox, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors, serifJP } from '../theme';
import { ReviewResponse, StudyCard } from '../types';

const STATES = ['Yeni', 'Öğreniliyor', 'Tekrar', 'Yeniden öğreniliyor'];
const RATINGS: { r: 1 | 2 | 3 | 4; label: string; color: string }[] = [
  { r: 1, label: 'Tekrar', color: colors.again },
  { r: 2, label: 'Zor', color: colors.hard },
  { r: 3, label: 'İyi', color: colors.good },
  { r: 4, label: 'Kolay', color: colors.indigo },
];

export default function StudyScreen() {
  const nav = useNavigation<any>();
  const { data, loading, error, reload } = useLoad(async () => (await api<StudyCard[]>('/v1/study/due?limit=50')) ?? [], [], false);
  const [queue, setQueue] = useState<StudyCard[]>([]);
  const [i, setI] = useState(0);
  const [shown, setShown] = useState(false);
  const [busy, setBusy] = useState(false);
  const [counts, setCounts] = useState<Record<number, number>>({ 1: 0, 2: 0, 3: 0, 4: 0 });
  const t0 = useRef(Date.now());

  useEffect(() => {
    if (data) { setQueue(data); setI(0); setShown(false); setCounts({ 1: 0, 2: 0, 3: 0, 4: 0 }); t0.current = Date.now(); }
  }, [data]);

  const rate = async (r: 1 | 2 | 3 | 4) => {
    const c = queue[i];
    setBusy(true);
    try {
      await api<ReviewResponse>('/v1/study/review', {
        method: 'POST',
        body: { card_id: c.id, rating: r, duration_ms: Date.now() - t0.current, reviewed_at: new Date().toISOString() },
      });
      setCounts((p) => ({ ...p, [r]: p[r] + 1 }));
      setI((n) => n + 1);
      setShown(false);
      t0.current = Date.now();
    } catch (e: any) {
      Alert.alert('Değerlendirme kaydedilemedi', e.message);
    } finally { setBusy(false); }
  };

  if (loading && !data) return <Screen><Loading /></Screen>;
  if (error) return <Screen><ErrorBox message={error} onRetry={reload} /></Screen>;

  if (queue.length === 0) {
    return (
      <Screen>
        <Empty title="Şu an çalışılacak kart yok" hint="Yeni kartlar eklediğinde veya bir kartın vakti geldiğinde burada görünür."
          action={{ label: 'Desteleri aç', onPress: () => nav.navigate('Decks') }} />
      </Screen>
    );
  }

  if (i >= queue.length) {
    const total = queue.length;
    return (
      <Screen>
        <View style={{ alignItems: 'center', marginTop: 48 }}>
          <Text style={{ fontFamily: serifJP, fontSize: 72, color: colors.indigo }}>完</Text>
          <Text style={{ fontSize: 22, fontWeight: '700', color: colors.ink, marginTop: 8 }}>Oturum bitti</Text>
          <Muted style={{ marginTop: 4 }}>{total} kart tekrar ettin.</Muted>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginTop: 20, justifyContent: 'center' }}>
            {RATINGS.map((x) => <Chip key={x.r} label={`${x.label} ${counts[x.r]}`} active color={x.color} />)}
          </View>
          <Btn label="Yeni oturum" onPress={reload} style={{ alignSelf: 'stretch', marginTop: 24 }} />
        </View>
      </Screen>
    );
  }

  const c = queue[i];
  const size = c.front.length <= 3 ? 76 : c.front.length <= 8 ? 46 : 28;

  return (
    <Screen>
      <View style={st.bar}><View style={[st.fill, { width: `${(i / queue.length) * 100}%` }]} /></View>
      <Muted style={{ marginTop: 8 }}>{i + 1} / {queue.length}</Muted>

      <Pressable onPress={() => setShown(true)} style={st.card}>
        <View style={st.cardTop}><Chip label={STATES[c.card_state?.state ?? 0]} active color={colors.blossom} /><Text style={st.cardHint}>GÜNLÜK PRATİK</Text></View>
        <Text style={[st.front, { fontSize: size, lineHeight: size * 1.3 }]}>{c.front}</Text>
        {shown ? (
          <Text style={st.back}>{c.back}</Text>
        ) : (
          <Muted style={{ position: 'absolute', bottom: 18 }}>Cevabı görmek için dokun</Muted>
        )}
      </Pressable>

      {shown ? (
        <View style={{ flexDirection: 'row', gap: 8 }}>
          {RATINGS.map((x) => (
            <Btn key={x.r} label={x.label} onPress={() => rate(x.r)} disabled={busy}
              style={{ flex: 1, backgroundColor: x.color, borderColor: x.color }} />
          ))}
        </View>
      ) : (
        <Btn label="Cevabı göster" onPress={() => setShown(true)} />
      )}
    </Screen>
  );
}

const st = StyleSheet.create({
  bar: { height: 7, backgroundColor: colors.line, borderRadius: 9, overflow: 'hidden' },
  fill: { height: 7, backgroundColor: colors.indigo, borderRadius: 9 },
  card: {
    flex: 1, marginVertical: 16, backgroundColor: colors.card, borderRadius: 26, borderWidth: 1,
    borderColor: colors.line, borderTopWidth: 5, borderTopColor: colors.blossom,
    alignItems: 'center', justifyContent: 'center', padding: 24,
    shadowColor: '#9D536E', shadowOffset: { width: 0, height: 6 }, shadowOpacity: 0.09, shadowRadius: 14, elevation: 3,
  },
  cardTop: { position: 'absolute', top: 12, left: 12, right: 12, flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  cardHint: { color: colors.muted, fontSize: 10, fontWeight: '800', letterSpacing: 1.3 },
  front: { fontFamily: serifJP, color: colors.ink, textAlign: 'center' },
  back: { fontSize: 20, color: colors.indigo, textAlign: 'center', marginTop: 28 },
});
