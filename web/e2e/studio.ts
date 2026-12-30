// A small studio beside the repository: the one that the Go tests have, with a file for
// each of its pictures.
import {
  appendFileSync,
  mkdirSync,
  readFileSync,
  writeFileSync,
} from 'node:fs';
import { dirname, join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { png } from './png.ts';

const tables = join(
  import.meta.dirname,
  '../../pkg/studio/testdata/studio.sql',
);
export function makeStudio(top: string) {
  const folder = join(top, 'art');
  mkdirSync(folder);
  appendFileSync(join(top, 'repo/.marginalia.yaml'), 'studio: ../art\n');
  const db = new DatabaseSync(join(folder, 'studio.db'));
  db.exec('PRAGMA journal_mode = wal');
  db.exec(readFileSync(tables, 'utf8'));
  const picture = (file: string, w: number, h: number, light: number) => {
    const at = join(folder, file);
    mkdirSync(dirname(at), { recursive: true });
    writeFileSync(
      at,
      png(
        [w, h],
        [40, 50, 90 + light],
        [w / 4, h / 4, w / 4, h / 4],
        [250, 200, light],
      ),
    );
  };
  for (const p of db.prepare('SELECT file, w, h, at FROM picture').all())
    picture(String(p.file), Number(p.w), Number(p.h), Number(p.at) % 160);
  picture('gallery/evening/900-brief-1-was.jpg', 300, 200, 20);
  return {
    // what the desk does when an artist has made a picture
    round(work: string, n: number, view: string, note: string) {
      const at = Date.now(),
        name = `r${n}-${view}.jpg`,
        file = `gallery/${work}/${at}-${name}`;
      picture(file, 300, 200, 100);
      db.exec('BEGIN IMMEDIATE');
      db.prepare(
        'INSERT INTO round (person, key, n, at, note) VALUES (?, ?, ?, ?, ?)',
      ).run(work, String(n), n, at, note);
      db.prepare(
        'INSERT INTO picture (person, key, name, sheet, file, w, h, at) VALUES (?, ?, ?, 0, ?, 300, 200, ?)',
      ).run(work, String(n), name, file, at);
      db.exec('COMMIT');
    },
    run: (sql: string) => db.exec(sql),
    close: () => db.close(),
  };
}
