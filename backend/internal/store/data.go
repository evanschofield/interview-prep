package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// userTables lists every table with user data. Parents come before the tables that reference them.
var userTables = []string{
	"settings", "drafts", "submissions", "problem_state", "lesson_state", "design_attempts",
	"review_cards", "rapid_fire_items", "conversations", "messages",
}

// ErrInvalidImport means that an import doesn't fit the database. Nothing was changed.
var ErrInvalidImport = errors.New("invalid import")

// Row is one exported row, by column name. Values are strings, integers or nil.
type Row = map[string]any

func (s *Store) loadColumns(ctx context.Context) error {
	s.columns = map[string]map[string]bool{}
	for _, table := range userTables {
		names, err := s.columnNames(ctx, table)
		if err != nil {
			return err
		}
		s.columns[table] = names
	}
	return nil
}

func (s *Store) columnNames(ctx context.Context, table string) (_ map[string]bool, err error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?)", table)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	names := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names[name] = true
	}
	return names, rows.Err()
}

// Export returns a consistent copy of all user data.
func (s *Store) Export(ctx context.Context) (map[string][]Row, error) {
	out := map[string][]Row{}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		for _, table := range userTables {
			rows, err := dump(ctx, tx, table)
			if err != nil {
				return fmt.Errorf("export %s: %w", table, err)
			}
			out[table] = rows
		}
		return nil
	})
	return out, err
}

func dump(ctx context.Context, tx *sql.Tx, table string) (_ []Row, err error) {
	rows, err := tx.QueryContext(ctx, "SELECT * FROM "+table) //nolint:gosec // The name comes from userTables.
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []Row{}
	for rows.Next() {
		values := make([]any, len(names))
		targets := make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		row := make(Row, len(names))
		for i, name := range names {
			row[name] = values[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Import replaces all user data in one transaction. It returns ErrInvalidImport when a table, column or value doesn't fit.
func (s *Store) Import(ctx context.Context, tables map[string][]Row) error {
	for table := range tables {
		if s.columns[table] == nil {
			return fmt.Errorf("%w: unknown table", ErrInvalidImport)
		}
	}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := deleteAll(ctx, tx); err != nil {
			return err
		}
		for _, table := range userTables {
			for i, row := range tables[table] {
				if err := s.insertRow(ctx, tx, table, row); err != nil {
					// The driver's message is left out because it isn't needed and could one day quote a value.
					return fmt.Errorf("%w: %s row %d", ErrInvalidImport, table, i+1)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.compact(ctx)
}

func (s *Store) insertRow(ctx context.Context, tx *sql.Tx, table string, row Row) error {
	names := make([]string, 0, len(row))
	values := make([]any, 0, len(row))
	for name, value := range row {
		if !s.columns[table][name] {
			return errors.New("unknown column")
		}
		switch v := value.(type) {
		case nil, string, int64:
		case json.Number:
			n, err := v.Int64()
			if err != nil {
				return err
			}
			value = n
		default:
			return errors.New("unsupported value")
		}
		names = append(names, name)
		values = append(values, value)
	}
	if len(names) == 0 {
		return errors.New("empty row")
	}
	//nolint:gosec // The table and column names were checked against the schema.
	query := "INSERT INTO " + table + " (" + strings.Join(names, ", ") + ") VALUES (?" + strings.Repeat(", ?", len(names)-1) + ")"
	_, err := tx.ExecContext(ctx, query, values...)
	return err
}

// Erase deletes all user data, including what is left in free pages and the write-ahead log.
func (s *Store) Erase(ctx context.Context) error {
	if err := s.tx(ctx, func(tx *sql.Tx) error { return deleteAll(ctx, tx) }); err != nil {
		return err
	}
	return s.compact(ctx)
}

func deleteAll(ctx context.Context, tx *sql.Tx) error {
	for i := len(userTables) - 1; i >= 0; i-- {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+userTables[i]); err != nil { //nolint:gosec // The name comes from userTables.
			return fmt.Errorf("erase %s: %w", userTables[i], err)
		}
	}
	return nil
}

func (s *Store) compact(ctx context.Context) error {
	for _, query := range []string{"VACUUM", "PRAGMA wal_checkpoint(TRUNCATE)"} {
		if _, err := s.db.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("compact database: %w", err)
		}
	}
	return nil
}
