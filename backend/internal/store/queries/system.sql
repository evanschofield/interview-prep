-- name: ListSettings :many
SELECT key, value FROM settings;

-- name: SaveSetting :exec
INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at;

-- name: EnsureConversation :one
INSERT INTO conversations (page_type, page_id, created_at) VALUES (?, ?, ?)
ON CONFLICT (page_type, page_id) DO UPDATE SET page_id = excluded.page_id RETURNING id;

-- name: DeleteConversation :exec
DELETE FROM conversations WHERE page_type = ? AND page_id = ?;

-- name: ListMessages :many
SELECT m.* FROM messages m JOIN conversations c ON c.id = m.conversation_id
WHERE c.page_type = ? AND c.page_id = ? ORDER BY m.id;

-- name: InsertMessage :one
INSERT INTO messages (conversation_id, role, content, unlocked, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id;

-- name: DeleteMessage :exec
DELETE FROM messages WHERE id = ?;
