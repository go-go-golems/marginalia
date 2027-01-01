import { expect, test } from 'vitest';
import type { DocView, Thread } from '../api/types.ts';
import { blocks } from '../text/markdown.ts';
import { isAway, keep, type Part, partAt, pieces, shutBy } from './sections.ts';

const text = `# Title

First.

## One

Below one.

<!-- x86 -->

Only here.

<!-- both -->

### Inner

Below inner.

## Two

Below two.
`;
const all = pieces(blocks(text, ['x86', 'arm']), 'a.md'),
  parts = all.flatMap(p => p.parts),
  of = (words: string) => parts.find(p => p.block.text.includes(words))!;

test('a paragraph is under all headings above it', () => {
  expect(of('First.').under).toEqual([]);
  expect(of('Below inner.').under).toHaveLength(2);
  expect(of('Below two.').under).toEqual([of('Two').fold]);
});
test('the part for one facet is a piece of its own', () => {
  expect(all.map(p => p.only ?? '')).toEqual(['', 'x86', '']);
  expect(all[1]!.under).toEqual([of('One').fold]);
});

const view: DocView = {
    name: 'V',
    head: null,
    order: [1, 19, 5, 15],
    sections: { 5: { fold: true, about: 'more' }, 15: {}, 19: { hide: true } },
  },
  seen = pieces(blocks(text, ['x86', 'arm']), 'a.md', view).flatMap(
    p => p.parts,
  ),
  at = (line: number) => seen.find(p => p.block.a === line)!;

test('a view changes the order, and each block stays with its heading', () => {
  expect(seen.map(p => p.block.a)).toEqual([1, 3, 19, 21, 5, 7, 11, 15, 17]);
  expect(at(17).under).toEqual([at(5).fold, at(15).fold]);
  expect(at(5).about).toBe('more');
  expect(partAt(seen, 9)?.block.a).toBe(7);
  expect(partAt(seen, Infinity)?.block.a).toBe(21);
});
test('a view closes sections and leaves some out', () => {
  const { shut, left } = shutBy(seen, 'a.md', view, new Map());
  expect(left).toHaveLength(1);
  const away = (line: number, folded = {}) =>
    isAway(at(line).under, folded, shut);
  expect([3, 19, 21, 5, 7, 17].map(l => away(l))).toEqual([
    false,
    true,
    true,
    false,
    true,
    true,
  ]);
  // the reader opens one, and closes one inside of it
  expect(away(17, { [at(5).fold!]: false })).toBe(false);
  expect(away(17, { [at(5).fold!]: false, [at(15).fold!]: true })).toBe(true);
  expect(away(19, { [left[0]!]: false })).toBe(false);
});
test('a section with an open comment is neither closed nor left out', () => {
  const on = (line: number, more = {}) =>
      new Map([
        [at(line), [{ kind: 'comment', resolved: false, ...more } as Thread]],
      ]),
    shut = (threads: Map<Part, Thread[]>) =>
      shutBy(seen, 'a.md', view, threads).shut.size;
  expect(shut(new Map())).toBe(2);
  expect(shut(on(17))).toBe(1);
  expect(shut(on(5))).toBe(1);
  expect(shut(on(21))).toBe(1);
  expect(shut(on(19))).toBe(1);
  expect(shut(on(17, { resolved: true }))).toBe(2);
  expect(shut(on(17, { kind: 'note' }))).toBe(2);
});

const start = { texts: [], keys: [], next: 0 };
test('a part stays the same when the text around it changes', () => {
  const one = keep(start, ['a', 'b', 'c', 'd']),
    after = (...texts: string[]) => keep(one, texts).keys;
  expect(one.keys).toEqual([0, 1, 2, 3]);
  expect(after('a', 'b', 'c', 'd')).toEqual([0, 1, 2, 3]);
  expect(after('new', 'a', 'b', 'c', 'd')).toEqual([4, 0, 1, 2, 3]);
  expect(after('a', 'c', 'd')).toEqual([0, 2, 3]);
  expect(after('a', 'b', 'changed', 'd')).toEqual([0, 1, 2, 3]);
  // one is new, and another one has changed
  expect(after('a', 'new', 'b', 'changed', 'd')).toEqual([0, 4, 1, 2, 3]);
  expect(after('x', 'y')).toEqual([0, 1]);
  expect(after()).toEqual([]);
});
test('each key is there once, also after many changes', () => {
  let was = keep(start, []);
  for (const s of ['aab', 'aba', 'bbbaa', 'xaxbx', '', 'aaaa', 'caaac']) {
    was = keep(was, [...s]);
    expect(new Set(was.keys).size).toBe(s.length);
  }
});
