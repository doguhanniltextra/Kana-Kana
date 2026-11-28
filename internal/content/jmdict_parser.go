package content

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/doguhan/phone-app/pkg/japaneseutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const importBatchSize = 1000

// ParseAndImportJMdict streams JMdict XML entries and bulk-inserts them into dict_entries.
func ParseAndImportJMdict(ctx context.Context, r io.Reader, pool *pgxpool.Pool) (int, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = false

	batch := make([]DictEntry, 0, importBatchSize)
	total := 0

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return total, fmt.Errorf("decode jmdict token: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "entry" {
			continue
		}

		var raw jmdictXMLEntry
		if err := dec.DecodeElement(&raw, &se); err != nil {
			return total, fmt.Errorf("decode jmdict entry: %w", err)
		}

		entry, ok := normalizeJMdictEntry(raw)
		if !ok {
			continue
		}

		batch = append(batch, entry)
		if len(batch) >= importBatchSize {
			if err := insertDictBatch(ctx, pool, batch); err != nil {
				return total, err
			}
			total += len(batch)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := insertDictBatch(ctx, pool, batch); err != nil {
			return total, err
		}
		total += len(batch)
	}

	return total, nil
}

func normalizeJMdictEntry(raw jmdictXMLEntry) (DictEntry, bool) {
	if len(raw.Rele) == 0 {
		return DictEntry{}, false
	}

	readingKana := strings.TrimSpace(raw.Rele[0].Reb)
	surface := readingKana
	if len(raw.Kele) > 0 && strings.TrimSpace(raw.Kele[0].Keb) != "" {
		surface = strings.TrimSpace(raw.Kele[0].Keb)
	}
	if surface == "" || readingKana == "" {
		return DictEntry{}, false
	}

	isCommon := hasCommonPriority(raw)
	posSet := make(map[string]struct{})
	var pos []string
	var meanings []string

	for _, sense := range raw.Sense {
		for _, p := range sense.POS {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if _, exists := posSet[p]; !exists {
				posSet[p] = struct{}{}
				pos = append(pos, p)
			}
		}
		for _, g := range sense.Gloss {
			if g.Lang != "" && g.Lang != "eng" {
				continue
			}
			if txt := strings.TrimSpace(g.Text); txt != "" {
				meanings = append(meanings, txt)
			}
		}
	}

	if len(meanings) == 0 {
		return DictEntry{}, false
	}

	var jlpt *int16
	if lvl := japaneseutil.LookupJLPT(surface); lvl != nil {
		v := int16(*lvl)
		jlpt = &v
	}

	return DictEntry{
		Surface:     surface,
		ReadingKana: readingKana,
		ReadingRoma: japaneseutil.ToRomaji(readingKana),
		POS:         pos,
		Meanings:    meanings,
		JLPTLevel:   jlpt,
		IsCommon:    isCommon,
	}, true
}

func hasCommonPriority(raw jmdictXMLEntry) bool {
	check := func(pris []string) bool {
		for _, p := range pris {
			if p == "news1" || p == "ichi1" || p == "spec1" || p == "gai1" {
				return true
			}
		}
		return false
	}
	for _, k := range raw.Kele {
		if check(k.Pri) {
			return true
		}
	}
	for _, r := range raw.Rele {
		if check(r.Pri) {
			return true
		}
	}
	return false
}

func insertDictBatch(ctx context.Context, pool *pgxpool.Pool, entries []DictEntry) error {
	b := &pgx.Batch{}
	const query = `
		INSERT INTO dict_entries (surface, reading_kana, reading_roma, pos, meanings, jlpt_level, is_common)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	for _, e := range entries {
		b.Queue(query, e.Surface, e.ReadingKana, e.ReadingRoma, e.POS, e.Meanings, e.JLPTLevel, e.IsCommon)
	}

	br := pool.SendBatch(ctx, b)
	defer func() {
		_ = br.Close()
	}()

	for range entries {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("batch insert dict_entries: %w", err)
		}
	}
	return nil
}
