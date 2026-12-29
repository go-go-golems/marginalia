// Dragging a tab, or a link, to where it is to open. The mark that follows the
// pointer stays outside of React: it moves with every event, and nothing else does.
import { type DockState, drawn } from './slice.ts';
import { type Box, layout, type Side } from './tree.ts';

export const STRIP = 36; // px; style.css draws the tabs as high
const EDGE = 0.22, // of a tile: a drop here splits it on that side
  FAR = 6; // px; a press that moves less stays a click

export interface Goal {
  to: string; // the id of a tile
  side?: Side;
  index?: number;
}
interface Found {
  goal: Goal;
  say: string;
  box: Box; // what is marked
  line?: boolean; // between two tabs
}
const SPLIT: Record<Side, string> = {
  left: 'split left',
  right: 'split right',
  top: 'split above',
  bottom: 'split below',
};

function find(s: DockState, root: Element, x: number, y: number, key: string) {
  const tree = drawn(s);
  if (!tree || s.narrow) return null;
  const o = root.getBoundingClientRect(),
    r = layout(tree, {
      x: o.left,
      y: o.top,
      w: o.width,
      h: o.height,
    }).tiles.find(r => x >= r.x && x < r.x + r.w && y >= r.y && y < r.y + r.h);
  return r && (y < r.y + STRIP ? amongTabs : onView)(root, r, x, y, key);
}
type Tiled = ReturnType<typeof layout>['tiles'][number];
function amongTabs(root: Element, r: Tiled, x: number): Found {
  const tabs = [
      ...root.querySelectorAll(`[data-tile="${r.tile.id}"] .dtab`),
    ].map(e => e.getBoundingClientRect()),
    n = tabs.findIndex(b => x < b.left + b.width / 2),
    left = n < 0 ? (tabs.at(-1)?.right ?? r.x) : tabs[n]!.left;
  return {
    goal: { to: r.tile.id, index: n < 0 ? tabs.length : n },
    say: 'move here',
    box: {
      x: Math.min(left, r.x + r.w - 3) - 1,
      y: r.y + 5,
      w: 2,
      h: STRIP - 10,
    },
    line: true,
  };
}
function onView(
  _: Element,
  r: Tiled,
  x: number,
  y: number,
  key: string,
): Found {
  const to = r.tile.id,
    box = { x: r.x, y: r.y + STRIP, w: r.w, h: r.h - STRIP },
    fx = (x - box.x) / box.w,
    fy = (y - box.y) / box.h,
    [near, side] = (
      [
        [fx, 'left'],
        [1 - fx, 'right'],
        [fy, 'top'],
        [1 - fy, 'bottom'],
      ] as [number, Side][]
    ).sort((a, b) => a[0] - b[0])[0]!,
    alone = r.tile.views.length === 1 && r.tile.views[0] === key;
  if (near >= EDGE || alone)
    return {
      goal: { to },
      say: r.tile.views.includes(key) ? 'stay here' : 'add as a tab',
      box,
    };
  const w = side === 'left' || side === 'right' ? box.w / 2 : box.w,
    h = side === 'top' || side === 'bottom' ? box.h / 2 : box.h;
  return {
    goal: { to, side },
    say: SPLIT[side],
    box: {
      x: side === 'right' ? box.x + w : box.x,
      y: side === 'bottom' ? box.y + h : box.y,
      w,
      h,
    },
  };
}

const element = (cls: string) =>
  document.body.appendChild(
    Object.assign(document.createElement('div'), { className: cls }),
  );
// what is under the pointer, and where it would go
function marks() {
  const ghost = element('drag-ghost'),
    hint = element('drop-hint');
  document.body.classList.add('dragging-view');
  getSelection()?.removeAllRanges();
  return {
    show(x: number, y: number, label: string, found: Found | null | undefined) {
      const small = document.createElement('small');
      small.textContent = found?.say ?? 'drop on a tile';
      ghost.replaceChildren(label + ' ', small);
      ghost.style.left =
        Math.min(x + 12, innerWidth - ghost.offsetWidth - 4) + 'px';
      ghost.style.top = y + 10 + 'px';
      hint.hidden = !found;
      if (!found) return;
      const { box } = found;
      hint.classList.toggle('marker', !!found.line);
      hint.textContent = found.line ? '' : found.say;
      Object.assign(hint.style, {
        left: box.x + 'px',
        top: box.y + 'px',
        width: box.w + 'px',
        height: box.h + 'px',
      });
    },
    remove() {
      ghost.remove();
      hint.remove();
      document.body.classList.remove('dragging-view');
    },
  };
}
// the click that follows a drag is not a click
function eatClick() {
  const eat = (c: Event) => {
    c.preventDefault();
    c.stopPropagation();
  };
  addEventListener('click', eat, { capture: true, once: true });
  setTimeout(() => removeEventListener('click', eat, true), 50);
}

// Follow a press on something that stands for a view.
export function drag(
  e: { button: number; pointerType: string; clientX: number; clientY: number },
  what: { key: string; label: string; dock: () => DockState },
  drop: (goal: Goal) => void,
) {
  if (e.button || e.pointerType === 'touch') return;
  const root = document.querySelector('#dock')!,
    off = new AbortController(),
    on = { capture: true, signal: off.signal };
  let mark: ReturnType<typeof marks> | null = null,
    found: Found | null | undefined;
  const done = (goal?: Goal) => {
    off.abort();
    if (!mark) return;
    mark.remove();
    eatClick();
    if (goal) drop(goal);
  };
  addEventListener(
    'pointermove',
    m => {
      const far = Math.hypot(m.clientX - e.clientX, m.clientY - e.clientY);
      if (!mark && far < FAR) return;
      mark ??= marks();
      found = find(what.dock(), root, m.clientX, m.clientY, what.key);
      mark.show(m.clientX, m.clientY, what.label, found);
    },
    on,
  );
  addEventListener('pointerup', () => done(found?.goal), on);
  addEventListener('pointercancel', () => done(), on);
  addEventListener('keydown', k => k.key === 'Escape' && done(), on);
}
