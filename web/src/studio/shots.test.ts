import { expect, test } from 'vitest';
import type { Picture, Round, StudioWork, Thread } from '../api/types.ts';
import type { Draft } from '../state/drafts.ts';
import {
  lookAt,
  pick,
  pictureURL,
  roundName,
  targetOf,
  threadsOn,
  viewsOf,
  writtenOn,
} from './shots.ts';

const picture = (file: string, view: string): Picture => ({
    file: 'evening/' + file,
    name: file,
    view,
    sheet: !view,
    w: 3,
    h: 2,
    at: 0,
  }),
  round = (key: string, n: number | null, ...pictures: Picture[]) =>
    ({ key, n, pictures }) as Round,
  one = round('1', 1, picture('1-a.jpg', 'a'), picture('1-b.jpg', 'b')),
  two = round(
    '2',
    2,
    picture('2-sheet.jpg', ''),
    picture('2-c.jpg', 'c'),
    picture('2-a.jpg', 'a'),
  ),
  bare = round('first look', null),
  all = [one, two, bare];

test('what is shown in several rounds is one view', () => {
  const views = viewsOf(all);
  expect(views.map(v => v.name)).toEqual(['c', 'a', 'b', 'sheet']);
  expect(views[1]!.shots.map(s => s.round.key)).toEqual(['1', '2']);
});
test('the newest picture, until somebody chooses another one', () => {
  expect(pick(all)?.picture?.file).toBe('evening/2-c.jpg');
  expect(pick(all, { round: '1', file: '1-b.jpg' })?.picture?.view).toBe('b');
  expect(pick(all, { round: 'first look' })).toEqual({
    round: bare,
    picture: null,
  });
  expect(pick(all, { round: 'gone' })?.round.key).toBe('2');
  expect(pick([])).toBeNull();
});
test('another round is seen from the same place', () => {
  const a = one.pictures[0]!,
    b = one.pictures[1]!;
  expect(lookAt(all, { round: '2' }, a)?.file).toBe('2-a.jpg');
  expect(lookAt(all, { round: '2' }, b)?.file).toBe('2-c.jpg');
  expect(lookAt(all, { file: '1-b.jpg' })?.round).toBe('1');
  expect(lookAt(all, { file: 'x.jpg' })).toBeNull();
  expect(lookAt(all, {})).toBeNull();
});
test('the names in an address', () => {
  const p = picture('5-r2-a:b@c.jpg', 'a'),
    // Go does not escape these two signs, and we do
    url = '/studio/picture/evening/5-r2-a:b@c.jpg';
  expect(pictureURL('evening', p)).not.toBe(url);
  expect(targetOf(pictureURL('evening', p))).toEqual(targetOf(url));
  const t = { url } as Thread;
  expect(threadsOn([t], 'picture', '5-r2-a:b@c.jpg')).toEqual([t]);
  expect(threadsOn([t], 'work')).toEqual([]);
  expect(targetOf(null).kind).toBe('');
});
test('what somebody writes about, and not what they write elsewhere', () => {
  const on = (url: string | null) =>
      ({ kind: 'comment', on: url ? { url } : null }) as Draft,
    reply = { kind: 'reply', thread: 't1' } as Draft,
    w = {
      id: 'evening',
      threads: [{ id: 't1', url: '/studio/round/evening/2' }],
    } as StudioWork;
  expect(writtenOn([on('/studio/round/evening/1')], w)).toMatch(/1$/);
  expect(writtenOn([on('/studio/picture/evening/a.jpg')], w)).toMatch(/a.jpg$/);
  expect(writtenOn([on(null), reply], w)).toBe('/studio/round/evening/2');
  const others = ['/studio/round/mist/1', '/studio/work/evening', '/studio'];
  expect(writtenOn(others.map(on), w)).toBeUndefined();
  expect(writtenOn([reply], { ...w, threads: [] })).toBeUndefined();
});
test('the names of rounds', () => {
  expect(roundName(one)).toBe('Round 1');
  expect(roundName(bare)).toBe('first look');
  expect(roundName(round('loose-3000', null))).toBe('Outside of the rounds');
});
