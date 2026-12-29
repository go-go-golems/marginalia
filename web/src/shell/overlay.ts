// The menu and the short messages. Both hold functions, which do not belong into
// Redux, so they have a small store of their own.
import { useSyncExternalStore } from 'react';

export interface Item {
  text: string;
  about?: string;
  act: () => void;
}
export interface MenuState {
  by: HTMLElement | { x: number; y: number }; // below this button, or at a point
  items?: Item[];
  // or: what is found for the typed words, and what the field says when empty
  find?: (words: string) => Promise<Item[]>;
  hint?: string;
}
export interface Toast {
  id: number;
  text: string;
  act?: { name: string; run: () => void };
}
interface Overlay {
  menu: MenuState | null;
  toasts: Toast[];
}

let now: Overlay = { menu: null, toasts: [] },
  count = 0;
const listeners = new Set<() => void>();
const set = (more: Partial<Overlay>) => {
  now = { ...now, ...more };
  listeners.forEach(f => f());
};
export const useOverlay = () =>
  useSyncExternalStore(
    f => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => now,
  );

export const showMenu = (menu: MenuState) => set({ menu });
export const hideMenu = () => set({ menu: null });
export const toast = (text: string, act?: Toast['act']) =>
  set({ toasts: [...now.toasts, { id: ++count, text, act }].slice(-3) });
export const dismiss = (id: number) =>
  set({ toasts: now.toasts.filter(t => t.id !== id) });
export const copy = (text: string) =>
  // a page from another computer without TLS has no clipboard
  (navigator.clipboard?.writeText(text) ?? Promise.reject()).then(
    () => toast('Copied.'),
    () => toast('The browser did not allow copying.'),
  );
