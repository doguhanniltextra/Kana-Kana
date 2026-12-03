import React, { useState } from 'react';
import { FlatList, Switch, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { api } from '../api/client';
import { Btn, Card, Chip, Empty, ErrorBox, Field, H1, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors } from '../theme';
import { Deck } from '../types';

export function DeckForm({ initial, submitLabel, onSubmit, onCancel }: {
  initial?: Partial<Deck>; submitLabel: string;
  onSubmit: (v: { name: string; description: string; is_public: boolean }) => Promise<void>; onCancel: () => void;
}) {
  const [name, setName] = useState(initial?.name ?? '');
  const [description, setDescription] = useState(initial?.description ?? '');
  const [isPublic, setPublic] = useState(initial?.is_public ?? false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const go = async () => {
    setBusy(true); setErr(null);
    try { await onSubmit({ name: name.trim(), description: description.trim(), is_public: isPublic }); }
    catch (e: any) { setErr(e.message); } finally { setBusy(false); }
  };
  return (
    <Card>
      <Field label="Deste adı" value={name} onChangeText={setName} placeholder="JLPT N5" />
      <Field label="Açıklama (isteğe bağlı)" value={description} onChangeText={setDescription} />
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 14 }}>
        <Text style={{ color: colors.ink }}>Herkese açık</Text>
        <Switch value={isPublic} onValueChange={setPublic} trackColor={{ true: colors.indigo }} />
      </View>
      {err ? <ErrorBox message={err} /> : null}
      <View style={{ flexDirection: 'row', gap: 8 }}>
        <Btn label="Vazgeç" kind="ghost" onPress={onCancel} style={{ flex: 1 }} />
        <Btn label={submitLabel} onPress={go} busy={busy} disabled={!name.trim()} style={{ flex: 1 }} />
      </View>
    </Card>
  );
}

export default function DecksScreen() {
  const nav = useNavigation<any>();
  const { data, loading, error, reload } = useLoad(async () => (await api<Deck[]>('/v1/decks')) ?? []);
  const [creating, setCreating] = useState(false);

  return (
    <Screen>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <H1>Desteler</H1>
        {!creating ? <Btn label="Yeni deste" kind="ghost" onPress={() => setCreating(true)} /> : null}
      </View>
      {creating ? (
        <DeckForm submitLabel="Deste oluştur" onCancel={() => setCreating(false)}
          onSubmit={async (v) => {
            await api('/v1/decks', { method: 'POST', body: { name: v.name, description: v.description || undefined, is_public: v.is_public } });
            setCreating(false); reload();
          }} />
      ) : null}
      {error ? <ErrorBox message={error} onRetry={reload} /> : null}
      {loading && !data ? <Loading /> : (
        <FlatList
          data={data ?? []}
          keyExtractor={(d) => d.id}
          refreshing={loading}
          onRefresh={reload}
          ListEmptyComponent={!error ? <Empty title="Henüz deste yok" hint="İlk destende kartlarını biriktirmeye başla." /> : undefined}
          renderItem={({ item }) => (
            <Card onPress={() => nav.navigate('Deck', { deck: item })}>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
                <Text style={{ fontSize: 18, fontWeight: '600', color: colors.ink, flex: 1 }}>{item.name}</Text>
                {item.is_public ? <Chip label="Açık" /> : null}
              </View>
              {item.description ? <Muted style={{ marginTop: 4 }}>{item.description}</Muted> : null}
            </Card>
          )}
        />
      )}
    </Screen>
  );
}
