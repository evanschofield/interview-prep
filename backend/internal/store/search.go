package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"
)

// Doc is one searchable entry. Several entries can share a slug, one per section of a lesson.
type Doc struct {
	Kind, Slug, Anchor, Title, Body string
}

// Hit is one search result. Snippet is plain text.
type Hit struct {
	Kind, Slug, Anchor, Title, Snippet string
}

// Reindex replaces the search index.
func (s *Store) Reindex(ctx context.Context, docs []Doc) error {
	return s.tx(ctx, func(tx *sql.Tx) (err error) {
		if _, err := tx.ExecContext(ctx, "DELETE FROM content_fts"); err != nil {
			return err
		}
		insert, err := tx.PrepareContext(ctx, "INSERT INTO content_fts (kind, slug, anchor, title, body) VALUES (?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, insert.Close()) }()
		for _, d := range docs {
			if _, err := insert.ExecContext(ctx, d.Kind, d.Slug, d.Anchor, d.Title, d.Body); err != nil {
				return err
			}
		}
		return nil
	})
}

// Search finds entries that contain every word of text, or any of them when none has all. The last word can be incomplete.
func (s *Store) Search(ctx context.Context, text string, limit int) ([]Hit, error) {
	words := queryWords(text)
	if len(words) == 0 {
		return []Hit{}, nil
	}
	hits, err := s.match(ctx, strings.Join(words, " AND "), limit)
	if err != nil || len(hits) > 0 || len(words) == 1 {
		return hits, err
	}
	return s.match(ctx, strings.Join(words, " OR "), limit)
}

// queryWords turns text into quoted FTS5 strings. Only letters and digits survive, so no query syntax can get through.
func queryWords(text string) []string {
	const maxWords = 12
	words := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
	if len(words) > maxWords {
		words = words[:maxWords]
	}
	for i, w := range words {
		words[i] = `"` + w + `"`
	}
	if len(words) > 0 {
		words[len(words)-1] += "*"
	}
	return words
}

func (s *Store) match(ctx context.Context, query string, limit int) (_ []Hit, err error) {
	const maxSections = 3 // Per lesson, so that one lesson can't fill the list. This is why the query reads extra rows.
	// Scores are negative, and lower is better. A whole lesson or problem comes before one heading with a similar score.
	rows, err := s.db.QueryContext(ctx, `
		SELECT kind, slug, anchor, title, snippet(content_fts, 4, '', '', '…', 24)
		FROM content_fts WHERE content_fts MATCH ?
		ORDER BY bm25(content_fts, 0, 0, 0, 8, 1) * iif(kind = 'term', 0.5, 1), rowid LIMIT ?`, query, limit*5)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	hits := []Hit{}
	seen := map[string]bool{}
	perLesson := map[string]int{}
	for rows.Next() && len(hits) < limit {
		var h Hit
		if err := rows.Scan(&h.Kind, &h.Slug, &h.Anchor, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		key := h.Kind + "/" + h.Slug
		if h.Kind == "term" && perLesson[h.Slug] == maxSections {
			continue
		}
		if h.Kind == "term" {
			perLesson[h.Slug]++
			key += "#" + h.Anchor
		}
		if seen[key] {
			continue // Two headings can have the same anchor, and only the first can be opened.
		}
		seen[key] = true
		hits = append(hits, h)
	}
	return hits, rows.Err()
}
