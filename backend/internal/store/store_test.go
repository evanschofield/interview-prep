package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOpenConfiguresEveryConnection(t *testing.T) {
	// The name has characters that need escaping in a SQLite URI.
	s := open(t, filepath.Join(t.TempDir(), "my data#1%20"))
	for range 3 {
		conn, err := s.db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close() }()
		for pragma, want := range map[string]string{"journal_mode": "wal", "foreign_keys": "1", "busy_timeout": "5000", "secure_delete": "1", "user_version": "1"} {
			var got string
			if err := conn.QueryRowContext(t.Context(), "PRAGMA "+pragma).Scan(&got); err != nil || got != want {
				t.Errorf("%s = %q, %v; want %q", pragma, got, err, want)
			}
		}
	}
}

func TestReopenKeepsDataAndRejectsNewerVersion(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	if err := s.SaveSetting(t.Context(), SaveSettingParams{Key: "vim_mode", Value: "true", UpdatedAt: 1}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s = open(t, dir)
	rows, err := s.ListSettings(t.Context())
	if err != nil || len(rows) != 1 || rows[0].Value != "true" {
		t.Fatalf("got %v, %v", rows, err)
	}
	if _, err := s.db.ExecContext(t.Context(), "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if _, err := Open(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("error = %v, want a version error", err)
	}
}

func TestConcurrentWrites(t *testing.T) {
	s := open(t, t.TempDir())
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			err := s.Tx(t.Context(), func(q *Queries) error {
				if _, err := q.ListSettings(t.Context()); err != nil {
					return err
				}
				return q.SaveSetting(t.Context(), SaveSettingParams{Key: fmt.Sprint(i), Value: "1"})
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if rows, _ := s.ListSettings(t.Context()); len(rows) != 20 {
		t.Fatalf("got %d rows", len(rows))
	}
}

func fill(t *testing.T, s *Store) {
	t.Helper()
	err := s.Tx(t.Context(), func(q *Queries) error {
		id, err := q.EnsureConversation(t.Context(), EnsureConversationParams{PageType: "app", PageID: "app", CreatedAt: 1})
		if err != nil {
			return err
		}
		_, err = q.InsertMessage(t.Context(), InsertMessageParams{ConversationID: id, Role: "user", Content: "SECRET-CHAT-TEXT", CreatedAt: 2})
		return errors.Join(err, q.UpsertDraft(t.Context(), UpsertDraftParams{ProblemID: "core-0001", Language: "python", Code: "x = 1", UpdatedAt: 3}))
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	a, b := open(t, t.TempDir()), open(t, t.TempDir())
	fill(t, a)
	want, err := a.Export(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	js, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.UseNumber()
	var tables map[string][]Row
	if err := dec.Decode(&tables); err != nil {
		t.Fatal(err)
	}
	if err := b.Import(t.Context(), tables); err != nil {
		t.Fatal(err)
	}
	got, err := b.Export(t.Context())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v\nwant %v", got, err, want)
	}
}

func TestImportRejectsBadDataAndKeepsTheOld(t *testing.T) {
	s := open(t, t.TempDir())
	fill(t, s)
	before, _ := s.Export(t.Context())
	for name, tables := range map[string]map[string][]Row{
		"unknown table":     {"sqlite_master": {}},
		"index table":       {"content_fts": {{"title": "x"}}},
		"injected column":   {"settings": {{"key, value) VALUES ('a','1'); DROP TABLE drafts; --": "x"}}},
		"constraint":        {"drafts": {{"problem_id": "a", "language": "cobol", "code": "", "updated_at": int64(1)}}},
		"wrong type":        {"drafts": {{"problem_id": "a", "language": "java", "code": "", "updated_at": "soon"}}},
		"fraction":          {"drafts": {{"problem_id": "a", "language": "java", "code": "", "updated_at": json.Number("1.5")}}},
		"nested value":      {"settings": {{"key": "a", "value": map[string]any{}, "updated_at": int64(1)}}},
		"missing reference": {"messages": {{"id": int64(1), "conversation_id": int64(9), "role": "user", "content": "", "created_at": int64(1)}}},
		"empty row":         {"settings": {{}}},
	} {
		if err := s.Import(t.Context(), tables); !errors.Is(err, ErrInvalidImport) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	if after, err := s.Export(t.Context()); err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("data changed: %v, %v", after, err)
	}
}

func TestEraseLeavesNothingOnDisk(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	fill(t, s)
	if err := s.Reindex(t.Context(), []Doc{{Kind: "lesson", Slug: "a", Title: "Heaps"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Erase(t.Context()); err != nil {
		t.Fatal(err)
	}
	tables, err := s.Export(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for name, rows := range tables {
		if len(rows) > 0 {
			t.Errorf("%s still has %d rows", name, len(rows))
		}
	}
	if hits, _ := s.Search(t.Context(), "heaps", 5); len(hits) != 1 {
		t.Error("erase removed the content index")
	}
	files, err := filepath.Glob(filepath.Join(dir, "app.db*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f) //nolint:gosec // A file in the temporary directory of this test.
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("SECRET-CHAT-TEXT")) {
			t.Errorf("%s still contains the message", f)
		}
	}
}

func TestSearch(t *testing.T) {
	s := open(t, t.TempDir())
	docs := []Doc{
		{Kind: "lesson", Slug: "hash-tables", Title: "Hash tables", Body: "Buckets hold entries."},
		{Kind: "problem", Slug: "seat-holds", Title: "Seat holds", Body: "A theater lets a visitor hold a seat."},
		{Kind: "term", Slug: "hash-tables", Anchor: "how", Title: "Hash tables: How it works", Body: "The load factor is entries divided by buckets."},
		{Kind: "term", Slug: "hash-tables", Anchor: "b", Title: "Hash tables: B", Body: "zeta"},
		{Kind: "term", Slug: "hash-tables", Anchor: "c", Title: "Hash tables: C", Body: "zeta"},
		{Kind: "term", Slug: "hash-tables", Anchor: "d", Title: "Hash tables: D", Body: "zeta"},
	}
	for range 2 { // Indexing again must replace the entries.
		if err := s.Reindex(t.Context(), docs); err != nil {
			t.Fatal(err)
		}
	}
	if hits, err := s.Search(t.Context(), "hash", 10); err != nil || len(hits) != 4 || hits[0].Kind != "lesson" {
		t.Errorf("a lesson and three of its headings: %+v, %v", hits, err)
	}
	for query, want := range map[string][]string{
		"hash":                     {"lesson/hash-tables"},
		"thea":                     {"problem/seat-holds"},
		"HOLDING seats":            {"problem/seat-holds"},
		"load fac":                 {"term/hash-tables"},
		"theater nonsenseword":     {"problem/seat-holds"},
		"++ -- \"\" ()":            {},
		"zebra":                    {},
		`theater" OR title:"hash`:  {"problem/seat-holds", "lesson/hash-tables"},
		"NEAR(theater, 5)":         {"problem/seat-holds"},
		"theater*) AND kind MATCH": {"problem/seat-holds"},
	} {
		hits, err := s.Search(t.Context(), query, 10)
		if err != nil {
			t.Errorf("%q: %v", query, err)
			continue
		}
		got := []string{}
		for _, h := range hits {
			got = append(got, h.Kind+"/"+h.Slug)
		}
		for _, w := range want {
			if !strings.Contains(strings.Join(got, " "), w) {
				t.Errorf("%q: got %v, want %v", query, got, want)
			}
		}
		if len(want) == 0 && len(got) > 0 {
			t.Errorf("%q: got %v, want nothing", query, got)
		}
	}
}
