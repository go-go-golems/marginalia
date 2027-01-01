// Comments on single lines of a listing. The listing is HTML from a string, about which
// React knows nothing. So each comment gets an element of its own behind its line, and
// React draws it in there. The string stays as it is: the browser would make everything
// in it anew, and who is writing would lose the cursor.
import {
  type ReactNode,
  type RefObject,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { createPortal } from 'react-dom';
import type { Block } from '../text/markdown.ts';
import type { Range } from './usePick.ts';

// Whether lines are some of a listing. All lines of a block are the block.
export const isInCode = (
  code: Set<number>,
  b: Block,
  line: number,
  end: number,
) => code.has(line) && code.has(end) && (line > b.a || end < b.b);

export interface Placed {
  key: string; // the same as long as it is the same comment
  end: number; // the line that it stands below
  what: ReactNode;
}
export function InCode({
  root,
  html,
  placed,
  open,
  picked,
}: {
  root: RefObject<HTMLElement | null>; // the block
  html: string; // and what is in it: after a change, the lines are new elements
  placed: Placed[];
  open: Range[]; // lines with an open comment
  picked: Range[];
}) {
  const slots = useRef(new Map<string, HTMLElement>()),
    [shown, setShown] = useState<Map<string, HTMLElement>>(new Map()),
    active = document.activeElement,
    // moving an element takes the cursor away from what is in it
    writing = [...slots.current.values()].some(e => e.contains(active))
      ? (active as HTMLElement)
      : null,
    places = placed.map(p => p.end + ' ' + p.key).join('\n'),
    marks = JSON.stringify([open, picked]);

  useLayoutEffect(() => {
    const have = slots.current,
      now = new Map<string, HTMLElement>(),
      last = new Map<number, Element>();
    for (const { key, end } of placed) {
      const above =
        last.get(end) ?? root.current!.querySelector(`.cl[data-n="${end}"]`);
      if (!above) continue;
      const e = have.get(key) ?? document.createElement('div');
      e.className = 'incode';
      if (above.nextSibling !== e) above.after(e);
      now.set(key, e);
      last.set(end, e);
    }
    for (const [key, e] of have) if (!now.has(key)) e.remove();
    slots.current = now;
    setShown(was =>
      was.size === now.size && [...now].every(([k, e]) => was.get(k) === e)
        ? was
        : now,
    );
    if (writing?.isConnected && document.activeElement !== writing)
      writing.focus({ preventScroll: true });
  }, [html, places]);
  useLayoutEffect(() => {
    const within = (some: Range[], n: number) =>
      some.some(([a, b]) => n >= a && n <= b);
    for (const e of root.current!.querySelectorAll<HTMLElement>('.cl')) {
      e.classList.toggle('has', within(open, +e.dataset.n!));
      e.classList.toggle('sel', within(picked, +e.dataset.n!));
    }
  }, [html, marks]);

  return placed.map(({ key, what }) => {
    const e = shown.get(key);
    return e && createPortal(what, e, key);
  });
}
