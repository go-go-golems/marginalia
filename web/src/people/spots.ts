// A place in a text is a line of the file and a number of characters after its
// beginning. The windows of two people have different widths, so a place in pixels
// would mean nothing.
import type { Spot } from '../api/types.ts';

const SKIP = '.add, .fold, svg, .thread, .incode'; // not text of the file
export const texts = (e: Element) => {
  const w = document.createTreeWalker(e, NodeFilter.SHOW_TEXT, n =>
      n.parentElement!.closest(SKIP)
        ? NodeFilter.FILTER_REJECT
        : NodeFilter.FILTER_ACCEPT,
    ),
    out: Text[] = [];
  while (w.nextNode()) out.push(w.currentNode as Text);
  return out;
};
const words = (e: Element) => e.querySelector('.tx') ?? e;

export function spotAt(node: Node, offset: number): Spot | null {
  const near = node instanceof Element ? node : node.parentElement,
    e = near?.closest<HTMLElement>('.blk[data-a], .ln[data-n]');
  if (!e) return null;
  const line = +(e.dataset.a ?? e.dataset.n!),
    at = document.createRange();
  at.setStart(node, offset);
  let n = 0;
  for (const t of texts(words(e))) {
    if (t === node) return [line, n + offset];
    if (at.comparePoint(t, 0) >= 0) break; // it stands behind the place
    n += t.length;
  }
  return [line, n];
}
// the same way back: a text and a character in it, or the element if it is empty
export function placeOf(view: Element, [line, n]: Spot): [Node, number] | null {
  const e =
    view.querySelector(`.ln[data-n="${line}"]`) ??
    view.querySelector(`.blk[data-a="${line}"]`);
  if (!e) return null;
  const all = texts(words(e));
  for (const t of all) {
    if (n <= t.length) return [t, n];
    n -= t.length;
  }
  const end = all.at(-1);
  return end ? [end, end.length] : [e, 0];
}
