-- User data only. Content is read from embedded files and indexed into content_fts at startup.
-- Timestamps are UTC Unix milliseconds.

CREATE TABLE settings (
  key        TEXT PRIMARY KEY,
  value      TEXT NOT NULL CHECK (json_valid(value)),
  updated_at INTEGER NOT NULL
) STRICT;

CREATE TABLE drafts (
  problem_id TEXT NOT NULL,
  language   TEXT NOT NULL CHECK (language IN ('python', 'java', 'cpp', 'javascript', 'typescript')),
  code       TEXT NOT NULL,
  updated_at INTEGER NOT NULL,
  PRIMARY KEY (problem_id, language)
) STRICT, WITHOUT ROWID;

CREATE TABLE submissions (
  id           INTEGER PRIMARY KEY,
  problem_id   TEXT NOT NULL,
  language     TEXT NOT NULL CHECK (language IN ('python', 'java', 'cpp', 'javascript', 'typescript')),
  code         TEXT NOT NULL,
  verdict      TEXT NOT NULL CHECK (verdict IN (
                 'accepted', 'wrong_answer', 'compile_error', 'runtime_error',
                 'time_limit_exceeded', 'memory_limit_exceeded', 'output_limit_exceeded', 'internal_error')),
  passed_count INTEGER NOT NULL,
  total_count  INTEGER NOT NULL,
  runtime_ms   INTEGER,
  created_at   INTEGER NOT NULL
) STRICT;
CREATE INDEX submissions_by_problem ON submissions (problem_id, created_at DESC);

-- The authority for what the tutor may see. The browser never sets these columns directly.
CREATE TABLE problem_state (
  problem_id            TEXT PRIMARY KEY,
  last_opened_at        INTEGER,
  solved_at             INTEGER,
  solutions_revealed_at INTEGER,
  hint_level            INTEGER NOT NULL DEFAULT 0 CHECK (hint_level BETWEEN 0 AND 5)
) STRICT, WITHOUT ROWID;

CREATE TABLE lesson_state (
  lesson_id      TEXT PRIMARY KEY,
  last_opened_at INTEGER NOT NULL,
  completed_at   INTEGER
) STRICT, WITHOUT ROWID;

CREATE TABLE design_attempts (
  id          INTEGER PRIMARY KEY,
  prompt_id   TEXT NOT NULL,
  notes       TEXT NOT NULL CHECK (json_valid(notes)),
  canvas      TEXT CHECK (canvas IS NULL OR json_valid(canvas)),
  self_marks  TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(self_marks)),
  started_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL,
  reviewed_at INTEGER
) STRICT;
-- At most one open attempt per prompt.
CREATE UNIQUE INDEX design_attempts_open ON design_attempts (prompt_id) WHERE reviewed_at IS NULL;

-- Leitner boxes.
CREATE TABLE review_cards (
  question_id      TEXT PRIMARY KEY,
  box              INTEGER NOT NULL DEFAULT 1 CHECK (box BETWEEN 1 AND 5),
  due_at           INTEGER NOT NULL,
  seen_count       INTEGER NOT NULL DEFAULT 0,
  correct_count    INTEGER NOT NULL DEFAULT 0,
  last_answered_at INTEGER
) STRICT, WITHOUT ROWID;
CREATE INDEX review_cards_due ON review_cards (due_at);

-- One row per question served, so the backend knows which question is unanswered.
CREATE TABLE rapid_fire_items (
  id           INTEGER PRIMARY KEY,
  session_id   TEXT NOT NULL,
  question_id  TEXT NOT NULL,
  option_order TEXT NOT NULL CHECK (json_valid(option_order)),
  served_at    INTEGER NOT NULL,
  answered_at  INTEGER,
  correct      INTEGER CHECK (correct IN (0, 1))
) STRICT;
CREATE INDEX rapid_fire_items_by_session ON rapid_fire_items (session_id, id);

CREATE TABLE conversations (
  id         INTEGER PRIMARY KEY,
  page_type  TEXT NOT NULL CHECK (page_type IN ('problem', 'design', 'rapid_fire', 'lesson', 'app')),
  page_id    TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  UNIQUE (page_type, page_id)
) STRICT;

CREATE TABLE messages (
  id              INTEGER PRIMARY KEY,
  conversation_id INTEGER NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
  role            TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
  content         TEXT NOT NULL,
  -- Set when the answer was visible to the model. These messages are dropped from context if the page returns to unsolved.
  unlocked        INTEGER NOT NULL DEFAULT 0 CHECK (unlocked IN (0, 1)),
  created_at      INTEGER NOT NULL
) STRICT;
CREATE INDEX messages_by_conversation ON messages (conversation_id, id);

CREATE VIRTUAL TABLE content_fts USING fts5 (
  kind UNINDEXED, slug UNINDEXED, anchor UNINDEXED, title, body,
  tokenize = 'porter unicode61', prefix = '2 3'
);
