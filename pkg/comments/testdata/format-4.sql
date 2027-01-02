-- a file as it was before nth
CREATE TABLE threads (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL,  -- 'comment', or 'note' to oneself
  path TEXT, line INTEGER, end INTEGER,     -- a file and its lines
  url TEXT, title TEXT,                     -- another page
  sel TEXT,                                 -- the words that were selected
  quote TEXT, before TEXT, after TEXT,      -- the lines as they were, in JSON
  "commit" TEXT, resolved INTEGER NOT NULL DEFAULT 0, ts REAL NOT NULL,
  area TEXT,                                -- a frame in a picture: [x, y, w, h], from 0 to 1
  seen TEXT);                               -- the picture's hash as it was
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
PRAGMA user_version = 4;
INSERT INTO people VALUES ('aaaaaaaaaaaa', 'Ann', 3, 1.5);
INSERT INTO threads (id, kind, path, line, end, sel, quote, before, after, "commit", resolved, ts)
  VALUES ('c00001', 'comment', 'a.py', 2, 2, 'pass', '["    pass"]', '["def start():"]', '[]', 'abc', 0, 10);
INSERT INTO threads (id, kind, path, area, seen, "commit", ts)
  VALUES ('c00002', 'comment', 'a.png', '[0.1,0.2,0.3,0.4]', 'hash', 'abc', 11);
INSERT INTO messages (id, thread, author, text, ts, person, ask) VALUES (1, 'c00001', 'reader', 'Why?', 10, 'aaaaaaaaaaaa', 1);
INSERT INTO messages (id, thread, author, text, ts, person, ask) VALUES (2, 'c00002', 'reader', 'Too dark', 11, NULL, 0);
