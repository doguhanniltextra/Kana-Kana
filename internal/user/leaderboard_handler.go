package user

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	EndpointWeeklyLeaderboard = "/leaderboard/weekly"
	EndpointMyStreak          = "/me/streak"
)

type leaderboardReader interface {
	GetTopN(ctx context.Context, weekKey string, n int) []LeaderboardEntry
	GetUserRank(ctx context.Context, userID, weekKey string) (int, int)
	GetUserNeighbors(ctx context.Context, userID, weekKey string, radius int) []LeaderboardEntry
}

// LeaderboardHandler serves the authenticated user's weekly ranking and streak.
type LeaderboardHandler struct {
	pool        *pgxpool.Pool
	leaderboard leaderboardReader
	token       *TokenManager
}

func NewLeaderboardHandler(pool *pgxpool.Pool, leaderboard leaderboardReader, token *TokenManager) *LeaderboardHandler {
	return &LeaderboardHandler{pool: pool, leaderboard: leaderboard, token: token}
}

func (h *LeaderboardHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(protected chi.Router) {
		protected.Use(AuthMiddleware(h.token))
		protected.Get(EndpointWeeklyLeaderboard, h.weekly)
		protected.Get(EndpointMyStreak, h.myStreak)
	})
}

type rankSummary struct {
	Rank int `json:"rank"`
	XP   int `json:"xp"`
}

type weeklyLeaderboardResponse struct {
	Week      string             `json:"week"`
	Top100    []LeaderboardEntry `json:"top100"`
	MyRank    rankSummary        `json:"my_rank"`
	Neighbors []LeaderboardEntry `json:"neighbors"`
}

func (h *LeaderboardHandler) weekly(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	week := WeekKey(time.Now().UTC())
	top := h.leaderboard.GetTopN(r.Context(), week, 100)
	rank, xp := h.leaderboard.GetUserRank(r.Context(), userID.String(), week)
	neighbors := h.leaderboard.GetUserNeighbors(r.Context(), userID.String(), week, 5)
	entries := make([]LeaderboardEntry, 0, len(top)+len(neighbors))
	entries = append(entries, top...)
	entries = append(entries, neighbors...)
	if err := h.addDisplayNames(r, entries); err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, weeklyLeaderboardResponse{
		Week: week, Top100: top, MyRank: rankSummary{Rank: rank, XP: xp}, Neighbors: neighbors,
	})
}

func (h *LeaderboardHandler) addDisplayNames(r *http.Request, entries []LeaderboardEntry) error {
	ids := make([]uuid.UUID, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if _, ok := seen[entry.UserID]; ok {
			continue
		}
		id, err := uuid.Parse(entry.UserID)
		if err != nil {
			continue
		}
		seen[entry.UserID] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := h.pool.Query(r.Context(), `SELECT id, display_name FROM users WHERE id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	names := make(map[string]string, len(ids))
	for rows.Next() {
		var id uuid.UUID
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		names[id.String()] = name
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range entries {
		entries[i].DisplayName = names[entries[i].UserID]
	}
	return nil
}

type streakResponse struct {
	Current      int        `json:"current"`
	Longest      int        `json:"longest"`
	LastReviewAt *time.Time `json:"last_review_at"`
}

func (h *LeaderboardHandler) myStreak(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var response streakResponse
	err := h.pool.QueryRow(r.Context(), `SELECT current_streak, longest_streak, last_review_at FROM user_stats WHERE user_id = $1`, userID).
		Scan(&response.Current, &response.Longest, &response.LastReviewAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusOK, streakResponse{})
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, response)
}
