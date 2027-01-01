// The window of tiles. Tabs, gutters and views are all children of one element, and
// are placed by numbers. The views stay in the order in which they were opened. So
// one that moves to another tile keeps its scroll position and what is in it.
import {
  type CSSProperties,
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { flushSync } from 'react-dom';
import { useStore } from 'react-redux';
import { Divider } from '../shell/Divider.tsx';
import { showMenu } from '../shell/overlay.ts';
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
  tiles,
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
  onAdd: (tile: string) => void; // the + of a tile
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
const andFocus = (change: () => void, key: () => string | null) => {
  flushSync(change);
  document
    .querySelector<HTMLElement>(
      `.dtab[data-key="${CSS.escape(key() ?? '')}"] .lbl`,
    )
    ?.focus();
};
// The tabs of a tile. With the keyboard: arrows go to another tab, with Shift they
// move this one, and Delete closes it. The right button has a menu that closes several.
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
  // With the keyboard: it stays on this tab, or goes to the one that is in front then
  const close = (some: string[], key: string) =>
    andFocus(
      () => void send(dock.closed(some)),
      () => {
        const now = store.getState().dock,
          t = tiles(drawn(now)).find(t => t.id === tile.id);
        return t?.views.includes(key) ? key : (t?.active ?? now.focus);
      },
    );
  const keys = (e: KeyboardEvent, key: string) => {
    const side = SIDES[e.key];
    if (e.key === 'Delete') close([key], key);
    else if (side && e.shiftKey) {
      if (narrow) return;
      andFocus(
        () => onShift(key, side),
        () => key,
      );
    } else if (side === 'left' || side === 'right') {
      const n = tile.views.length,
        i = tile.views.indexOf(key) + (side === 'left' ? n - 1 : 1),
        to = tile.views[i % n]!;
      andFocus(
        () => void send(dock.used(to)),
        () => to,
      );
    } else return;
    e.preventDefault();
  };
  // left and right are those of this tile. What would close nothing is not there
  const menu = (e: MouseEvent<HTMLElement>, key: string) => {
    if (e.shiftKey) return; // the menu of the browser
    e.preventDefault();
    const i = tile.views.indexOf(key),
      byHand = e.button === 2,
      choices: [string, string[]][] = [
        ['Close', [key]],
        ['Close all others', tile.views.filter(k => k !== key)],
        ['Close left', tile.views.slice(0, i)],
        ['Close right', tile.views.slice(i + 1)],
      ];
    showMenu({
      // the key for menus has no place of its own, and the focus comes back to the tab
      by: byHand
        ? { x: e.clientX, y: e.clientY }
        : e.currentTarget.querySelector<HTMLElement>('.lbl')!,
      items: choices
        .filter(([, keys]) => keys.length)
        .map(([text, keys]) => ({
          text,
          act: () => (byHand ? void send(dock.closed(keys)) : close(keys, key)),
        })),
    });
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
            shut = () => send(dock.closed([key]));
          return (
            <div
              key={key}
              className={'dtab' + (on ? ' on' : '')}
              data-key={key}
              onContextMenu={e => menu(e, key)}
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
                onAuxClick={e => e.button === 1 && shut()}
              >
                {l.label}
                {l.small && <small> {l.small}</small>}
              </button>
              <button
                type="button"
                className="x"
                tabIndex={-1}
                aria-label={'Close ' + l.label}
                onClick={shut}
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
        onClick={() => onAdd(tile.id)}
      >
        +
      </button>
    </div>
  );
}

const STEP = 0.03; // for an arrow key
function GutterView({ g }: { g: Gutter }) {
  const send = useSend(),
    set = (share: number) => send(dock.resized({ at: g.at, i: g.i, share }));
  return (
    <Divider
      name="Resize the tiles"
      className={'dgutter ' + g.dir}
      upright={g.dir === 'row'}
      now={g.share * 100}
      style={placed(g)}
      start={() => by => set(g.share + by / g.both)}
      nudge={by => set(g.share + by * STEP)}
      reset={() => set(0.5)}
    />
  );
}
