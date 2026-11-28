package search

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/meilisearch/meilisearch-go"
)

const indexBatchSize = 5000

// Indexer manages Meilisearch index configuration and document ingestion.
type Indexer struct {
	client *Client
}

// NewIndexer creates a new Indexer.
func NewIndexer(client *Client) *Indexer {
	return &Indexer{client: client}
}

// EnsureSettings configures searchable, filterable, and ranking rules for the dictionary index.
func (i *Indexer) EnsureSettings(ctx context.Context) error {
	idx := i.client.DictionaryIndex()
	settings := &meilisearch.Settings{
		SearchableAttributes: []string{
			"surface",
			"reading_kana",
			"reading_roma",
			"meanings",
		},
		FilterableAttributes: []string{
			"jlpt_level",
			"is_common",
		},
		RankingRules: []string{
			"words",
			"typo",
			"proximity",
			"attribute",
			"is_common:desc",
		},
	}

	if _, err := idx.UpdateSettings(ctx, settings); err != nil {
		return fmt.Errorf("update meilisearch settings: %w", err)
	}
	return nil
}

// IndexDictEntry indexes or updates a single dictionary entry.
func (i *Indexer) IndexDictEntry(ctx context.Context, entry DictDocument) error {
	pk := "id"
	_, err := i.client.DictionaryIndex().AddDocuments(ctx, []DictDocument{entry}, &meilisearch.DocumentOptions{
		PrimaryKey: &pk,
	})
	if err != nil {
		return fmt.Errorf("index dict entry: %w", err)
	}
	return nil
}

// BulkIndex indexes dictionary entries in batches.
func (i *Indexer) BulkIndex(ctx context.Context, entries []DictDocument) error {
	if len(entries) == 0 {
		return nil
	}

	pk := "id"
	_, err := i.client.DictionaryIndex().AddDocumentsInBatches(ctx, entries, indexBatchSize, &meilisearch.DocumentOptions{
		PrimaryKey: &pk,
	})
	if err != nil {
		return fmt.Errorf("bulk index dict entries: %w", err)
	}
	return nil
}

// SyncFromPostgres streams all dict_entries from PostgreSQL into Meilisearch.
func (i *Indexer) SyncFromPostgres(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	if err := i.EnsureSettings(ctx); err != nil {
		return 0, err
	}

	const query = `
		SELECT id, surface, reading_kana, reading_roma, pos, meanings, jlpt_level, is_common
		FROM dict_entries
		ORDER BY id
	`
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("query dict_entries: %w", err)
	}
	defer rows.Close()

	batch := make([]DictDocument, 0, indexBatchSize)
	total := 0

	for rows.Next() {
		var doc DictDocument
		if err := rows.Scan(
			&doc.ID,
			&doc.Surface,
			&doc.ReadingKana,
			&doc.ReadingRoma,
			&doc.POS,
			&doc.Meanings,
			&doc.JLPTLevel,
			&doc.IsCommon,
		); err != nil {
			return total, fmt.Errorf("scan dict_entry: %w", err)
		}

		batch = append(batch, doc)
		if len(batch) >= indexBatchSize {
			if err := i.BulkIndex(ctx, batch); err != nil {
				return total, err
			}
			total += len(batch)
			batch = batch[:0]
		}
	}

	if err := rows.Err(); err != nil {
		return total, fmt.Errorf("iterate dict_entries: %w", err)
	}

	if len(batch) > 0 {
		if err := i.BulkIndex(ctx, batch); err != nil {
			return total, err
		}
		total += len(batch)
	}

	return total, nil
}
