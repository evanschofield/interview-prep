-- name: ListLessonStates :many
SELECT * FROM lesson_state;

-- name: GetLessonState :one
SELECT * FROM lesson_state WHERE lesson_id = ?;

-- name: MarkLessonOpened :exec
INSERT INTO lesson_state (lesson_id, last_opened_at) VALUES (?, ?)
ON CONFLICT (lesson_id) DO UPDATE SET last_opened_at = excluded.last_opened_at;

-- name: SetLessonCompleted :exec
INSERT INTO lesson_state (lesson_id, last_opened_at, completed_at) VALUES (?, ?, ?)
ON CONFLICT (lesson_id) DO UPDATE SET completed_at = excluded.completed_at;

-- name: LatestDesignAttempt :one
SELECT * FROM design_attempts WHERE prompt_id = ? ORDER BY id DESC LIMIT 1;

-- name: ListLatestDesignAttempts :many
SELECT a.prompt_id, a.updated_at, a.reviewed_at FROM design_attempts a
WHERE a.id = (SELECT MAX(b.id) FROM design_attempts b WHERE b.prompt_id = a.prompt_id);

-- name: InsertDesignAttempt :one
INSERT INTO design_attempts (prompt_id, notes, canvas, started_at, updated_at) VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: UpdateDesignAttempt :exec
UPDATE design_attempts SET notes = ?, canvas = ?, updated_at = ? WHERE id = ?;

-- name: ReviewDesignAttempt :exec
UPDATE design_attempts SET reviewed_at = ? WHERE id = ?;

-- name: SaveDesignMarks :exec
UPDATE design_attempts SET self_marks = ? WHERE id = ?;

-- name: ListCards :many
SELECT * FROM review_cards;

-- name: GetCard :one
SELECT * FROM review_cards WHERE question_id = ?;

-- name: SaveCard :exec
INSERT INTO review_cards (question_id, box, due_at, seen_count, correct_count, last_answered_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (question_id) DO UPDATE SET box = excluded.box, due_at = excluded.due_at, seen_count = excluded.seen_count,
  correct_count = excluded.correct_count, last_answered_at = excluded.last_answered_at;

-- name: InsertItem :one
INSERT INTO rapid_fire_items (session_id, question_id, option_order, served_at) VALUES (?, ?, ?, ?) RETURNING id;

-- name: GetItem :one
SELECT * FROM rapid_fire_items WHERE id = ?;

-- name: ListSessionItems :many
SELECT question_id, CAST(MAX(id) AS INTEGER) AS last_id FROM rapid_fire_items WHERE session_id = ? GROUP BY question_id;

-- name: AnswerItem :exec
UPDATE rapid_fire_items SET answered_at = ?, correct = ? WHERE id = ?;
