export type User = {
  id: string; email: string; display_name: string; avatar_url?: string;
  timezone: string; target_jlpt: number | null; daily_new_cards: number;
  notify_enabled: boolean; notify_hour: number; created_at: string; updated_at: string;
};
export type AuthResponse = { user: User; access_token: string; refresh_token: string; expires_in: number };
export type Stats = {
  total_xp: number; current_streak: number; longest_streak: number; last_review_at: string | null;
  total_cards: number; due_cards: number; learned_cards: number;
};
export type LeaderRow = { user_id: string; display_name: string; xp: number; rank: number };
export type Leaderboard = { week: string; top100: LeaderRow[] | null; my_rank: { rank: number; xp: number } | null; neighbors: LeaderRow[] | null };
export type Deck = { id: string; name: string; description?: string | null; is_public: boolean };
export type Card = { id: string; deck_id: string; front: string; back: string; media_url?: string | null };
export type CardState = { state: number; due_at: string; reps: number; lapses: number; stability: number; difficulty: number };
export type StudyCard = Card & { card_state: CardState };
export type ReviewResponse = { card_state: CardState; next_due: string };
export type Kanji = {
  id: string; character: string; meanings: string[] | null; on_readings: string[] | null;
  kun_readings: string[] | null; jlpt_level: number | null; stroke_count: number; grade: number | null;
};
export type Token = {
  surface: string; reading: string; romaji: string; base_form: string; pos: string;
  jlpt: number | null; dict_entry_id: string | null; known: boolean; furigana: string;
};
export type AnalyzeResponse = { tokens: Token[] | null; unknown_count: number; jlpt_breakdown: Record<string, number> | null };
