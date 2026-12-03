// /v1/dictionary/search Meilisearch belge alanlarını ekran modeline dönüştürür.
const pick = (o: any, keys: string[]) => {
  for (const k of keys) if (o?.[k] !== undefined && o?.[k] !== null) return o[k];
  return undefined;
};

const asStrings = (v: any, inner: string[]): string[] => {
  if (v == null) return [];
  const arr = Array.isArray(v) ? v : [v];
  return arr
    .map((x) => (typeof x === 'string' ? x : (pick(x, inner) as string | undefined)))
    .filter((x): x is string => typeof x === 'string' && x.length > 0);
};

const senseLine = (s: any): string => {
  if (typeof s === 'string') return s;
  const g = pick(s, ['glosses', 'gloss', 'meanings', 'definitions']);
  return asStrings(g, ['text', 'value', 'gloss']).join('; ');
};

export type EntryView = {
  id?: string; kanji: string[]; readings: string[]; senses: string[];
  pos: string[]; jlpt?: number; common?: boolean;
};

export function normalizeEntry(e: any): EntryView {
  const sensesRaw = pick(e, ['senses', 'sense', 'meanings', 'glosses', 'gloss']);
  const list = Array.isArray(sensesRaw) ? sensesRaw : sensesRaw ? [sensesRaw] : [];
  const pos = list.flatMap((s: any) => asStrings(pick(s, ['pos', 'part_of_speech']), ['text']));
  return {
    id: pick(e, ['id', 'entry_id']),
    // API documents use `surface` for the written headword and `reading_kana`
    // for its kana reading. Keep the older aliases for other payload shapes.
    kanji: asStrings(pick(e, ['surface', 'kanji', 'kanji_elements', 'keb', 'writings', 'kanji_forms']), ['keb', 'text', 'value', 'kanji']),
    readings: asStrings(pick(e, ['reading_kana', 'readings', 'reading_elements', 'reb', 'kana', 'kana_forms']), ['reb', 'text', 'value', 'reading']),
    senses: list.map(senseLine).filter(Boolean),
    pos: Array.from(new Set(pos)),
    jlpt: pick(e, ['jlpt', 'jlpt_level']),
    common: pick(e, ['common', 'is_common']),
  };
}
