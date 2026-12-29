import { expect, test } from 'vitest';
import { blocks } from '../text/markdown.ts';
import { pieces } from './sections.ts';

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
