// What I see of the others: a flag where somebody points, and what they select, in
// their colour. It is drawn past React, into the .flags of each view, because it
// moves many times a second.
import type { Place } from '../api/types.ts';
import { visible } from '../dock/slice.ts';
import { parse, pathOf } from '../navigation/address.ts';
import { scroller, viewElement } from '../navigation/arrive.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Store } from '../state/store.ts';
import { placeOf } from './spots.ts';

export const COLOURS = [0, 1, 2, 3, 4, 5, 6, 7];
const STILL = 5000, // milliseconds; then the name is hardly visible
  AGAIN = 500; // the text may move below them: a comment, another width
export const called = (p: { name: string }) => p.name || 'Guest';

interface Flag {
  element: HTMLElement;
  spot: string;
  timer?: ReturnType<typeof setTimeout>;
}

// the character behind a place, or the edge of the one before it: a range without a
// character has no size in some browsers
function rectOf([node, i]: [Node, number]): DOMRect | null {
  const r = document.createRange(),
    length = node instanceof Text ? node.length : 0,
    end = length > 0 && i === length;
  r.setStart(node, end ? i - 1 : i);
  if (length) r.setEnd(node, Math.min(i + 1, length));
  let b = r.getClientRects()[0] ?? r.getBoundingClientRect();
  if (end) b = new DOMRect(b.right, b.top, 0, b.height);
  if (!b.height && node.parentElement)
    b = node.parentElement.getBoundingClientRect();
  return b.height ? b : null; // without height it is folded away
}

export function showOthers(store: Store) {
  const flags = new Map<string, Flag>(); // view and window -> their flag

  function put(view: HTMLElement, p: Place, key: string): boolean {
    const at = p.point && placeOf(view, p.point),
      b = at && rectOf(at),
      sc = scroller(view);
    if (!b || !sc) return false;
    let f = flags.get(key);
    if (!f) {
      const element = document.createElement('div');
      element.append(document.createElement('span'));
      flags.set(key, (f = { element, spot: '' }));
    }
    const e = f.element,
      home = sc.querySelector(':scope > .flags')!,
      box = sc.getBoundingClientRect(),
      x = Math.round(b.left - box.left + sc.scrollLeft),
      y = Math.round(b.top - box.top + sc.scrollTop),
      spot = p.point!.join();
    if (e.parentElement !== home) home.append(e);
    if (f.spot !== spot) {
      f.spot = spot;
      clearTimeout(f.timer);
      f.timer = setTimeout(() => e.classList.add('still'), STILL);
      e.className = 'flag';
    }
    for (const c of COLOURS) e.classList.toggle('person-' + c, c === p.colour);
    e.firstElementChild!.textContent = called(p);
    e.style.transform = `translate(${x}px, ${y}px)`;
    e.style.height = Math.min(b.height, 30) + 'px';
    return true;
  }
  function select(view: HTMLElement, p: Place): Range | null {
    const a = p.from && placeOf(view, p.from),
      b = p.to && placeOf(view, p.to);
    if (!a || !b) return null;
    const r = document.createRange();
    r.setStart(...a);
    r.setEnd(...b);
    return r;
  }
  function paint() {
    const s = store.getState(),
      w = selectWorld(s),
      ranges = COLOURS.map(() => [] as Range[]),
      left = new Set(flags.keys());
    if (!w) return;
    for (const key of visible(s.dock)) {
      const view = viewElement(key),
        a = parse(key, w),
        at = a && 'at' in a ? a.at : '';
      if (!view || !pathOf(a)) continue;
      for (const p of s.people) {
        if (p.path !== pathOf(a) || p.at !== at) continue;
        const r = select(view, p),
          flag = key + p.window;
        if (r) ranges[p.colour]?.push(r);
        if (put(view, p, flag)) left.delete(flag);
      }
    }
    for (const k of left) {
      clearTimeout(flags.get(k)!.timer);
      flags.get(k)!.element.remove();
      flags.delete(k);
    }
    if (globalThis.CSS?.highlights)
      ranges.forEach((rs, c) =>
        rs.length
          ? CSS.highlights.set('person-' + c, new Highlight(...rs))
          : CSS.highlights.delete('person-' + c),
      );
  }
  let was = store.getState().people;
  store.subscribe(() => {
    const now = store.getState().people;
    if (now === was) return;
    was = now;
    paint();
  });
  setInterval(() => was.length && paint(), AGAIN);
}
