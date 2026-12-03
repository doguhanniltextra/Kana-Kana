import React, { useEffect, useState } from 'react';
import { Alert, Switch, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Btn, Card, Chip, ErrorBox, Field, H1, H2, Muted, Screen } from '../components/ui';
import { useLoad } from '../hooks';
import { colors, JLPT_LEVELS, serifJP } from '../theme';
import { Stats, User } from '../types';

export default function ProfileScreen() {
  const nav = useNavigation<any>();
  const { user, setUser, signOut } = useAuth();
  const { data: stats, error: statsErr } = useLoad(() => api<Stats>('/v1/me/stats'));

  const [name, setName] = useState('');
  const [tz, setTz] = useState('');
  const [jlpt, setJlpt] = useState<number | null>(null);
  const [daily, setDaily] = useState('20');
  const [notify, setNotify] = useState(false);
  const [hour, setHour] = useState('20');
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    if (!user) return;
    setName(user.display_name); setTz(user.timezone); setJlpt(user.target_jlpt);
    setDaily(String(user.daily_new_cards)); setNotify(user.notify_enabled); setHour(String(user.notify_hour));
  }, [user]);

  const save = async () => {
    const d = parseInt(daily, 10), h = parseInt(hour, 10);
    if (!(d >= 1 && d <= 200)) return setErr('Günlük yeni kart 1 ile 200 arasında olmalı.');
    if (!(h >= 0 && h <= 23)) return setErr('Bildirim saati 0 ile 23 arasında olmalı.');
    setBusy(true); setErr(null);
    try {
      const u = await api<User>('/v1/me', { method: 'PUT', body: {
        display_name: name.trim(), timezone: tz.trim(), target_jlpt: jlpt, daily_new_cards: d, notify_enabled: notify, notify_hour: h,
      } });
      setUser(u);
      Alert.alert('Kaydedildi');
    } catch (e: any) { setErr(e.message); } finally { setBusy(false); }
  };

  const deviceTz = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const cell = (label: string, value: number | string) => (
    <View style={{ width: '33.33%', paddingVertical: 8 }}>
      <Text style={{ fontSize: 22, fontWeight: '700', color: colors.ink }}>{value}</Text>
      <Muted>{label}</Muted>
    </View>
  );

  return (
    <Screen scroll>
      <H1>Profil</H1>
      <Muted style={{ marginBottom: 12 }}>{user?.email}</Muted>

      {statsErr ? <ErrorBox message={statsErr} /> : null}
      {stats ? (
        <Card>
          <View style={{ flexDirection: 'row', alignItems: 'baseline', marginBottom: 8 }}>
            <Text style={{ fontFamily: serifJP, fontSize: 56, color: colors.indigo }}>{stats.current_streak}</Text>
            <Text style={{ fontSize: 16, color: colors.ink, marginLeft: 8 }}>günlük seri (en uzun: {stats.longest_streak})</Text>
          </View>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap' }}>
            {cell('XP', stats.total_xp)}{cell('Bugün', stats.due_cards)}{cell('Öğrenilen', stats.learned_cards)}
          </View>
          <Btn label="Haftalık sıralama" kind="ghost" onPress={() => nav.navigate('Leaderboard')} style={{ marginTop: 8 }} />
        </Card>
      ) : null}

      <Card>
        <H2>Ayarlar</H2>
        <View style={{ height: 12 }} />
        <Field label="Görünen ad" value={name} onChangeText={setName} />
        <Field label="Saat dilimi (IANA)" value={tz} onChangeText={setTz} autoCapitalize="none" />
        {deviceTz && deviceTz !== tz ? <Btn label={`Cihaz saat dilimini kullan (${deviceTz})`} kind="ghost" onPress={() => setTz(deviceTz)} style={{ marginBottom: 14 }} /> : null}
        <Muted style={{ marginBottom: 6 }}>Hedef JLPT seviyesi</Muted>
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginBottom: 6 }}>
          <Chip label="Yok" active={jlpt === null} onPress={() => setJlpt(null)} />
          {JLPT_LEVELS.map((n) => <Chip key={n} label={`N${n}`} active={jlpt === n} onPress={() => setJlpt(n)} />)}
        </View>
        <Field label="Günlük yeni kart (1-200)" value={daily} onChangeText={setDaily} keyboardType="number-pad" />
        <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14 }}>
          <Text style={{ color: colors.ink }}>Hatırlatma bildirimi</Text>
          <Switch value={notify} onValueChange={setNotify} trackColor={{ true: colors.indigo }} />
        </View>
        {notify ? <Field label="Bildirim saati (0-23)" value={hour} onChangeText={setHour} keyboardType="number-pad" /> : null}
        {err ? <ErrorBox message={err} /> : null}
        <Btn label="Ayarları kaydet" onPress={save} busy={busy} />
      </Card>

      <Btn label="Çıkış yap" kind="danger" onPress={signOut} />
    </Screen>
  );
}
