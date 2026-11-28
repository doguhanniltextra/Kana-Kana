package content

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ParseAndImportKanjidic streams KANJIDIC2 XML characters and bulk-inserts them into kanji.
func ParseAndImportKanjidic(ctx context.Context, r io.Reader, pool *pgxpool.Pool) (int, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = false

	batch := make([]KanjiEntry, 0, importBatchSize)
	total := 0

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return total, fmt.Errorf("decode kanjidic token: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "character" {
			continue
		}

		var raw kanjidicXMLCharacter
		if err := dec.DecodeElement(&raw, &se); err != nil {
			return total, fmt.Errorf("decode kanjidic character: %w", err)
		}

		entry, ok := normalizeKanjiEntry(raw)
		if !ok {
			continue
		}

		batch = append(batch, entry)
		if len(batch) >= importBatchSize {
			if err := insertKanjiBatch(ctx, pool, batch); err != nil {
				return total, err
			}
			total += len(batch)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := insertKanjiBatch(ctx, pool, batch); err != nil {
			return total, err
		}
		total += len(batch)
	}

	return total, nil
}

func normalizeKanjiEntry(raw kanjidicXMLCharacter) (KanjiEntry, bool) {
	ch := strings.TrimSpace(raw.Literal)
	if ch == "" {
		return KanjiEntry{}, false
	}

	var onReadings, kunReadings, meanings []string
	for _, grp := range raw.ReadingMeaning.RMGroup {
		for _, rd := range grp.Readings {
			val := strings.TrimSpace(rd.Value)
			if val == "" {
				continue
			}
			switch rd.Type {
			case "ja_on":
				onReadings = append(onReadings, val)
			case "ja_kun":
				kunReadings = append(kunReadings, val)
			}
		}
		for _, m := range grp.Meanings {
			if m.Lang != "" {
				continue
			}
			if val := strings.TrimSpace(m.Value); val != "" {
				meanings = append(meanings, val)
			}
		}
	}

	if len(meanings) == 0 {
		meanings = []string{}
	}

	return KanjiEntry{
		Character:   ch,
		Meanings:    meanings,
		OnReadings:  onReadings,
		KunReadings: kunReadings,
		JLPTLevel:   raw.Misc.JLPT,
		StrokeCount: raw.Misc.StrokeCount,
		Grade:       raw.Misc.Grade,
	}, true
}

func insertKanjiBatch(ctx context.Context, pool *pgxpool.Pool, entries []KanjiEntry) error {
	b := &pgx.Batch{}
	const query = `
		INSERT INTO kanji (character, meanings, on_readings, kun_readings, jlpt_level, stroke_count, grade)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (character) DO NOTHING
	`
	for _, e := range entries {
		b.Queue(query, e.Character, e.Meanings, e.OnReadings, e.KunReadings, e.JLPTLevel, e.StrokeCount, e.Grade)
	}

	br := pool.SendBatch(ctx, b)
	defer func() {
		_ = br.Close()
	}()

	for range entries {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("batch insert kanji: %w", err)
		}
	}
	return nil
}
