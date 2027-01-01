// Opening what an address names, and keeping the browser's address and the dock
// in step.
import { flushSync } from 'react-dom';
import { dock, type DockState, kindOf, openKeys } from '../dock/slice.ts';
import { type Side, tileOf } from '../dock/tree.ts';
import { card } from '../state/card.ts';
import { params } from '../state/params.ts';
import { prefs } from '../state/prefs.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Store, Thunk } from '../state/store.ts';
import type { World } from '../text/world.ts';
import { type Address, labelOf, parse, pathOf, urlOf } from './address.ts';
import { reach } from './arrive.ts';

const PHONE = 800; // pixels: below, the list of files covers the text
const here = () => location.pathname + location.search + location.hash;
const push = (a: Address) => {
  if (here() !== urlOf(a)) history.pushState(null, '', urlOf(a));
};

// An address says everything that is set on the page: without a "?" all is as at the start.
const setBy =
  (a: Address): Thunk =>
  send => {
    if (a.kind === 'own') send(params.set({ page: a.key, set: a.set }));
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
      send(setBy(a));
      send(dock.opened({ key: a.key, into, beside }));
    });
    send(reach(a.key, a.hash));
  };
// beside the view "by", on that side of it, or without one among its tabs
export const openAt =
  (a: Address, by: string, side?: Side): Thunk =>
  (send, get) => {
    const to = tileOf(get().dock.tree, by);
    if (!to || get().dock.narrow) return send(open(urlOf(a)));
    push(a);
    flushSync(() => {
      send(card.hidden());
      send(setBy(a));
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
      key = s.dock.focus,
      set = key && s.params[key],
      url = (key ?? '/') + (set ? '?' + set : '');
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
    if (url === was) return;
    was = url;
    if (key) store.dispatch(prefs.used(key));
    if (location.pathname + location.search !== url)
      history.replaceState(null, '', url);
    document.title =
      (key ? labels(s.dock, w)(key).label + ' · ' : '') + w.config.title;
  };
  store.subscribe(follow);
  addEventListener('popstate', show);
}
