// Opening what an address names, and keeping the browser's address and the dock
// in step.
import { flushSync } from 'react-dom';
import { dock, type DockState, kindOf, openKeys } from '../dock/slice.ts';
import { type Side, tileOf } from '../dock/tree.ts';
import { card } from '../state/card.ts';
import { prefs } from '../state/prefs.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Store, Thunk } from '../state/store.ts';
import type { World } from '../text/world.ts';
import { type Address, labelOf, parse, pathOf } from './address.ts';
import { reach } from './arrive.ts';

export const PHONE = 800; // pixels: below, the list of files covers the text
const here = () => location.pathname + location.search + location.hash;
const push = (a: Address) => {
  if (here() !== a.key + a.hash) history.pushState(null, '', a.key + a.hash);
};

export interface How {
  from?: string | null; // the view with the link
  into?: string; // a tile
  silent?: boolean; // the browser has this address already
}
export const open =
  (url: string, { from, into, silent }: How = {}): Thunk =>
  (send, get) => {
    const w = selectWorld(get()),
      a = w && parse(url, w);
    if (!a) return;
    if (!silent) push(a);
    // source that is opened from a text stands beside that text
    const beside = from && kindOf(from) !== kindOf(a.key) ? from : undefined;
    flushSync(() => {
      send(card.hidden());
      if (innerWidth < PHONE) send(prefs.set({ hideFiles: true }));
      send(dock.opened({ key: a.key, into, beside }));
    });
    send(reach(a.key, a.hash));
  };
// beside the view "by", on that side of it, or without one among its tabs
export const openAt =
  (a: Address, by: string, side?: Side): Thunk =>
  (send, get) => {
    const to = tileOf(get().dock.tree, by);
    if (!to || get().dock.narrow) return send(open(a.key + a.hash));
    push(a);
    flushSync(() => {
      send(card.hidden());
      send(dock.opened({ key: a.key, into: to.id }));
      send(dock.moved({ key: a.key, to: to.id, side }));
    });
    send(reach(a.key, a.hash));
  };

const pathsOf = (s: DockState, w: World) =>
  openKeys(s).flatMap(k => pathOf(parse(k, w)) ?? []);
export const labels = (s: DockState, w: World) => {
  const paths = pathsOf(s, w);
  return (key: string) => {
    const a = parse(key, w);
    return a
      ? labelOf(a, w, paths)
      : { label: key, small: '', hint: 'There is no such page.' };
  };
};

// The page begins with what the browser's address names. After that, whatever
// changes the view in use, the address and the window's title follow.
export function followFocus(store: Store) {
  let begun = false,
    was: string | null = null;
  const show = () => store.dispatch(open(here(), { silent: true }));
  const follow = () => {
    const s = store.getState(),
      w = selectWorld(s),
      key = s.dock.focus;
    if (!w) return;
    if (!begun) {
      begun = true;
      // not in here: the others are still to hear of this change
      queueMicrotask(() => {
        show();
        follow();
      });
      return;
    }
    if (key === was) return;
    was = key;
    if (location.pathname + location.search !== (key ?? '/'))
      history.replaceState(null, '', key ?? '/');
    document.title =
      (key ? labels(s.dock, w)(key).label + ' · ' : '') + w.config.title;
  };
  store.subscribe(follow);
  addEventListener('popstate', show);
}
