// A list to choose from, under a button or at a point.
import {
  type KeyboardEvent,
  type RefObject,
  useEffect,
  useLayoutEffect,
  useRef,
} from 'react';
import { hideMenu, type MenuState, useOverlay } from './overlay.ts';

// Closes something when the person presses elsewhere, or leaves the window.
export function useOutside(
  ref: RefObject<HTMLElement | null>,
  close: () => void,
) {
  useEffect(() => {
    const out = (e: Event) =>
      ref.current?.contains(e.target as Node) || close();
    addEventListener('pointerdown', out, true);
    addEventListener('blur', close);
    return () => {
      removeEventListener('pointerdown', out, true);
      removeEventListener('blur', close);
    };
  });
}

const PLACE = 8; // pixels that stay free at the window's edge
const within = (x: number, size: number, room: number) =>
  Math.max(PLACE, Math.min(x, room - size - PLACE));

function List({ by, items }: MenuState) {
  const box = useRef<HTMLDivElement>(null);
  useOutside(box, hideMenu);
  useLayoutEffect(() => {
    const b = box.current!,
      r =
        by instanceof HTMLElement
          ? by.getBoundingClientRect()
          : { left: by.x, bottom: by.y };
    b.style.left = within(r.left, b.offsetWidth, innerWidth) + 'px';
    b.style.top = within(r.bottom + 3, b.offsetHeight, innerHeight) + 'px';
  });
  useEffect(() => {
    box.current?.querySelector('button')?.focus();
  }, []);
  const keys = (e: KeyboardEvent) => {
    const all = [...box.current!.querySelectorAll('button')],
      i = all.indexOf(document.activeElement as HTMLButtonElement),
      by_ = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (e.key === 'Escape') {
      hideMenu();
      if (by instanceof HTMLElement) by.focus();
    } else if (by_) {
      e.preventDefault();
      const n = i + by_;
      (n < 0 ? all.at(-1) : all[n % all.length])?.focus();
    }
  };
  return (
    <div className="menu" ref={box} onKeyDown={keys}>
      <div className="items">
        {items.map((x, i) => (
          <button
            type="button"
            key={i}
            onClick={() => {
              hideMenu();
              x.act();
            }}
          >
            {x.text}
            {x.about && <small>{x.about}</small>}
          </button>
        ))}
      </div>
    </div>
  );
}
let turn = 0;
const turns = new WeakMap<MenuState, number>();
export function Menu() {
  const { menu } = useOverlay();
  if (!menu) return null;
  if (!turns.has(menu)) turns.set(menu, ++turn);
  return <List key={turns.get(menu)} {...menu} />;
}
