// What a view consists of: a line above it, a part that scrolls, and perhaps a list
// beside that.
import {
  Component,
  createRef,
  type ReactNode,
  type RefObject,
  useEffect,
  useRef,
  useState,
} from 'react';
import { Divider } from '../shell/Divider.tsx';
import { LEAST, prefs, usual } from '../state/prefs.ts';
import { useApp, useSend } from '../state/store.ts';

export interface Side {
  name: string;
  children: ReactNode;
}
export function Frame({
  title,
  folder = '',
  tools,
  side,
  active,
  version,
  children,
}: {
  title?: string; // without it there is no line above
  folder?: string;
  tools?: ReactNode;
  side?: Side | null;
  active: boolean;
  version: unknown;
  children: ReactNode;
}) {
  const s = useSide();
  return (
    <div className={'frame' + s.chosen}>
      {title && (
        <div className="head">
          <h1 title={folder + title}>
            <small>{folder}</small>
            <span>{title}</span>
          </h1>
          <span className="sp" />
          {tools}
          {side && <Toggle name={side.name} on={s.shown} set={s.turn} />}
        </div>
      )}
      <div className="vbody">
        <Scroller active={active} version={version}>
          {children}
        </Scroller>
        {side && <Edge />}
        {side && (
          <aside className="side" aria-label={side.name} ref={s.ref}>
            {side.children}
          </aside>
        )}
      </div>
    </div>
  );
}
// The line between a text and the list beside it. The text keeps some room; style.css
// has the same rule, for a view that became narrower.
const TEXT = 450,
  KEY = 16;
const beside = (line: HTMLElement) => line.nextElementSibling as HTMLElement;
function Edge() {
  const send = useSend(),
    now = useApp(s => s.prefs.side),
    set = (width: number, line: HTMLElement) => {
      const most = Math.max(usual.side, line.parentElement!.clientWidth - TEXT);
      width = Math.round(Math.max(LEAST, Math.min(most, width)));
      send(prefs.set({ side: width }));
    };
  return (
    <Divider
      name="Width of the list beside the text"
      className="edge"
      now={now}
      start={line => {
        const from = beside(line).offsetWidth;
        return by => set(from - by, line);
      }}
      nudge={(by, line) => set(beside(line).offsetWidth - by * KEY, line)}
      reset={() => send(prefs.set({ side: usual.side }))}
    />
  );
}
export const Toggle = ({
  name,
  on,
  set,
}: {
  name: string;
  on: boolean;
  set: (on: boolean) => void;
}) => (
  <button
    type="button"
    className="btn tog"
    aria-pressed={on}
    onClick={() => set(!on)}
  >
    {name}
  </button>
);

// The list beside a text is shown where there is room (style.css decides), until
// the person says otherwise.
function useSide() {
  const ref: RefObject<HTMLElement | null> = useRef(null),
    [shown, setShown] = useState(false),
    [chosen, choose] = useState<boolean | null>(null);
  useEffect(() => {
    const e = ref.current;
    if (!e) return;
    const look = new ResizeObserver(() => setShown(e.offsetWidth > 0));
    look.observe(e);
    return () => look.disconnect();
  }, [chosen]);
  return {
    ref,
    shown,
    chosen: chosen === null ? '' : chosen ? ' side-on' : ' side-off',
    turn: (on: boolean) => {
      choose(on);
      setShown(on);
    },
  };
}

const SPOTS = '.ln[data-n], .blk';
const textOf = (e: Element) => (e.querySelector('.tx') ?? e).textContent;
const topOf = (e: Element) => e.getBoundingClientRect().top;
interface Place {
  i: number; // the line or paragraph at the top, or -1
  text: string;
  y: number; // where it is, from the top of the box
  scrolled: number; // for a page without lines and paragraphs
}
function placeOf(box: Element): Place {
  const all = [...box.querySelectorAll(SPOTS)],
    top = topOf(box),
    i = all.findIndex(e => e.getBoundingClientRect().bottom > top + 4),
    e = all[i];
  return {
    i,
    text: e ? textOf(e) : '',
    y: e ? topOf(e) - top : 0,
    scrolled: box.scrollTop,
  };
}
function goBack(box: Element, at: Place) {
  const all = [...box.querySelectorAll(SPOTS)],
    same = all
      .map((e, i) => ({ e, off: Math.abs(i - at.i) }))
      .filter(x => textOf(x.e) === at.text)
      .sort((a, b) => a.off - b.off)[0]?.e,
    to = same ?? all[at.i];
  if (to) box.scrollTop += topOf(to) - topOf(box) - at.y;
  else box.scrollTop = at.scrolled;
}
// The part that scrolls. What is at its top stays there: when the text has changed
// (version), and when the view was covered by another tab, for which the browser
// forgets the position. Both need the moment just before React changes the page,
// which only a class can see.
class Scroller extends Component<{
  active: boolean;
  version: unknown;
  children: ReactNode;
}> {
  private box = createRef<HTMLDivElement>();
  private place: Place | null = null; // while it is covered

  override getSnapshotBeforeUpdate(was: Scroller['props']): null {
    const { active, version } = this.props;
    if (was.active && (!active || was.version !== version))
      this.place = placeOf(this.box.current!);
    return null;
  }
  override componentDidUpdate() {
    if (!this.place || !this.props.active) return;
    goBack(this.box.current!, this.place);
    this.place = null;
  }
  override render() {
    return (
      <div className="vscroll" tabIndex={-1} ref={this.box}>
        {this.props.children}
        <div className="flags" />
      </div>
    );
  }
}
