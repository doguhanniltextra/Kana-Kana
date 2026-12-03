import React from 'react';
import { FlatList, Text, View } from 'react-native';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Card, Empty, ErrorBox, Loading, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors } from '../theme';
import { Leaderboard } from '../types';

export default function LeaderboardScreen() {
  const { user } = useAuth();
  const { data, loading, error, reload } = useLoad(() => api<Leaderboard>('/v1/leaderboard/weekly'));
  if (loading && !data) return <Screen top={false}><Loading /></Screen>;
  if (error || !data) return <Screen top={false}><ErrorBox message={error ?? 'Veri yok'} onRetry={reload} /></Screen>;
  const rows = data.top100 ?? [];
  return (
    <Screen top={false}>
      <Muted>{data.week}{data.my_rank ? `  |  Senin sıran: ${data.my_rank.rank} (${data.my_rank.xp} XP)` : ''}</Muted>
      <FlatList
        style={{ marginTop: 12 }}
        data={rows}
        refreshing={loading}
        onRefresh={reload}
        keyExtractor={(r) => r.user_id}
        ListEmptyComponent={<Empty title="Bu hafta henüz XP yok" hint="Bir kart tekrar et ve sıralamaya gir." />}
        renderItem={({ item }) => {
          const me = item.user_id === user?.id;
          return (
            <Card style={{ flexDirection: 'row', alignItems: 'center', borderColor: me ? colors.indigo : colors.line, backgroundColor: me ? colors.tint : colors.card }}>
              <Text style={{ width: 36, fontSize: 18, fontWeight: '700', color: colors.indigo }}>{item.rank}</Text>
              <Text style={{ flex: 1, color: colors.ink, fontSize: 16 }}>{item.display_name}</Text>
              <Text style={{ color: colors.muted }}>{item.xp} XP</Text>
            </Card>
          );
        }}
      />
    </Screen>
  );
}
