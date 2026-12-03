import { Platform } from 'react-native';

export const colors = {
  ink: '#34263D',
  indigo: '#C74770',
  paper: '#FFF7F8',
  card: '#FFFFFF',
  line: '#F0DDE4',
  muted: '#887786',
  tint: '#FCE8EF',
  good: '#398766',
  hard: '#D18A38',
  again: '#D64D5B',
  blossom: '#F4A9BD',
  leaf: '#6A9F76',
};

// Kana/kanji için Mincho (serif) yüz; arayüz metni sistem fontu
export const serifJP = Platform.select({
  ios: 'Hiragino Mincho ProN',
  android: 'serif',
  default: 'serif',
}) as string;

export const KANJI_RE = /[\u4e00-\u9faf\u3400-\u4dbf]/;
export const JLPT_LEVELS = [5, 4, 3, 2, 1];
