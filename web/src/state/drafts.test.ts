import { expect, test } from 'vitest';
import {
  aside,
  type Draft,
  drafts,
  draftsReducer as reduce,
  follows,
  homeOf,
  type On,
} from './drafts.ts';

type All = Record<string, Draft>;
const on = (line: number): On => ({
    path: 'a.c',
    at: '',
    line,
    end: line,
    quote: ['x'],
  }),
  run = (all: All, ...acts: Parameters<typeof reduce>[1][]) =>
    acts.reduce<All>(reduce, all),
  begin = (key: string, line: number) =>
    drafts.begun({ key, kind: 'comment', on: on(line) }),
  type = (key: string, text: string) => drafts.typed({ key, text }),
  later = (key: string, as: string, when: number, line = 0) =>
    drafts.later({ key, as, when, on: line ? on(line) : null });

test('the next comment in a file does not take the place of one that is put aside', () => {
  const key = 'line:/src/a.c',
    two = run(
      {},
      begin(key, 3),
      type(key, 'one'),
      later(key, 'later:a', 1, 4), // the line has moved meanwhile
      begin(key, 9),
      type(key, 'two'),
    );
  expect(Object.keys(two)).toEqual(['later:a', key]);
  expect(two['later:a']).toMatchObject({
    key: 'later:a',
    home: key,
    later: true,
    text: 'one',
    on: { line: 4 },
  });
  expect(two[key]).toMatchObject({ text: 'two', on: { line: 9 } });
  expect(homeOf(two[key]!)).toBe(key);
  const both = run(two, later(key, 'later:b', 2));
  expect(aside(both).map(d => d.text)).toEqual(['one', 'two']);
  // written again, it keeps its key and its place among them
  const again = run(
    both,
    drafts.again('later:a'),
    type('later:a', 'one!'),
    later('later:a', 'later:c', 3),
  );
  expect(Object.keys(again).sort()).toEqual(['later:a', 'later:b']);
  // it is not what was put aside before, in case that was sent meanwhile
  expect(both['later:a']!.once).toBe('later:a');
  expect(again['later:a']).toMatchObject({
    home: key,
    text: 'one!',
    once: 'later:c',
  });
});

test('one answer to a thread: who presses Reply again goes on with it', () => {
  const reply = { key: 'reply:t', kind: 'reply', thread: 't' } as const,
    put = run(
      {},
      drafts.begun(reply),
      type('reply:t', 'so'),
      drafts.asked({ key: 'reply:t', ask: false }),
      later('reply:t', 'later:x', 1),
    );
  expect(put).toMatchObject({ 'reply:t': { later: true, text: 'so' } });
  const on = run(put, drafts.begun(reply))['reply:t'];
  expect(on).toMatchObject({ later: false, text: 'so', ask: false });
  expect(aside(run(put, drafts.begun(reply)))).toHaveLength(1);
});

test('what could not be sent is open again, and says why until it is changed', () => {
  const key = 'later:a',
    all = run({}, begin('k', 1), type('k', 'x'), later('k', key, 1)),
    back = run(all, drafts.refused({ key, why: 'gone' }));
  expect(back[key]).toMatchObject({ later: false, problem: 'gone' });
  expect(run(back, type(key, 'y'))[key]!.problem).toBeUndefined();
  expect(run(back, later(key, 'z', 2))[key]).not.toHaveProperty('problem');
  expect(run(all, drafts.refused({ key: 'none', why: '' }))).toEqual(all);
});

test('what a window takes over from another one', () => {
  const d = (key: string, text: string, later?: boolean) =>
      ({ key, text, ask: true, kind: 'reply', thread: 't', later }) as Draft,
    json = JSON.stringify;
  const mine = d('reply:t', 'a', true);
  // put aside there, changed there, sent there
  expect(follows('later:a', undefined, null, d('later:a', 'x', true))).toBe(
    true,
  );
  expect(follows('later:a', d('later:a', 'x', true), '', null)).toBe(true);
  expect(follows('reply:t', undefined, null, mine)).toBe(true);
  expect(follows('reply:t', mine, json(mine), null)).toBe(true);
  expect(follows('reply:t', mine, json(mine), d('reply:t', 'a', false))).toBe(
    true,
  );
  // both write: each has its own text
  const two = d('doc:a:1', 'mine');
  expect(follows('doc:a:1', two, json(two), d('doc:a:1', 'theirs'))).toBe(
    false,
  );
  expect(follows('doc:a:1', two, json(two), null)).toBe(false);
  expect(follows('doc:a:1', undefined, null, two)).toBe(false);
  const changed = d('reply:t', 'changed here', false);
  expect(follows('reply:t', changed, json(mine), null)).toBe(false);
});
