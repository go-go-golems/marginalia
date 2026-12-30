// Going to a place in a view: #L12, #L12-14, #t-THREAD or #a-heading. The view may
// still have to load, so the place is kept until it is there.
import { flushSync } from 'react-dom';
import { prefs } from '../state/prefs.ts';
import type { Thunk } from '../state/store.ts';

const goals = new Map<string, string>(); // key of a view -> the place to go to
export const viewElement = (key: string) =>
  document.querySelector<HTMLElement>(`.dview[data-key="${CSS.escape(key)}"]`);
export const viewAround = (e: Element | null | undefined) =>
  e?.closest<HTMLElement>('.dview') ?? null;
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

interface Goal {
  scroll: Element;
  room: number;
  flash: Element[];
}
function find(view: Element, hash: string): Goal | null {
  const thread = /^#t-(\w+)$/.exec(hash)?.[1],
    lines = /^#L(\d+)(?:-(\d+))?$/.exec(hash),
    all = <E extends Element>(s: string) => [...view.querySelectorAll<E>(s)];
  if (thread) {
    const e = view.querySelector(`.thread[data-id="${thread}"]`);
    return e && { scroll: e, room: 70, flash: [e] };
  }
  if (lines && view.matches('.file')) {
    const a = +lines[1]!,
      b = Math.min(+(lines[2] ?? a), a + 400),
      some = all<HTMLElement>('.ln[data-n]').slice(a - 1, b);
    // a few lines above it as well: the comment that explains it is there
    return some[0] ? { scroll: some[0], room: 110, flash: some } : null;
  }
  const e = lines
    ? all<HTMLElement>('.blk').findLast(x => +x.dataset.a! <= +lines[1]!)
    : (all<HTMLElement>('.blk[data-slug]').find(
        // GitHub writes a--b for "a & b"
        x => x.dataset.slug === hash.slice(1).replace(/-+/g, '-'),
      ) ??
      all<HTMLElement>('.blk[data-ids]').find(x =>
        x.dataset.ids!.split(' ').includes(hash.slice(1)),
      ));
  return e ? { scroll: e, room: 16, flash: [e] } : null;
}

// A view calls this when its content is there, and open() for one that is.
export const arrive =
  (key: string): Thunk =>
  send => {
    const hash = goals.get(key),
      view = viewElement(key);
    if (!hash || !view?.querySelector('.ln, .blk, .page')) return;
    const goal = find(view, hash);
    if (!goal) return;
    goals.delete(key);
    // it may be in a part, or be a thread, that is folded
    const id = /^#t-(\w+)$/.exec(hash)?.[1],
      around = goal.scroll.closest<HTMLElement>('[data-under]');
    flushSync(() => {
      if (id) send(prefs.foldThreads({ [id]: true }));
      for (const item of JSON.parse(around?.dataset.under ?? '[]'))
        send(prefs.toggle({ list: 'folded', item, on: false }));
    });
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
