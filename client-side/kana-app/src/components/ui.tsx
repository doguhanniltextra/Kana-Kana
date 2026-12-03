import React from 'react';
import {
  ActivityIndicator, Pressable, ScrollView, StyleProp, StyleSheet, Text, TextInput,
  TextInputProps, View, ViewStyle,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { colors, serifJP } from '../theme';

export function Screen({ children, top = true, scroll = false }: { children: React.ReactNode; top?: boolean; scroll?: boolean }) {
  return (
    <SafeAreaView edges={top ? ['top'] : []} style={s.screen}>
      {scroll ? (
        <ScrollView contentContainerStyle={s.pad} keyboardShouldPersistTaps="handled">{children}</ScrollView>
      ) : (
        <View style={[s.pad, { flex: 1 }]}>{children}</View>
      )}
    </SafeAreaView>
  );
}

export const H1 = ({ children }: { children: React.ReactNode }) => <Text style={s.h1}>{children}</Text>;
export const H2 = ({ children }: { children: React.ReactNode }) => <Text style={s.h2}>{children}</Text>;
export const Muted = ({ children, style }: { children: React.ReactNode; style?: any }) => (
  <Text style={[s.muted, style]}>{children}</Text>
);

export function Card({ children, style, onPress }: { children: React.ReactNode; style?: StyleProp<ViewStyle>; onPress?: () => void }) {
  if (onPress) {
    return <Pressable onPress={onPress} style={({ pressed }) => [s.card, pressed && s.cardPressed, style]}>{children}</Pressable>;
  }
  return <View style={[s.card, style]}>{children}</View>;
}

type BtnKind = 'primary' | 'ghost' | 'danger';
export function Btn({ label, onPress, kind = 'primary', disabled, busy, style }: {
  label: string; onPress: () => void; kind?: BtnKind; disabled?: boolean; busy?: boolean; style?: StyleProp<ViewStyle>;
}) {
  const bg = kind === 'primary' ? colors.indigo : 'transparent';
  const fg = kind === 'primary' ? '#fff' : kind === 'danger' ? colors.again : colors.indigo;
  const border = kind === 'primary' ? colors.indigo : kind === 'danger' ? colors.again : colors.line;
  return (
    <Pressable
      onPress={onPress}
      disabled={disabled || busy}
      style={({ pressed }) => [s.btn, { backgroundColor: bg, borderColor: border, opacity: disabled ? 0.4 : pressed ? 0.84 : 1 }, pressed && kind === 'primary' ? s.btnPressed : null, style]}
    >
      {busy ? <ActivityIndicator color={fg} /> : <Text style={[s.btnText, { color: fg }]}>{label}</Text>}
    </Pressable>
  );
}

export function Chip({ label, active, onPress, color = colors.indigo }: { label: string; active?: boolean; onPress?: () => void; color?: string }) {
  return (
    <Pressable
      onPress={onPress}
      disabled={!onPress}
      style={[s.chip, active ? { backgroundColor: color, borderColor: color } : null]}
    >
      <Text style={[s.chipText, active ? { color: '#fff' } : null]}>{label}</Text>
    </Pressable>
  );
}

export function Field({ label, ...props }: TextInputProps & { label?: string }) {
  return (
    <View style={{ marginBottom: 14 }}>
      {label ? <Text style={s.label}>{label}</Text> : null}
      <TextInput placeholderTextColor={colors.muted} {...props} style={[s.input, props.multiline && { minHeight: 110, textAlignVertical: 'top' }, props.style]} />
    </View>
  );
}

export const Loading = () => <ActivityIndicator style={{ marginTop: 40 }} color={colors.indigo} />;

export function ErrorBox({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <View style={s.error}>
      <Text style={{ color: colors.again, marginBottom: onRetry ? 8 : 0 }}>{message}</Text>
      {onRetry ? <Btn label="Tekrar dene" kind="ghost" onPress={onRetry} /> : null}
    </View>
  );
}

export function Empty({ title, hint, action }: { title: string; hint?: string; action?: { label: string; onPress: () => void } }) {
  return (
    <View style={s.empty}>
      <View style={s.emptyFlower}><Text style={s.emptyGlyph}>桜</Text></View>
      <Text style={[s.h2, { marginTop: 18, textAlign: 'center' }]}>{title}</Text>
      {hint ? <Muted style={{ textAlign: 'center', marginTop: 7, lineHeight: 21 }}>{hint}</Muted> : null}
      {action ? <Btn label={action.label} onPress={action.onPress} style={{ marginTop: 16, alignSelf: 'stretch' }} /> : null}
    </View>
  );
}

const s = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.paper },
  pad: { padding: 20, paddingBottom: 40 },
  h1: { fontSize: 29, fontWeight: '800', color: colors.ink, marginBottom: 14, letterSpacing: -0.5 },
  h2: { fontSize: 18, fontWeight: '700', color: colors.ink },
  muted: { fontSize: 14, color: colors.muted },
  card: { backgroundColor: colors.card, borderRadius: 20, borderWidth: 1, borderColor: colors.line, padding: 17, marginBottom: 14, shadowColor: '#9D536E', shadowOffset: { width: 0, height: 4 }, shadowOpacity: 0.07, shadowRadius: 10, elevation: 2 },
  cardPressed: { opacity: 0.82, transform: [{ scale: 0.99 }] },
  btn: { minHeight: 50, borderRadius: 15, borderWidth: 1, alignItems: 'center', justifyContent: 'center', paddingHorizontal: 16 },
  btnPressed: { transform: [{ translateY: 1 }] },
  btnText: { fontSize: 16, fontWeight: '700' },
  chip: { borderWidth: 1, borderColor: colors.line, borderRadius: 999, paddingHorizontal: 13, paddingVertical: 7, marginRight: 8, marginBottom: 8, backgroundColor: colors.card },
  chipText: { fontSize: 13, color: colors.ink, fontWeight: '600' },
  label: { fontSize: 13, color: colors.muted, marginBottom: 6 },
  input: { backgroundColor: colors.card, borderWidth: 1, borderColor: colors.line, borderRadius: 15, paddingHorizontal: 15, paddingVertical: 13, fontSize: 16, color: colors.ink },
  error: { backgroundColor: '#FBECEC', borderRadius: 10, padding: 12, marginVertical: 10 },
  empty: { alignItems: 'center', paddingVertical: 48, paddingHorizontal: 18 },
  emptyFlower: { width: 88, height: 88, borderRadius: 30, backgroundColor: '#FCE8EF', alignItems: 'center', justifyContent: 'center', transform: [{ rotate: '-6deg' }] },
  emptyGlyph: { fontFamily: serifJP, fontSize: 42, color: colors.indigo },
});
