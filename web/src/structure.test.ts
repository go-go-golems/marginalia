// The rules for who may import whom.
import { globSync, readFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { expect, test } from 'vitest';

const src = import.meta.dirname,
  files = globSync('**/*.{ts,tsx}', { cwd: src }).filter(
    f => !f.includes('.test.'),
  ),
  read = (f: string) => readFileSync(join(src, f), 'utf8'),
  // a type is gone when the program runs, so only values count for a cycle
  importsOf = (f: string, types: boolean) =>
    [...read(f).matchAll(/^import (type )?[^;]*?from '([^']+)'/gm)]
      .filter(m => types || !m[1])
      .map(m =>
        m[2]!.startsWith('.')
          ? relative(src, join(src, dirname(f), m[2]!))
          : m[2]!,
      );

test('the formatter and the tree of tiles know neither React nor the server', () => {
  for (const f of files.filter(
    f => f.startsWith('text/') || f === 'dock/tree.ts',
  ))
    for (const to of importsOf(f, true))
      expect(to, f).toMatch(/^(text\/|api\/types\.ts$|mermaid$)/);
});
test('no file needs itself through others', () => {
  const done = new Set<string>(),
    visit = (f: string, way: string[]) => {
      expect(way, 'a cycle: ' + [...way, f].join(' > ')).not.toContain(f);
      if (done.has(f)) return;
      for (const to of importsOf(f, false))
        if (files.includes(to)) visit(to, [...way, f]);
      done.add(f);
    };
  for (const f of files) visit(f, []);
});
