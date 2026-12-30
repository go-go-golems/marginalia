-- the tables of a studio, as the desk of the first two studios makes them
CREATE TABLE person(id TEXT PRIMARY KEY, title TEXT, who TEXT, persona TEXT, model TEXT, chapter TEXT, why TEXT, works INTEGER DEFAULT 0, seconds INTEGER DEFAULT 0, steps INTEGER DEFAULT 0, started INTEGER, ended INTEGER DEFAULT 0, persona_id TEXT, task_id INTEGER, thinking TEXT);
CREATE TABLE paper(person TEXT, kind TEXT, n INTEGER, title TEXT, body TEXT, pictures TEXT DEFAULT '[]', at INTEGER, PRIMARY KEY(person, kind, n));
CREATE TABLE round(person TEXT, key TEXT, n INTEGER, at INTEGER, note TEXT, next TEXT, said_note TEXT, said_next TEXT, about TEXT, verdict TEXT, PRIMARY KEY(person, key));
CREATE TABLE picture(id INTEGER PRIMARY KEY, person TEXT, key TEXT, name TEXT, sheet INTEGER, file TEXT, w INTEGER, h INTEGER, at INTEGER, UNIQUE(person, name, at));
CREATE TABLE decision(id INTEGER PRIMARY KEY, person TEXT, at INTEGER, what TEXT, text TEXT);
CREATE TABLE chapter(id TEXT PRIMARY KEY, n INTEGER, name TEXT, hour TEXT, meters TEXT, sentence TEXT, stays TEXT, land TEXT, state TEXT, picture TEXT);
CREATE TABLE project(id TEXT PRIMARY KEY, title TEXT, why TEXT, chapter TEXT, state TEXT DEFAULT 'open', position INTEGER);
CREATE TABLE task(id INTEGER PRIMARY KEY AUTOINCREMENT, project TEXT, title TEXT, text TEXT, why TEXT, state TEXT DEFAULT 'idea', persona TEXT, person TEXT, chapter TEXT, after INTEGER, made_by TEXT, position INTEGER, created INTEGER, changed INTEGER);
CREATE TABLE persona(id TEXT PRIMARY KEY, name TEXT, profession TEXT, text TEXT, looks TEXT, hates TEXT, unknown TEXT, model TEXT, thinking TEXT, state TEXT DEFAULT 'active', created INTEGER);
CREATE TABLE event(id INTEGER PRIMARY KEY, at INTEGER, task INTEGER, thing TEXT, what TEXT, text TEXT, made_by TEXT, seen INTEGER DEFAULT 1);
CREATE TABLE sound(id INTEGER PRIMARY KEY, person TEXT, key TEXT, file TEXT, label TEXT);
-- two works: evening has been taken, mist waits. The art director has a picture, too
INSERT INTO person (id, title, who, persona_id, model, thinking, chapter, works, seconds, steps, started, ended) VALUES
  ('director', 'Art director', 'art director', NULL, 'a model', 'max', NULL, 0, 0, 0, 0, NULL),
  ('evening', 'The last sun on the bones', 'a lighting artist', 'lighting-artist', 'a model', 'low', 'basin', 0, 1571, 66, 1000, 9000),
  ('mist', 'Low mist', 'a water programmer', NULL, 'a model', 'low', 'gorge', 1, 30, 4, 20000, NULL);
INSERT INTO round (person, key, n, at, note, next, said_note, said_next, about, verdict) VALUES
  ('evening', '1', 1, 2000, 'The slot is narrow now.', 'The cliff is too bright.', NULL, NULL, NULL, NULL),
  ('evening', '2', 2, 5000, 'The cliff is lower.', NULL, 'The evening in two pictures.', 'It goes into the world.', NULL, 'The most beautiful one so far.'),
  ('evening', 'loose-3000', NULL, 3000, NULL, NULL, NULL, NULL, NULL, NULL),
  ('mist', '1', 1, 21000, NULL, NULL, NULL, NULL, NULL, NULL),
  ('director', 'first look', NULL, 500, NULL, NULL, 'The plain as it is today.', NULL, 'evening', 'Too orange.');
INSERT INTO picture (person, key, name, sheet, file, w, h, at) VALUES
  ('evening', '1', 'r1-2175.jpg', 0, 'gallery/evening/2001-r1-2175.jpg', 300, 200, 2001),
  ('evening', '1', 'r1-2290_-90.jpg', 0, 'gallery/evening/2002-r1-2290_-90.jpg', 300, 200, 2002),
  ('evening', '2', 'r2-2175.jpg', 0, 'gallery/evening/5001-r2-2175.jpg', 300, 200, 5001),
  ('evening', '2', 'r2-2290_-90.jpg', 0, 'gallery/evening/5002-r2-2290_-90.jpg', 300, 200, 5002),
  ('evening', '2', 'sheet-r2.jpg', 1, 'gallery/evening/5003-sheet-r2.jpg', 900, 400, 5003),
  ('evening', 'loose-3000', 'base/812.jpg', 0, 'gallery/evening/3000-base-812.jpg', 300, 200, 3000),
  ('mist', '1', 'round1/190.jpg', 0, 'gallery/mist/21000-round1-190.jpg', 300, 200, 21000),
  ('director', 'first look', 'today.jpg', 0, 'gallery/director/500-today.jpg', 300, 200, 500);
INSERT INTO paper (person, kind, n, title, body, pictures, at) VALUES
  ('evening', 'rules', 1, 'Rules of the studio', 'Look at every sheet.', '[]', 900),
  ('evening', 'brief', 1, 'Brief', '# The last sun

Look at `tmp/brief/was.jpg`.

Only the bones have sun.
', '[{"file":"gallery/evening/900-brief-1-was.jpg","w":300,"h":200,"at":900,"text":"The old one."}]', 900),
  ('evening', 'report', 1, 'Report', 'It is done.', '[]', 9000);
INSERT INTO decision (person, at, what, text) VALUES
  ('evening', 4000, 'aside', 'Not yet.'), ('evening', 9500, 'taken', 'It is in the world.');
INSERT INTO project (id, title, why, state, position) VALUES ('walk', 'The walk', 'Twelve chapters.', 'open', 1);
INSERT INTO task (id, project, title, state, persona, person, position, changed) VALUES
  (1, 'walk', 'The evening', 'done', 'lighting-artist', 'evening', 1, 9500), (2, 'walk', 'The morning', 'idea', NULL, NULL, 2, 100);
INSERT INTO persona (id, name, profession, looks, hates, model, state) VALUES
  ('lighting-artist', 'Lighting artist', 'a lighting artist', 'Key light.', 'Black shadows.', 'a model', 'active');
INSERT INTO chapter (id, n, name, sentence, state) VALUES ('basin', 1, 'The Basin', 'Only the bones.', 'composed'), ('gorge', 2, 'First Light', NULL, NULL);
INSERT INTO event (at, task, thing, what, text, made_by) VALUES (9500, 1, 'task 1', 'state', 'The work of evening was accepted.', 'the desk');
