// Going to a place in a view: #L12, #L12-14, #t-THREAD or #a-heading, and in a work of
// the studio #p-PICTURE or #r-ROUND. The view may
// still have to load, so the place is kept until it is there.
import { flushSync } from 'react-dom';
import { up } from '../shell/inside.ts';
import { prefs } from '../state/prefs.ts';
import type { Thunk } from '../state/store.ts';
import { lookFor } from '../studio/look.ts';

const goals = new Map<string, string>(); // key of a view -> the place to go to
export const viewElement = (key: string) =>
  document.querySelector<HTMLElement>(`.dview[data-key="${CSS.escape(key)}"]`);
export const viewAround = (e: Element | null | undefined) => up(e, '.dview');
export const scroller = (view: Element) =>
  view.querySelector<HTMLElement>('.vscroll');

const flash = (e: Element) => {
  e.classList.remove('flash');
  void (e as HTMLElement).offsetWidth; // so that it begins anew
  e.classList.add('flash');
};
export function scrollTo(view: Element, e: Element, room = 30) {
  const sc = scroller(view);
  if (sc)
    sc.scrollTop +=
      e.getBoundingClientRect().top - sc.getBoundingClientRect().top - room;
}

const isSeen = (view: Element, e: Element) => {
  const box = scroller(view)!.getBoundingClientRect(),
    r = e.getBoundingClientRect();
  return r.top >= box.top && r.bottom <= box.bottom;
};

interface Goal {
  scroll: Element;
  room: number;
  flash: Element[];
  gently?: boolean; // stay, if one can see it already
}
// A heading, or a block of HTML with this id. GitHub writes a--b for "a & b", but a
// heading can also have -- itself.
function placeIn(blocks: HTMLElement[], to: string) {
  const heading = (s: string) => blocks.find(b => b.dataset.slug === s);
  return (
    heading(to) ??
    blocks.find(b => b.dataset.ids?.split(' ').includes(to)) ??
    heading(to.replace(/-+/g, '-'))
  );
}
function find(view: Element, hash: string): Goal | null {
  const thread = /^#t-(\w+)$/.exec(hash)?.[1],
    lines = /^#L(\d+)(?:-(\d+))?$/.exec(hash),
    all = <E extends Element>(s: string) => [...view.querySelectorAll<E>(s)];
  if (thread) {
    const e = view.querySelector(`.thread[data-id="${thread}"]`);
    return e && { scroll: e, room: 70, flash: [e] };
  }
  if (/^#[pr]-/.test(hash)) {
    const e = view.querySelector(hash[1] === 'p' ? '.stage' : '.round');
    return e && { scroll: e, room: 44, flash: [], gently: true };
  }
  if (lines && view.matches('.file')) {
    const a = +lines[1]!,
      b = Math.min(+(lines[2] ?? a), a + 400),
      some = all<HTMLElement>('.ln[data-n]').slice(a - 1, b);
    // a few lines above it as well: the comment that explains it is there
    return some[0] ? { scroll: some[0], room: 110, flash: some } : null;
  }
  // a line of a listing, or else the paragraph with it
  const a = +(lines?.[1] ?? 0),
    b = Math.min(+(lines?.[2] ?? a), a + 400),
    code = lines
      ? all<HTMLElement>('.cl').filter(
          x => +x.dataset.n! >= a && +x.dataset.n! <= b,
        )
      : [];
  if (code[0]) return { scroll: code[0], room: 110, flash: code };
  const e = lines
    ? // a view can change the order of the sections
      all<HTMLElement>('.blk')
        .filter(x => +x.dataset.a! <= +lines[1]!)
        .sort((x, y) => +y.dataset.a! - +x.dataset.a!)[0]
    : placeIn(all<HTMLElement>('.blk'), hash.slice(1));
  return e ? { scroll: e, room: 16, flash: [e] } : null;
}

// A view calls this when its content is there, and open() for one that is.
export const arrive =
  (key: string): Thunk =>
  send => {
    const hash = goals.get(key),
      view = viewElement(key);
    if (!hash || !view?.querySelector('.ln, .blk, .page')) return;
    send(lookFor(key, hash));
    const goal = find(view, hash);
    if (!goal) return;
    goals.delete(key);
    // it may be in a part, or be a thread, that is folded
    const id = /^#t-(\w+)$/.exec(hash)?.[1],
      around = goal.scroll.closest<HTMLElement>('[data-under]');
    flushSync(() => {
      if (id) send(prefs.foldThreads({ [id]: true }));
      const under = JSON.parse(around?.dataset.under ?? '[]') as string[];
      send(prefs.fold(Object.fromEntries(under.map(x => [x, false]))));
    });
    if (!goal.gently || !isSeen(view, goal.scroll))
      scrollTo(view, goal.scroll, goal.room);
    goal.flash.forEach(flash);
  };
export const reach =
  (key: string, hash: string): Thunk =>
  send => {
    if (!hash) return;
    goals.set(key, decodeURIComponent(hash));
    send(arrive(key));
  };
