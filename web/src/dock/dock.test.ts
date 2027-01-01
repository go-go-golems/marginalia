import { describe, expect, it } from 'vitest';
import { dock, dockReducer, drawn, restored, saved, visible } from './slice.ts';
import {
  clean,
  layout,
  neighbour,
  resize,
  split,
  tile,
  tiles,
} from './tree.ts';

const start = restored(null);
type Action = Parameters<typeof dockReducer>[1];
const run = (...actions: Action[]) => actions.reduce(dockReducer, start);
// a tree in a few letters: row(ab*|c) is a tile with a and b beside one with c
const say = (n: ReturnType<typeof drawn>): string =>
  !n
    ? '-'
    : n.t === 'tile'
      ? n.views
          .map(v => v + (v === n.active && n.views.length > 1 ? '*' : ''))
          .join(' ')
      : `${n.dir}(${n.kids.map(say).join('|')})`;

describe('tree', () => {
  it('is cleaned of what is not allowed', () => {
    const t = clean(
      split('row', [
        tile('t1', ['a', 'b']),
        split('row', [tile('t2', ['a']), tile('t3', ['c'])]),
        split('col', [tile('t4', []), tile('t5', ['d'])]),
      ]),
    );
    expect(say(t)).toBe('row(a* b|c|d)');
    expect(t?.t === 'split' && t.sizes.reduce((a, b) => a + b)).toBeCloseTo(1);
  });
  it('gives each tile its place', () => {
    const t = split('row', [
        tile('t1', ['a']),
        split('col', [tile('t2', ['b']), tile('t3', ['c'])]),
      ]),
      l = layout(t, { x: 0, y: 0, w: 101, h: 81 });
    expect(l.tiles.map(r => [r.x, r.y, r.w, r.h])).toEqual([
      [0, 0, 50, 81],
      [51, 0, 50, 40],
      [51, 41, 50, 40],
    ]);
    expect(l.gutters.map(g => [g.at, g.i, g.dir])).toEqual(
      [
        [[1], 0, 'col'],
        [[], 0, 'row'],
      ].sort((a, b) => (a[0] as number[]).length - (b[0] as number[]).length),
    );
    expect(neighbour(l, 'a', 'right')?.id).toBe('t2');
    expect(neighbour(l, 'c', 'top')?.id).toBe('t2');
    expect(neighbour(l, 'c', 'left')?.id).toBe('t1');
    expect(neighbour(l, 'a', 'left')).toBeNull();
  });
  it('leaves both tiles at a gutter some room', () => {
    const t = resize(
      split('row', [tile('t1', ['a']), tile('t2', ['b'])]),
      [],
      0,
      0.01,
    );
    expect(t.t === 'split' && t.sizes).toEqual([0.08, 0.92]);
  });
});

describe('dock', () => {
  it('puts source beside a text, and the next source into the same tile', () => {
    const s = run(
      dock.opened({ key: '/lab/1' }),
      dock.opened({ key: '/src/a.c', beside: '/lab/1' }),
      dock.opened({ key: '/src/b.c', beside: '/lab/1' }),
      dock.opened({ key: '/lab/2' }),
    );
    expect(say(s.tree)).toBe('row(/lab/1 /lab/2*|/src/a.c /src/b.c*)');
    expect(s.focus).toBe('/lab/2');
  });
  it('keeps views in the order in which they were shown', () => {
    const s = run(
      dock.opened({ key: '/a' }),
      dock.opened({ key: '/b' }),
      dock.moved({ key: '/b', to: 't1', index: 0 }),
      dock.opened({ key: '/src/c' }),
      dock.moved({ key: '/a', to: 't2', index: 0 }),
    );
    expect(say(s.tree)).toBe('row(/b|/a* /src/c)');
    expect(s.shown).toEqual(['/a', '/b', '/src/c']);
  });
  it('splits a tile, but not one with this view alone', () => {
    const s = run(
      dock.opened({ key: '/a' }),
      dock.moved({ key: '/a', to: 't1', side: 'right' }),
      dock.opened({ key: '/b' }),
      dock.moved({ key: '/b', to: 't1', side: 'top' }),
    );
    expect(say(s.tree)).toBe('col(/b|/a)');
  });
  it('shows a neighbour when a view is closed', () => {
    const s = run(
      dock.opened({ key: '/a' }),
      dock.opened({ key: '/b' }),
      dock.opened({ key: '/c' }),
      dock.closed(['/c']),
    );
    expect(say(s.tree)).toBe('/a /b*');
    expect(s.focus).toBe('/b');
    expect(
      run(dock.opened({ key: '/a' }), dock.closed(['/a'])).focus,
    ).toBeNull();
  });
  it('shows the one between when those beside it are closed', () => {
    const open = ['/a', '/b', '/c', '/d'].map(key => dock.opened({ key })),
      // the view in use, and what is closed around /b
      left = (used: string, ...keys: string[]) => {
        const s = run(...open, dock.used(used), dock.closed(keys));
        return `${say(s.tree)} ${s.focus}`;
      };
    expect(left('/a', '/a', '/c', '/d')).toBe('/b /b');
    expect(left('/a', '/a')).toBe('/b* /c /d /b');
    expect(left('/d', '/c', '/d')).toBe('/a /b* /b');
    expect(left('/d', '/a')).toBe('/b /c /d* /d');
    // in a narrow window, the tabs of all tiles are in one strip
    const s = run(
      ...open,
      dock.opened({ key: '/src/x' }),
      dock.narrowed(true),
      dock.closed(['/a', '/b', '/c', '/src/x']),
      dock.narrowed(false),
    );
    expect(say(s.tree)).toBe('/d');
  });
  it('shows one tile in a narrow window and keeps the tree', () => {
    const s = run(
      dock.opened({ key: '/a' }),
      dock.opened({ key: '/src/b' }),
      dock.narrowed(true),
    );
    expect(say(drawn(s))).toBe('/a /src/b*');
    expect(visible(s)).toEqual(['/src/b']);
    expect(say(dockReducer(s, dock.narrowed(false)).tree)).toBe(
      'row(/a|/src/b)',
    );
  });
  it('arranges texts beside source', () => {
    const s = run(
      dock.opened({ key: '/a' }),
      dock.arranged({ how: 'row', read: '/', src: '/src/x' }),
    );
    expect(say(s.tree)).toBe('row(/a|/src/x)');
    expect(
      say(
        dockReducer(s, dock.arranged({ how: 'one', read: '/', src: '' })).tree,
      ),
    ).toBe('/a* /src/x');
  });
  it('is saved and read back, whatever is in the storage', () => {
    const s = run(dock.opened({ key: '/a' }), dock.opened({ key: '/src/b' }));
    expect(tiles(restored(JSON.parse(JSON.stringify(saved(s)))).tree)).toEqual(
      tiles(s.tree),
    );
    expect(restored({ tree: { t: 'split', kids: 3 } }).tree).toBeNull();
    expect(restored('x').tree).toBeNull();
  });
});
