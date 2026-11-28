package notify

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	notifyLockKey = "notify:lock"
	lockTTL       = 2 * time.Minute
	maxRecipients = 500
)

type messageSender interface {
	Send(context.Context, string, string, string) error
}

// Scheduler periodically dispatches review reminders for users whose local
// notification hour has arrived and who have at least one due review card.
type Scheduler struct {
	db     *pgxpool.Pool
	redis  *redis.Client
	sender messageSender
	logger *slog.Logger
	period time.Duration
}

func NewScheduler(db *pgxpool.Pool, rdb *redis.Client, sender messageSender, logger *slog.Logger) *Scheduler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{db: db, redis: rdb, sender: sender, logger: logger, period: time.Minute}
}

// Run checks for eligible users once a minute until ctx is canceled.
func (s *Scheduler) Run(ctx context.Context) error {
	if s.db == nil || s.redis == nil || s.sender == nil {
		return fmt.Errorf("notification scheduler requires database, Redis, and sender")
	}
	ticker := time.NewTicker(s.period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.DispatchOnce(ctx); err != nil && ctx.Err() == nil {
				s.logger.Error("notification dispatch failed", "error", err)
			}
		}
	}
}

// DispatchOnce performs one locked dispatch pass. It is exposed to support
// controlled invocation by operational tooling as well as the ticker loop.
func (s *Scheduler) DispatchOnce(ctx context.Context) error {
	lockValue := uuid.NewString()
	locked, err := s.redis.SetNX(ctx, notifyLockKey, lockValue, lockTTL).Result()
	if err != nil {
		return fmt.Errorf("acquire notification lock: %w", err)
	}
	if !locked {
		return nil
	}
	defer func() {
		// Do not remove a lock that expired and was acquired by another scheduler.
		if err := s.redis.Eval(context.Background(), `
			if redis.call("get", KEYS[1]) == ARGV[1] then
				return redis.call("del", KEYS[1])
			end
			return 0`, []string{notifyLockKey}, lockValue).Err(); err != nil {
			s.logger.Error("release notification lock failed", "error", err)
		}
	}()

	rows, err := s.db.Query(ctx, `
		SELECT u.id, u.fcm_token
		FROM users u
		WHERE u.notify_enabled = TRUE
		  AND NULLIF(BTRIM(u.fcm_token), '') IS NOT NULL
		  AND EXTRACT(HOUR FROM (NOW() AT TIME ZONE u.timezone))::INT = u.notify_hour
		  AND EXISTS (
			  SELECT 1 FROM card_states cs
			  WHERE cs.user_id = u.id AND cs.due_at <= NOW() AND cs.state > 0
		  )
		  AND NOT EXISTS (
			  SELECT 1 FROM notification_log nl
			  WHERE nl.user_id = u.id AND nl.sent_at >= NOW() - INTERVAL '23 hours'
		  )
		ORDER BY u.id
		LIMIT $1`, maxRecipients)
	if err != nil {
		return fmt.Errorf("query notification recipients: %w", err)
	}
	type recipient struct {
		id    uuid.UUID
		token string
	}
	users := make([]recipient, 0)
	for rows.Next() {
		var user recipient
		if err := rows.Scan(&user.id, &user.token); err != nil {
			rows.Close()
			return fmt.Errorf("scan notification recipient: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("read notification recipients: %w", err)
	}
	rows.Close()

	for _, user := range users {
		if err := s.sender.Send(ctx, user.token, "Review reminder", "You have cards ready to review."); err != nil {
			s.logger.Error("send review reminder failed", "user_id", user.id, "error", err)
			continue
		}
		if _, err := s.db.Exec(ctx, `INSERT INTO notification_log (user_id, type) VALUES ($1, 'review_reminder')`, user.id); err != nil {
			s.logger.Error("record review reminder failed", "user_id", user.id, "error", err)
		}
	}
	return nil
}
