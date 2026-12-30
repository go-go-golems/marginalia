-- comments.db as programs before 2026-12-30 have made it
CREATE TABLE threads (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL,  -- 'comment', or 'note' to oneself
  path TEXT, line INTEGER, end INTEGER,     -- a file and its lines
  url TEXT, title TEXT,                     -- another page
  sel TEXT,                                 -- the words that were selected
  quote TEXT, before TEXT, after TEXT,      -- the lines as they were, in JSON
  "commit" TEXT, resolved INTEGER NOT NULL DEFAULT 0, ts REAL NOT NULL);
CREATE TABLE messages (
  id INTEGER PRIMARY KEY, thread TEXT NOT NULL REFERENCES threads(id),
  author TEXT NOT NULL,                     -- 'reader', or 'claude': the LLM
  text TEXT NOT NULL, ts REAL NOT NULL,
  withdrawn INTEGER NOT NULL DEFAULT 0,     -- taken back before an answer
  person TEXT,                              -- NULL: the LLM, or from before
  ask INTEGER NOT NULL DEFAULT 1);          -- 0: for the other people only
CREATE INDEX by_thread ON messages(thread);
CREATE TABLE people (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, colour INTEGER NOT NULL,
  ts REAL NOT NULL);
PRAGMA user_version = 3;
INSERT INTO people VALUES ('aaaaaaaaaaaa', 'Ann', 3, 1.5);
INSERT INTO threads (id, kind, path, line, end, sel, quote, before, after, "commit", resolved, ts)
  VALUES ('c00001', 'comment', 'a.py', 2, 2, 'pass', '["    pass"]', '["def start():"]', '[]', 'abc', 1, 10);
INSERT INTO messages VALUES (1, 'c00001', 'reader', 'Why?', 10, 0, 'aaaaaaaaaaaa', 1);
INSERT INTO messages VALUES (2, 'c00001', 'claude', 'Because.', 11, 0, NULL, 1);
INSERT INTO messages VALUES (3, 'c00001', 'reader', 'Taken back.', 12, 1, 'aaaaaaaaaaaa', 1);
INSERT INTO threads (id, kind, url, title, ts) VALUES ('b00001', 'note', '/tickets', 'Tickets', 20);
INSERT INTO messages VALUES (4, 'b00001', 'reader', '', 20, 0, 'aaaaaaaaaaaa', 1);
