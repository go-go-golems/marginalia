// The dock's state: the tree of tiles, and which view and tile are in use.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import {
  clean,
  mapTile,
  newId,
  resize,
  restore,
  type Side,
  split,
  splitAt,
  tile,
  tileOf,
  tiles,
  type Tree,
  without,
} from './tree.ts';

export interface DockState {
  tree: Tree | null;
  focus: string | null; // the view that the person used last
  used: string[]; // ids of tiles, the last one was used last
  // Views that have been on the screen, in the order in which they first were.
  // Their elements stay in this order: one that React moves loses its scroll position
  shown: string[];
  narrow: boolean; // a narrow window shows one tile with every tab
}
export type Kind = 'read' | 'src'; // views of a kind share a tile
export const kindOf = (key: string): Kind =>
  /^\/(src|name)\//.test(key) ? 'src' : 'read';

const empty: DockState = {
  tree: null,
  focus: null,
  used: [],
  shown: [],
  narrow: false,
};

export const openKeys = (s: DockState) => tiles(s.tree).flatMap(t => t.views);
// what is drawn: the tree, or in a narrow window one tile. The tree itself is kept
export function drawn(s: DockState): Tree | null {
  if (!s.tree || !s.narrow) return s.tree;
  const all = openKeys(s);
  return tile('narrow', all, s.focus ?? all[0]);
}
export const visible = (s: DockState) => tiles(drawn(s)).map(t => t.active);

// After each change: the tree is valid, something is in use, and views that are
// closed are forgotten.
function settle(s: DockState): DockState {
  const tree = clean(s.tree),
    all = tiles(tree),
    recent = [...s.used].reverse().find(id => all.some(t => t.id === id)),
    focus =
      s.focus && tileOf(tree, s.focus)
        ? s.focus
        : ((all.find(t => t.id === recent) ?? all[0])?.active ?? null),
    next = {
      ...s,
      tree,
      focus,
      used: s.used.filter(id => all.some(t => t.id === id)),
    },
    open = openKeys(next),
    kept = s.shown.filter(k => open.includes(k));
  return {
    ...next,
    shown: [...kept, ...visible(next).filter(k => !kept.includes(k))],
  };
}
// this view is in front, and in use
function use(s: DockState, key: string): DockState {
  const t = tileOf(s.tree, key);
  if (!s.tree || !t) return s;
  return {
    ...s,
    tree: mapTile(s.tree, t.id, () => ({ ...t, active: key })),
    focus: key,
    used: [...s.used.filter(id => id !== t.id), t.id],
  };
}

export interface Open {
  key: string;
  into?: string; // the tile that was asked for
  beside?: string; // this view's tile stays as it is, so that both can be read
}
// A view that is not open yet comes into the tile asked for, else into the last
// used one with views of its kind, else into a new one.
function open(s: DockState, { key, into, beside }: Open): DockState {
  if (tileOf(s.tree, key)) return use(s, key);
  if (!s.tree) return use({ ...s, tree: tile(newId(null), [key]) }, key);
  const kind = kindOf(key),
    turn = (id: string) => s.used.indexOf(id),
    all = tiles(s.tree).sort((a, b) => turn(b.id) - turn(a.id)),
    busy = beside && !s.narrow ? tileOf(s.tree, beside)?.id : undefined,
    free = all.filter(t => t.id !== busy),
    to =
      all.find(t => t.id === into) ??
      free.find(t => t.views.some(k => kindOf(k) === kind)) ??
      (kind !== 'src' || busy ? free[0] : undefined);
  const tree = to
    ? mapTile(s.tree, to.id, () => {
        const i = to.views.indexOf(to.active) + 1;
        return { ...to, views: to.views.toSpliced(i, 0, key) };
      })
    : splitAt(
        s.tree,
        all[0]!.id,
        kind === 'src' ? 'right' : 'left',
        tile(newId(s.tree), [key]),
      );
  return use({ ...s, tree }, key);
}

export interface Move {
  key: string;
  to: string; // the id of a tile
  side?: Side; // a new tile there; without it the view comes among its tabs
  index?: number;
}
function move(s: DockState, { key, to, side, index }: Move): DockState {
  if (!s.tree) return s;
  const from = tileOf(s.tree, key),
    goal = tiles(s.tree).find(t => t.id === to);
  if (!goal || (side && from === goal && from.views.length === 1)) return s;
  if (side) {
    const fresh = tile(newId(s.tree), [key]);
    return use(
      { ...s, tree: splitAt(without(s.tree, key), to, side, fresh) },
      key,
    );
  }
  let i = index ?? goal.views.length;
  if (from === goal && goal.views.indexOf(key) < i) i--;
  const tree = mapTile(without(s.tree, key), to, t =>
    t.t === 'tile' ? { ...t, views: t.views.toSpliced(i, 0, key) } : t,
  );
  return use({ ...s, tree }, key);
}

export type Arrangement = 'row' | 'col' | 'one';
const HALVES = [0.45, 0.55]; // so that 80 columns of source fit
export interface Arrange {
  how: Arrangement;
  read: string; // what is shown if nothing of this kind is open
  src: string;
}
function arrange(s: DockState, { how, read, src }: Arrange): DockState {
  const all = openKeys(s),
    seen = visible(s),
    front = (keys: string[]) =>
      keys.find(k => k === s.focus) ?? keys.find(k => seen.includes(k)),
    one = (id: string, keys: string[]) => tile(id, keys, front(keys)),
    some = (kind: Kind, otherwise: string) => {
      const keys = all.filter(k => kindOf(k) === kind);
      return keys.length ? keys : [otherwise];
    };
  return {
    ...s,
    tree:
      how === 'one'
        ? one('t1', all)
        : split(
            how,
            [one('t1', some('read', read)), one('t2', some('src', src))],
            how === 'row' ? HALVES : undefined,
          ),
  };
}

export const saved = (s: DockState) => ({ tree: s.tree, focus: s.focus });
export const restored = (x: unknown): DockState => {
  const o = x as { tree?: unknown; focus?: unknown } | null;
  return settle({
    ...empty,
    tree: restore(o?.tree),
    focus: typeof o?.focus === 'string' ? o.focus : null,
  });
};

const slice = createSlice({
  name: 'dock',
  initialState: empty,
  reducers: {
    opened: (s, a: PayloadAction<Open>) => settle(open(s, a.payload)),
    moved: (s, a: PayloadAction<Move>) => settle(move(s, a.payload)),
    used: (s, a: PayloadAction<string>) => settle(use(s, a.payload)),
    closed: (s, a: PayloadAction<string[]>) =>
      settle({
        ...s,
        tree: s.tree && a.payload.reduce((n, key) => without(n, key), s.tree),
      }),
    arranged: (s, a: PayloadAction<Arrange>) => settle(arrange(s, a.payload)),
    resized: (
      s,
      a: PayloadAction<{ at: number[]; i: number; share: number }>,
    ) => ({
      ...s,
      tree:
        s.tree && resize(s.tree, a.payload.at, a.payload.i, a.payload.share),
    }),
    narrowed: (s, a: PayloadAction<boolean>) =>
      settle({ ...s, narrow: a.payload }),
  },
});
export const dock = slice.actions;
export const dockReducer = slice.reducer;
