import { expect, test } from 'vitest';
import type { Config } from '../api/types.ts';
import { makeWorld } from '../text/world.ts';
import { labelOf, parse } from './address.ts';

const labs = {
    name: 'Labs',
    one: 'Lab',
    files: 'labs/*.md',
    about: '',
    facet: '',
    milestone: 'lab-',
    home: true,
    address: '/',
  },
  reports = {
    ...labs,
    name: 'Reports',
    about: 'What we know.',
    milestone: '',
    home: false,
    address: '/reports',
  },
  config = {
    title: 'Sample',
    milestone: 'lab-',
    collections: [labs, reports],
    source: {},
    glossary: {},
  } as unknown as Config,
  lab = {
    path: 'labs/01-start.md',
    title: 'Start',
    n: 1,
    slug: '01-start',
  },
  world = makeWorld(
    config,
    ['labs/01-start.md', 'boot/main.c', 'user/main.c'],
    [],
    [
      { ...labs, texts: [lab] },
      { ...reports, texts: [] },
    ] as unknown as Parameters<typeof makeWorld>[3],
  ),
  kind = (url: string) => parse(url, world)?.kind,
  label = (url: string, others?: string[]) =>
    labelOf(parse(url, world)!, world, others);

test('what an address shows', () => {
  expect(kind('/')).toBe('home');
  expect(kind('/tickets')).toBe('plain');
  expect(kind('/reports')).toBe('list');
  expect(kind('/ticket/A-1')).toBe('ticket');
  expect(kind('/nothing')).toBeUndefined();
  expect(kind('https://example.com/')).toBeUndefined();
  expect(kind('/constructor')).toBeUndefined();
});
test('a text has one address, so it cannot be open twice', () => {
  expect(parse('/doc/labs/01-start.md#x', world)).toEqual(
    parse('/lab/01-start#x', world),
  );
});
test('a version belongs to the address, a line does not', () => {
  const a = parse('/src/boot/main.c?at=lab-01#L3', world)!;
  expect([a.key, a.hash]).toEqual(['/src/boot/main.c?at=lab-01', '#L3']);
  expect(parse('/src/boot/main.c?at=evil', world)!.key).toBe(
    '/src/boot/main.c',
  );
});
test('labels tell two files of the same name apart', () => {
  expect(label('/lab/01-start').label).toBe('Lab 1');
  expect(label('/src/boot/main.c').small).toBe('');
  expect(label('/src/boot/main.c', ['user/main.c']).small).toBe('boot');
});
test('pictures and rounds of the studio are places in the page of a work', () => {
  const studio = { ...world, config: { ...config, studio: true } },
    at = (url: string) => {
      const a = parse(url, studio);
      return a && a.key + a.hash;
    };
  expect(parse('/studio', studio)?.kind).toBe('studio');
  expect(parse('/studio/plan', studio)).toMatchObject({ page: 'plan' });
  expect(at('/studio/picture/evening/12-r1-a.jpg')).toBe(
    '/studio/work/evening#p-12-r1-a.jpg',
  );
  expect(at('/studio/round/director/first%20look')).toBe(
    '/studio/work/director#r-first%20look',
  );
  // a comment on a picture is a closer place than the picture
  expect(at('/studio/picture/evening/12-r1-a.jpg#t-ab12')).toBe(
    '/studio/work/evening#t-ab12',
  );
  expect(at('/studio/paper/evening/brief-1')).toBe(
    '/studio/paper/evening/brief-1',
  );
  for (const no of ['/studio/paper/evening', '/studio/work', '/studio/x/y'])
    expect(parse(no, studio), no).toBeNull();
  expect(parse('/studio', world)).toBeNull();
  const label = (url: string) => {
    const l = labelOf(parse(url, studio)!, studio);
    return [l.label, l.small];
  };
  expect(label('/studio/paper/evening/notes-2')).toEqual([
    'Notes 2',
    'evening',
  ]);
  expect(label('/studio/paper/evening/brief-1')).toEqual(['Brief', 'evening']);
});
