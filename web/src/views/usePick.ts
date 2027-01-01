// Lines are picked by a press on their numbers, or a drag over them. With Shift, the
// lines that are picked already are extended.
import { type PointerEvent as Press, useEffect, useRef, useState } from 'react';

export type Range = [first: number, last: number];
const upwards = (a: number, b: number): Range => [
  Math.min(a, b),
  Math.max(a, b),
];
// What the page calls its lines, in CSS. They have their number as data-n.
export interface Lines {
  line: string;
  press: string; // where a press picks a line
  inside?: string; // a drag does not leave this; without it, the whole root
}
export function usePick(
  { line: LINE, press, inside }: Lines,
  chosen: Range | null,
  done: (r: Range) => void,
) {
  const [drag, setDrag] = useState<Range | null>(null),
    stop = useRef<() => void>(undefined);
  useEffect(() => () => stop.current?.(), []);
  const begin = (e: Press<HTMLElement>) => {
    const line = (x: Element | null) => {
        const n = x?.closest<HTMLElement>(LINE)?.dataset.n;
        return n ? +n : null;
      },
      number = (e.target as Element).closest(press),
      root = (inside && number?.closest(inside)) || e.currentTarget,
      n = number && line(number);
    if (!n || e.button) return;
    e.preventDefault();
    const from = e.shiftKey && chosen ? chosen[0] : n;
    let range = upwards(from, n);
    setDrag(range);
    const over = (m: PointerEvent) => {
        const under = document.elementFromPoint(m.clientX, m.clientY),
          to = root.contains(under) && line(under);
        if (to) setDrag((range = upwards(from, to)));
      },
      end = (up?: PointerEvent) => {
        document.removeEventListener('pointermove', over);
        document.removeEventListener('pointerup', end);
        document.removeEventListener('pointercancel', cancel);
        stop.current = undefined;
        setDrag(null);
        if (up) done(range);
      },
      cancel = () => end();
    document.addEventListener('pointermove', over);
    document.addEventListener('pointerup', end);
    document.addEventListener('pointercancel', cancel);
    stop.current = cancel;
  };
  return { range: drag ?? chosen, begin };
}
