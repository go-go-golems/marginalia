// The arrangement of tiles, as a tree of values. Every function gives back a new
// tree and leaves the old one as it was.
export interface Tile {
  t: 'tile';
  id: string;
  views: string[]; // keys, in the order of the tabs
  active: string;
}
export interface Split {
  t: 'split';
  dir: Direction;
  kids: Tree[];
  sizes: number[]; // fractions that sum to 1
}
export type Direction = 'row' | 'col';
export type Side = 'left' | 'right' | 'top' | 'bottom';
export type Tree = Tile | Split;

export const tiles = (n: Tree | null): Tile[] =>
  !n ? [] : n.t === 'tile' ? [n] : n.kids.flatMap(tiles);
export const tileOf = (n: Tree | null, key: string) =>
  tiles(n).find(t => t.views.includes(key));

// an id that no tile of the tree has
export const newId = (n: Tree | null) =>
  't' + (1 + Math.max(0, ...tiles(n).map(t => +t.id.slice(1) || 0)));
export const tile = (id: string, views: string[], active?: string): Tile => ({
  t: 'tile',
  id,
  views,
  active: active ?? views[0] ?? '',
});
export const split = (
  dir: Direction,
  kids: Tree[],
  sizes: number[] = kids.map(() => 1 / kids.length),
): Split => ({ t: 'split', dir, kids, sizes });

export const mapTile = (
  n: Tree,
  id: string,
  change: (t: Tile) => Tree,
): Tree =>
  n.t === 'split'
    ? { ...n, kids: n.kids.map(k => mapTile(k, id, change)) }
    : n.id === id
      ? change(n)
      : n;

// Without what is not allowed: a view twice, a tile without views, a split with
// one child, and a split inside another of the same direction.
export function clean(n: Tree | null, seen = new Set<string>()): Tree | null {
  if (!n) return null;
  if (n.t === 'tile') {
    const views = n.views.filter(k => !seen.has(k) && seen.add(k));
    return views.length
      ? tile(n.id, views, views.includes(n.active) ? n.active : views[0])
      : null;
  }
  const kids: Tree[] = [],
    sizes: number[] = [];
  n.kids.forEach((k, i) => {
    const c = clean(k, seen),
      s = n.sizes[i]! > 0 ? n.sizes[i]! : 1 / n.kids.length;
    if (!c) return;
    if (c.t === 'split' && c.dir === n.dir) {
      kids.push(...c.kids);
      sizes.push(...c.sizes.map(x => x * s));
    } else {
      kids.push(c);
      sizes.push(s);
    }
  });
  if (kids.length < 2) return kids[0] ?? null;
  const sum = sizes.reduce((a, b) => a + b, 0);
  return split(
    n.dir,
    kids,
    sizes.map(s => s / sum),
  );
}

// a new tile beside the tile with that id
export const splitAt = (n: Tree, id: string, side: Side, fresh: Tile): Tree =>
  mapTile(n, id, t =>
    split(
      side === 'left' || side === 'right' ? 'row' : 'col',
      side === 'left' || side === 'top' ? [fresh, t] : [t, fresh],
    ),
  );

// a view is taken out of its tile; its neighbour comes to the front
export function without(n: Tree, key: string): Tree {
  const t = tileOf(n, key);
  if (!t) return n;
  const i = t.views.indexOf(key),
    views = t.views.filter(k => k !== key),
    next = views[Math.max(0, i - 1)] ?? '';
  return mapTile(n, t.id, () => ({
    ...t,
    views,
    active: t.active === key ? next : t.active,
  }));
}

// ---- where everything is, in pixels
export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}
export interface Gutter extends Box {
  at: number[]; // the way to its split from the top: which child, and so on
  i: number; // it is behind this child
  dir: Direction;
  both: number; // the pixels of the two tiles beside it
  share: number; // of the two tiles beside it, the first one's part
}
export interface Layout {
  tiles: (Box & { tile: Tile })[];
  gutters: Gutter[];
}
export function layout(
  n: Tree,
  box: Box,
  at: number[] = [],
  out: Layout = { tiles: [], gutters: [] },
): Layout {
  const { x, y, w, h } = box;
  if (n.t === 'tile') {
    out.tiles.push({ tile: n, ...box });
    return out;
  }
  const row = n.dir === 'row',
    room = (row ? w : h) - (n.kids.length - 1);
  let from = 0;
  n.kids.forEach((k, i) => {
    const size = Math.max(0, room * n.sizes[i]!),
      here = row
        ? { x: x + from, y, w: size, h }
        : { x, y: y + from, w, h: size };
    layout(k, here, [...at, i], out);
    from += size;
    if (i === n.kids.length - 1) return;
    out.gutters.push({
      at,
      i,
      dir: n.dir,
      both: room * (n.sizes[i]! + n.sizes[i + 1]!),
      share: n.sizes[i]! / (n.sizes[i]! + n.sizes[i + 1]!),
      ...(row
        ? { x: x + from, y, w: 1, h }
        : { x, y: y + from, w, h: 1 }),
    });
    from += 1;
  });
  return out;
}

const LEAST = 0.08; // of a split: the smallest part a gutter leaves
// share: which part the tile before the gutter gets, of both beside it
export function resize(n: Tree, at: number[], i: number, share: number): Tree {
  if (n.t === 'tile') return n;
  const [first, ...rest] = at;
  if (first !== undefined)
    return {
      ...n,
      kids: n.kids.map((k, j) => (j === first ? resize(k, rest, i, share) : k)),
    };
  const both = n.sizes[i]! + n.sizes[i + 1]!;
  if (both <= 2 * LEAST) return n;
  const a = Math.max(LEAST, Math.min(both - LEAST, share * both));
  return {
    ...n,
    sizes: n.sizes.map((s, j) => (j === i ? a : j === i + 1 ? both - a : s)),
  };
}

// the next tile on a side of the one that shows this view
export function neighbour(l: Layout, key: string, side: Side): Tile | null {
  const me = l.tiles.find(r => r.tile.views.includes(key));
  if (!me) return null;
  const row = side === 'left' || side === 'right',
    before = side === 'left' || side === 'top',
    begin = (r: Box) => (row ? r.x : r.y),
    end = (r: Box) => (row ? r.x + r.w : r.y + r.h),
    middle = (r: Box) => (row ? r.y + r.h / 2 : r.x + r.w / 2);
  return (
    l.tiles
      .filter(r => r !== me)
      .map(r => ({
        tile: r.tile,
        gap: before ? begin(me) - end(r) : begin(r) - end(me),
        off: Math.abs(middle(r) - middle(me)),
      }))
      .filter(c => c.gap > -2)
      .sort((a, b) => a.gap - b.gap || a.off - b.off)[0]?.tile ?? null
  );
}

// a tree that was saved; null if it is not one
export function restore(x: unknown): Tree | null {
  const n = x as Partial<Tile> & Partial<Split>;
  if (n?.t === 'tile' && Array.isArray(n.views))
    return tile(String(n.id), n.views.map(String), String(n.active));
  if (n?.t !== 'split' || !Array.isArray(n.kids) || !Array.isArray(n.sizes))
    return null;
  const kids = n.kids.map(restore).filter(k => k !== null);
  return split(n.dir === 'col' ? 'col' : 'row', kids, n.sizes.map(Number));
}
