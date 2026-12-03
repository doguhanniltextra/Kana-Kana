import React, { useState } from 'react';
import { Alert, FlatList, Pressable, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useNavigation, useRoute } from '@react-navigation/native';
import { api } from '../api/client';
import { Btn, Card, Empty, ErrorBox, Field, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors, serifJP } from '../theme';
import { Card as CardT, Deck } from '../types';
import { DeckForm } from './DecksScreen';

export default function DeckDetailScreen() {
  const nav = useNavigation<any>();
  const route = useRoute<any>();
  const [deck, setDeck] = useState<Deck>(route.params.deck);
  const base = `/v1/decks/${deck.id}`;
  const { data, loading, error, reload } = useLoad(async () => (await api<CardT[]>(`${base}/cards`)) ?? [], [deck.id]);

  const [editingDeck, setEditingDeck] = useState(false);
  const [form, setForm] = useState<{ id?: string; front: string; back: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const [formErr, setFormErr] = useState<string | null>(null);

  const saveCard = async () => {
    if (!form) return;
    setBusy(true); setFormErr(null);
    try {
      const body = { front: form.front.trim(), back: form.back.trim(), media_url: null };
      if (form.id) await api(`${base}/cards/${form.id}`, { method: 'PUT', body });
      else await api(`${base}/cards`, { method: 'POST', body });
      setForm(null); reload();
    } catch (e: any) { setFormErr(e.message); } finally { setBusy(false); }
  };

  const confirm = (title: string, msg: string, run: () => Promise<void>) =>
    Alert.alert(title, msg, [
      { text: 'Vazgeç', style: 'cancel' },
      { text: 'Onayla', style: 'destructive', onPress: () => run().catch((e) => Alert.alert('Hata', e.message)) },
    ]);

  const header = (
    <View>
      {editingDeck ? (
        <DeckForm initial={deck} submitLabel="Kaydet" onCancel={() => setEditingDeck(false)}
          onSubmit={async (v) => {
            const d = await api<Deck>(`/v1/decks/${deck.id}`, { method: 'PUT', body: { name: v.name, description: v.description || undefined, is_public: v.is_public } });
            setDeck(d ?? { ...deck, ...v }); setEditingDeck(false);
            nav.setOptions({ title: v.name });
          }} />
      ) : (
        <View style={{ flexDirection: 'row', gap: 8, marginBottom: 12 }}>
          <Btn label="Kart ekle" onPress={() => setForm({ front: '', back: '' })} style={{ flex: 1 }} />
          <Btn label="Düzenle" kind="ghost" onPress={() => setEditingDeck(true)} />
          <Btn label="Sil" kind="danger" onPress={() => confirm('Deste silinsin mi?', 'Destedeki tüm kartlar da silinir.', async () => {
            await api(`/v1/decks/${deck.id}`, { method: 'DELETE' }); nav.goBack();
          })} />
        </View>
      )}
      {form ? (
        <Card>
          <Field label="Ön yüz" value={form.front} onChangeText={(t) => setForm({ ...form, front: t })} placeholder="食べる" autoFocus />
          <Field label="Arka yüz" value={form.back} onChangeText={(t) => setForm({ ...form, back: t })} placeholder="yemek (たべる)" />
          {formErr ? <ErrorBox message={formErr} /> : null}
          <View style={{ flexDirection: 'row', gap: 8 }}>
            <Btn label="Vazgeç" kind="ghost" onPress={() => setForm(null)} style={{ flex: 1 }} />
            <Btn label={form.id ? 'Kartı kaydet' : 'Kartı ekle'} onPress={saveCard} busy={busy} disabled={!form.front.trim() || !form.back.trim()} style={{ flex: 1 }} />
          </View>
        </Card>
      ) : null}
      {error ? <ErrorBox message={error} onRetry={reload} /> : null}
    </View>
  );

  return (
    <Screen top={false}>
      {loading && !data ? <Loading /> : (
        <FlatList
          data={data ?? []}
          keyExtractor={(c) => c.id}
          refreshing={loading}
          onRefresh={reload}
          ListHeaderComponent={header}
          ListEmptyComponent={!error ? <Empty title="Bu destede kart yok" hint="İlk kartını ekle; yarın çalışma kuyruğunda görünür." /> : undefined}
          renderItem={({ item }) => (
            <Card>
              <View style={{ flexDirection: 'row', alignItems: 'center' }}>
                <View style={{ flex: 1 }}>
                  <Text style={{ fontFamily: serifJP, fontSize: 24, color: colors.ink }}>{item.front}</Text>
                  <Muted>{item.back}</Muted>
                </View>
                <Pressable hitSlop={8} onPress={() => setForm({ id: item.id, front: item.front, back: item.back })} style={{ padding: 8 }}>
                  <Ionicons name="create-outline" size={20} color={colors.indigo} />
                </Pressable>
                <Pressable hitSlop={8} style={{ padding: 8 }} onPress={() => confirm('İlerleme sıfırlansın mı?', 'Kart yeniden "Yeni" durumuna döner.', async () => {
                  await api(`${base}/cards/${item.id}/reset`, { method: 'POST' });
                })}>
                  <Ionicons name="refresh-outline" size={20} color={colors.hard} />
                </Pressable>
                <Pressable hitSlop={8} style={{ padding: 8 }} onPress={() => confirm('Kart silinsin mi?', item.front, async () => {
                  await api(`${base}/cards/${item.id}`, { method: 'DELETE' }); reload();
                })}>
                  <Ionicons name="trash-outline" size={20} color={colors.again} />
                </Pressable>
              </View>
            </Card>
          )}
        />
      )}
    </Screen>
  );
}
