import { expect, test } from 'vitest';
import type { Config } from '../api/types.ts';
import { folderAt, makeWorld } from '../text/world.ts';
import { labelOf, parse, urlOf } from './address.ts';

const labs = {
    name: 'Labs',
    one: 'Lab',
    files: 'labs/*.md',
    about: '',
    facet: '',
    milestone: 'lab-',
    home: true,
    address: '/',
    below: '/texts/labs',
  },
  reports = {
    ...labs,
    name: 'Reports',
    about: 'What we know.',
    milestone: '',
    home: false,
    address: '/reports',
    below: '/reports',
  },
  config = {
    pages: [{ title: 'Recent work', address: '/team/recent' }],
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
    {
      '/tickets': {
        folders: [
          {
            title: '2026',
            to: '/tickets/2026',
            n: 2,
            folders: [
              { title: 'June', to: '/tickets/2026/06', n: 1, list: ['a'] },
              { title: 'Page tables', to: '/tickets/2026/page%20tables', n: 1 },
            ],
          },
          { title: '20', to: '/tickets/20', n: 1, list: ['b'] },
        ],
      },
    },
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
test('folders have addresses below those of their list', () => {
  const said = (url: string) => {
    const l = label(url);
    return [kind(url), l.label, l.small];
  };
  expect(said('/tickets/2026')).toEqual(['folder', '2026', 'Tickets']);
  expect(said('/tickets/2026/06')).toEqual(['folder', 'June', '2026']);
  expect(said('/tickets/20')).toEqual(['folder', '20', 'Tickets']);
  // the browser writes a space as %20, and a person may write a letter so, too
  for (const u of [
    '/tickets/2026/page tables',
    '/tickets/2026/p%61ge%20tables',
  ])
    expect(parse(u, world)!.key).toBe('/tickets/2026/page%20tables');
  const way = (to: string) => folderAt(world, to)?.way.map(f => f.title);
  expect(way('/tickets/2026/06')).toEqual(['2026', 'June']);
  expect(way('/tickets/2026/07/x'), 'the last that is there').toEqual(['2026']);
  expect(way('/tickets/2027')).toEqual([]);
  expect(way('/texts/labs/x')).toEqual([]);
  expect(way('/tickets')).toBeUndefined();
  expect(said('/tickets/2026/07')).toEqual(['folder', '07', 'Tickets']);
});
test('a page of a script, with what is set on it', () => {
  const a = parse('/team/recent?many=5&status=a%20b#x', world)!;
  // one view, whatever is set
  expect(a).toMatchObject({ kind: 'own', key: '/team/recent' });
  expect(urlOf(a)).toBe('/team/recent?many=5&status=a%20b#x');
  expect(urlOf(parse('/team/recent', world)!)).toBe('/team/recent');
  expect(labelOf(a, world).label).toBe('Recent work');
  expect(parse('/team/other', world)).toBeNull();
  expect(urlOf(parse('/tickets?many=5', world)!)).toBe('/tickets');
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
