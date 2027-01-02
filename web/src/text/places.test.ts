import { expect, test } from 'vitest';
import { choose, chosen, LONGEST, places } from './places.ts';

const text =
  'First the reader asks. Then the\n  reader waits for start(), and the reader goes on.';
const found = (words: string, t = text) =>
  places(t, words).map(([a, b]) => t.slice(a, b));

test('all places of some words, however their lines are broken', () => {
  expect(found('the reader')).toEqual([
    'the reader',
    'the\n  reader',
    'the reader',
  ]);
  expect(found(' the \t\n reader ')).toHaveLength(3);
  expect(found('First')).toEqual(['First']);
  expect(found('goes on.')).toEqual(['goes on.']);
  expect(found('The reader')).toEqual([]);
  expect(found('')).toEqual([]);
  expect(found(' \n ')).toEqual([]);
  expect(places('aaa', 'aa')).toEqual([
    [0, 2],
    [1, 3],
  ]);
  expect(found('b', ' \n a  b \n ')).toEqual(['b']);
  expect(found('größe 😀', 'Die größe  😀 ist')).toEqual(['größe  😀']);
});

test('the one that is meant, or none', () => {
  const three = places(text, 'the reader'),
    one = places(text, 'start()');
  expect(choose(three, [2, 3])).toBe(three[1]);
  expect(choose(one, [1, 1])).toBe(one[0]);
  // from before somebody counted: only if nobody can be mistaken
  expect(choose(one, null)).toBe(one[0]);
  expect(choose(three, undefined)).toBe(null);
  // the text is another one now. Of two places, the one that is left can be the wrong one
  expect(choose(one, [2, 2])).toBe(null);
  expect(choose(one, [1, 2])).toBe(null);
  expect(choose(three, [1, 1])).toBe(null);
  expect(choose(three, [2, 4])).toBe(null);
  expect(choose([], [1, 1])).toBe(null);
  expect(choose([], null)).toBe(null);
});

test('what is saved of a selection finds its place again', () => {
  const from = text.indexOf('the\n'),
    it = chosen(text, [from - 1, from + 13])!; // with the spaces around it
  expect(it).toEqual({ sel: 'the\n  reader', nth: [2, 3] });
  expect(choose(places(text, it.sel), it.nth)).toEqual([from, from + 12]);
  expect(chosen(text, [5, 6])).toBe(null);
  expect(chosen(text, [0, text.length])!.nth).toEqual([1, 1]);
});

test('of very many words the beginning is saved, and counted', () => {
  const long = 'word '.repeat(1000) + 'end',
    it = chosen(long, [5, long.length])!;
  expect(it.sel.length).toBeLessThanOrEqual(LONGEST);
  const [k, n] = it.nth!;
  expect(k).toBe(2);
  expect(choose(places(long, it.sel), [k, n])![0]).toBe(5);
  // a character of two halves is not cut
  const smile = '😀'.repeat(3000);
  expect([...chosen(smile, [0, 6000])!.sel]).toHaveLength(LONGEST);
});
