-- name: UpsertDraft :exec
INSERT INTO drafts (problem_id, language, code, updated_at) VALUES (?, ?, ?, ?)
ON CONFLICT (problem_id, language) DO UPDATE SET code = excluded.code, updated_at = excluded.updated_at;

-- name: DeleteDraft :exec
DELETE FROM drafts WHERE problem_id = ? AND language = ?;

-- name: ListDrafts :many
SELECT * FROM drafts WHERE problem_id = ?;

-- name: ListAttemptedProblems :many
SELECT problem_id FROM submissions UNION SELECT problem_id FROM drafts;

-- name: IsProblemAttempted :one
SELECT EXISTS (SELECT 1 FROM submissions s WHERE s.problem_id = sqlc.arg(id))
    OR EXISTS (SELECT 1 FROM drafts d WHERE d.problem_id = sqlc.arg(id)) AS attempted;

-- name: InsertSubmission :one
INSERT INTO submissions (problem_id, language, code, verdict, passed_count, total_count, runtime_ms, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id;

-- name: ListSubmissions :many
SELECT * FROM submissions WHERE problem_id = ? ORDER BY created_at DESC, id DESC;

-- name: GetProblemState :one
SELECT * FROM problem_state WHERE problem_id = ?;

-- name: ListProblemStates :many
SELECT * FROM problem_state;

-- name: MarkProblemOpened :exec
INSERT INTO problem_state (problem_id, last_opened_at) VALUES (?, ?)
ON CONFLICT (problem_id) DO UPDATE SET last_opened_at = excluded.last_opened_at;

-- name: MarkProblemSolved :exec
INSERT INTO problem_state (problem_id, solved_at) VALUES (?, ?)
ON CONFLICT (problem_id) DO UPDATE SET solved_at = COALESCE(solved_at, excluded.solved_at);

-- name: MarkSolutionsRevealed :exec
INSERT INTO problem_state (problem_id, solutions_revealed_at) VALUES (?, ?)
ON CONFLICT (problem_id) DO UPDATE SET solutions_revealed_at = COALESCE(solutions_revealed_at, excluded.solutions_revealed_at);

-- name: RaiseHintLevel :exec
INSERT INTO problem_state (problem_id, hint_level) VALUES (?, ?)
ON CONFLICT (problem_id) DO UPDATE SET hint_level = MAX(hint_level, excluded.hint_level);
