// A line between two parts of the page. One can drag it, move it with the arrow keys,
// and bring it back to its usual place with a double click.
import {
  type CSSProperties,
  type KeyboardEvent,
  type PointerEvent,
  useEffect,
  useRef,
} from 'react';

const KEYS: Record<string, number> = {
  ArrowLeft: -1,
  ArrowUp: -1,
  ArrowRight: 1,
  ArrowDown: 1,
};
export function Divider({
  name,
  className,
  upright = true,
  now,
  style,
  start,
  nudge,
  reset,
}: {
  name: string;
  className: string;
  upright?: boolean; // the line, and it moves to the left and right
  now: number;
  style?: CSSProperties;
  start: (line: HTMLElement) => (pixels: number) => void; // how far it was dragged
  nudge: (by: number, line: HTMLElement) => void; // -1 or 1, for an arrow key
  reset: () => void;
}) {
  const end = useRef<(() => void) | null>(null);
  useEffect(() => () => end.current?.(), []); // it may go away under the pointer
  const begin = (e: PointerEvent<HTMLDivElement>) => {
    if (e.button) return;
    e.preventDefault();
    const it = e.currentTarget,
      at = (x: { clientX: number; clientY: number }) =>
        upright ? x.clientX : x.clientY,
      from = at(e),
      move = start(it),
      off = new AbortController(),
      on = { signal: off.signal },
      stop = () => {
        off.abort();
        document.body.classList.remove('resizing-x', 'resizing-y');
      };
    end.current = stop;
    it.setPointerCapture(e.pointerId);
    document.body.classList.add(upright ? 'resizing-x' : 'resizing-y');
    it.addEventListener(
      'pointermove',
      (m: globalThis.PointerEvent) => move(at(m) - from),
      on,
    );
    it.addEventListener('pointerup', stop, on);
    it.addEventListener('pointercancel', stop, on);
  };
  const keys = (e: KeyboardEvent<HTMLDivElement>) => {
    const by = KEYS[e.key];
    if (!by) return;
    e.preventDefault();
    nudge(by, e.currentTarget);
  };
  return (
    <div
      className={'divider ' + className}
      role="separator"
      aria-label={name}
      aria-orientation={upright ? 'vertical' : 'horizontal'}
      aria-valuenow={Math.round(now)}
      tabIndex={0}
      style={style}
      onPointerDown={begin}
      onKeyDown={keys}
      onDoubleClick={reset}
    />
  );
}
