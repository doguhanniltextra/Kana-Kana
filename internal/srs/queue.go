package srs

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// DueQueue manages per-user scheduled card IDs ordered by due timestamp.
type DueQueue interface {
	Push(ctx context.Context, userID, cardID uuid.UUID, dueAt time.Time) error
	PushBatch(ctx context.Context, userID uuid.UUID, items []DueItem) error
	PopDue(ctx context.Context, userID uuid.UUID, now time.Time, limit int64) ([]uuid.UUID, error)
	Remove(ctx context.Context, userID, cardID uuid.UUID) error
	Size(ctx context.Context, userID uuid.UUID) (int64, error)
}

// RedisDueQueue implements DueQueue using a Redis Sorted Set per user.
type RedisDueQueue struct {
	rdb *redis.Client
}

// NewRedisDueQueue creates a new RedisDueQueue.
func NewRedisDueQueue(rdb *redis.Client) *RedisDueQueue {
	return &RedisDueQueue{rdb: rdb}
}

func dueQueueKey(userID uuid.UUID) string {
	return "due_queue:" + userID.String()
}

// Push adds or updates a card's due timestamp in the user's sorted set.
func (q *RedisDueQueue) Push(ctx context.Context, userID, cardID uuid.UUID, dueAt time.Time) error {
	return q.rdb.ZAdd(ctx, dueQueueKey(userID), redis.Z{
		Score:  float64(dueAt.Unix()),
		Member: cardID.String(),
	}).Err()
}

// PushBatch inserts or updates multiple due items in a single ZADD command.
func (q *RedisDueQueue) PushBatch(ctx context.Context, userID uuid.UUID, items []DueItem) error {
	if len(items) == 0 {
		return nil
	}

	members := make([]redis.Z, len(items))
	for i, item := range items {
		members[i] = redis.Z{
			Score:  float64(item.DueAt.Unix()),
			Member: item.CardID.String(),
		}
	}

	return q.rdb.ZAdd(ctx, dueQueueKey(userID), members...).Err()
}

// PopDue returns up to limit card IDs whose due timestamp is <= now, ordered earliest first.
func (q *RedisDueQueue) PopDue(ctx context.Context, userID uuid.UUID, now time.Time, limit int64) ([]uuid.UUID, error) {
	if limit <= 0 {
		return nil, nil
	}

	vals, err := q.rdb.ZRangeByScore(ctx, dueQueueKey(userID), &redis.ZRangeBy{
		Min:    "-inf",
		Max:    strconv.FormatInt(now.Unix(), 10),
		Offset: 0,
		Count:  limit,
	}).Result()
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(vals))
	for _, v := range vals {
		id, err := uuid.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("parse card id %q from due queue: %w", v, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// Remove deletes a card from the user's due queue.
func (q *RedisDueQueue) Remove(ctx context.Context, userID, cardID uuid.UUID) error {
	return q.rdb.ZRem(ctx, dueQueueKey(userID), cardID.String()).Err()
}

// Size returns the total number of cards in the user's due queue.
func (q *RedisDueQueue) Size(ctx context.Context, userID uuid.UUID) (int64, error) {
	return q.rdb.ZCard(ctx, dueQueueKey(userID)).Result()
}
