// The window of tiles. Tabs, gutters and views are all children of one element, and
// are placed by numbers. The views stay in the order in which they were opened. So
// one that moves to another tile keeps its scroll position and what is in it.
import {
  type CSSProperties,
  type KeyboardEvent,
  type PointerEvent,
  type ReactNode,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { flushSync } from 'react-dom';
import { useStore } from 'react-redux';
import { type RootState, useApp, useSend } from '../state/store.ts';
import { drag, STRIP } from './drag.ts';
import { dock, drawn } from './slice.ts';
import {
  type Box,
  type Gutter,
  layout,
  neighbour,
  type Side,
  type Tile,
} from './tree.ts';

const NARROW = 700; // px; below, one tile has every tab
export interface Label {
  label: string;
  small: string;
  hint: string;
}
export interface DockProps {
  label: (key: string) => Label;
  view: (key: string, active: boolean) => ReactNode;
  className: (key: string) => string;
  onAdd: (tile: string, by: HTMLElement) => void; // the + of a tile
  children: ReactNode; // for a dock without views
}

const placed = (b: Box): CSSProperties => ({
  left: b.x,
  top: b.y,
  width: b.w,
  height: Math.max(0, b.h),
});

export function Dock(props: DockProps) {
  const send = useSend(),
    state = useApp(s => s.dock),
    box = useRef<HTMLElement>(null),
    [size, setSize] = useState({ w: 0, h: 0 });
  useLayoutEffect(() => {
    const e = box.current!,
      look = () => {
        setSize({ w: e.clientWidth, h: e.clientHeight });
        send(dock.narrowed(e.clientWidth < NARROW));
      },
      eye = new ResizeObserver(look);
    look();
    eye.observe(e);
    return () => eye.disconnect();
  }, [send]);
  const tree = drawn(state),
    places = tree ? layout(tree, { x: 0, y: 0, ...size }) : null,
    of = new Map(places?.tiles.map(r => [r.tile.active, r]));
  return (
    <main id="dock" ref={box}>
      {!tree && props.children}
      {places?.tiles.map(r => (
        <Strip
          key={r.tile.id}
          tile={r.tile}
          width={r.w}
          style={placed({ ...r, h: STRIP })}
          {...props}
          onShift={(key, side) => {
            const next = neighbour(places, key, side);
            send(
              dock.moved(
                next ? { key, to: next.id } : { key, to: r.tile.id, side },
              ),
            );
          }}
        />
      ))}
      {places?.gutters.map(g => (
        <GutterView key={[...g.at, g.i].join()} g={g} />
      ))}
      {state.shown.map(key => {
        const r = of.get(key),
          use = () => key !== state.focus && send(dock.used(key));
        return (
          <section
            key={key}
            className={`view dview ${props.className(key)}${r ? '' : ' off'}`}
            data-key={key}
            role="tabpanel"
            aria-label={props.label(key).label}
            style={r && placed({ ...r, y: r.y + STRIP, h: r.h - STRIP })}
            onPointerDownCapture={use}
            onFocusCapture={use}
          >
            {props.view(key, !!r)}
          </section>
        );
      })}
    </main>
  );
}

const SIDES: Record<string, Side> = {
  ArrowLeft: 'left',
  ArrowRight: 'right',
  ArrowUp: 'top',
  ArrowDown: 'bottom',
};
// changes something, and puts the keyboard on a tab before the next key comes
const andFocus = (change: () => void, key: string) => {
  flushSync(change);
  document
    .querySelector<HTMLElement>(`.dtab[data-key="${CSS.escape(key)}"] .lbl`)
    ?.focus();
};
// The tabs of a tile. With the keyboard: arrows go to another tab, with Shift they
// move this one, and Delete closes it.
function Strip({
  tile,
  width,
  style,
  label,
  onAdd,
  onShift,
}: DockProps & {
  tile: Tile;
  width: number;
  style: CSSProperties;
  onShift: (key: string, side: Side) => void;
}) {
  const send = useSend(),
    store = useStore<RootState>(),
    narrow = useApp(s => s.dock.narrow),
    here = useApp(s => tile.views.includes(s.dock.focus ?? '')),
    tabs = useRef<HTMLDivElement>(null);
  // the tab in use can be read; after that, the reader may scroll the others
  useEffect(() => {
    const e = tabs.current!,
      on = e.querySelector<HTMLElement>('.dtab.on');
    if (!on) return;
    const end = on.offsetLeft + on.offsetWidth - e.clientWidth;
    e.scrollLeft = Math.min(on.offsetLeft - 8, Math.max(e.scrollLeft, end));
  }, [tile.active, width]);
  const keys = (e: KeyboardEvent, key: string) => {
    const side = SIDES[e.key];
    if (e.key === 'Delete') send(dock.closed(key));
    else if (side && e.shiftKey) {
      if (narrow) return;
      andFocus(() => onShift(key, side), key);
    } else if (side === 'left' || side === 'right') {
      const n = tile.views.length,
        i = tile.views.indexOf(key) + (side === 'left' ? n - 1 : 1),
        to = tile.views[i % n]!;
      andFocus(() => void send(dock.used(to)), to);
    } else return;
    e.preventDefault();
  };
  return (
    <div
      className={'dstrip' + (here ? ' here' : '')}
      data-tile={tile.id}
      style={style}
    >
      <div className="dtabs" role="tablist" ref={tabs}>
        {tile.views.map(key => {
          const l = label(key),
            on = key === tile.active,
            close = () => send(dock.closed(key));
          return (
            <div
              key={key}
              className={'dtab' + (on ? ' on' : '')}
              data-key={key}
            >
              <button
                type="button"
                className="lbl"
                role="tab"
                aria-selected={on}
                tabIndex={on ? 0 : -1}
                title={l.hint}
                onClick={() => send(dock.used(key))}
                onKeyDown={e => keys(e, key)}
                onPointerDown={e =>
                  drag(
                    e,
                    { key, label: l.label, dock: () => store.getState().dock },
                    goal => send(dock.moved({ key, ...goal })),
                  )
                }
                onMouseDown={e => e.button === 1 && e.preventDefault()}
                onAuxClick={e => e.button === 1 && close()}
              >
                {l.label}
                {l.small && <small> {l.small}</small>}
              </button>
              <button
                type="button"
                className="x"
                tabIndex={-1}
                aria-label={'Close ' + l.label}
                onClick={close}
              >
                ×
              </button>
            </div>
          );
        })}
      </div>
      <button
        type="button"
        className="tabact"
        title="Open something in this tile"
        onClick={e => onAdd(tile.id, e.currentTarget)}
      >
        +
      </button>
    </div>
  );
}

const STEP = 0.03; // for an arrow key
function GutterView({ g }: { g: Gutter }) {
  const send = useSend(),
    row = g.dir === 'row',
    set = (share: number) => send(dock.resized({ at: g.at, i: g.i, share }));
  const begin = (e: PointerEvent<HTMLDivElement>) => {
    if (e.button) return;
    e.preventDefault();
    const it = e.currentTarget,
      at = (x: { clientX: number; clientY: number }) =>
        row ? x.clientX : x.clientY,
      from = at(e),
      off = new AbortController(),
      on = { signal: off.signal },
      end = () => {
        off.abort();
        document.body.classList.remove('resizing-x', 'resizing-y');
      };
    it.setPointerCapture(e.pointerId);
    document.body.classList.add(row ? 'resizing-x' : 'resizing-y');
    it.addEventListener(
      'pointermove',
      (m: globalThis.PointerEvent) => set(g.share + (at(m) - from) / g.both),
      on,
    );
    it.addEventListener('pointerup', end, on);
    it.addEventListener('pointercancel', end, on);
  };
  const keys = (e: KeyboardEvent) => {
    const by = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[
      e.key
    ];
    if (!by) return;
    e.preventDefault();
    set(g.share + by * STEP);
  };
  return (
    <div
      className={'dgutter ' + g.dir}
      role="separator"
      aria-label="Resize the tiles"
      aria-orientation={row ? 'vertical' : 'horizontal'}
      aria-valuenow={Math.round(g.share * 100)}
      tabIndex={0}
      style={placed(g)}
      onPointerDown={begin}
      onKeyDown={keys}
      onDoubleClick={() => set(0.5)}
    />
  );
}
