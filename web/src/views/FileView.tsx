// A source file, line by line: its names, what changed in it, and its comments.
import { Fragment, memo, useEffect, useMemo, useRef, useState } from 'react';
import { api } from '../api/client.ts';
import type { FileAnswer, Hunk, Thread } from '../api/types.ts';
import { beginOn } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { textMenu } from '../comments/textMenu.ts';
import { ThreadView } from '../comments/ThreadView.tsx';
import { type Address, lastPart } from '../navigation/address.ts';
import { scrollTo, viewAround } from '../navigation/arrive.ts';
import { open } from '../navigation/open.ts';
import { Go } from '../shell/Html.tsx';
import { linesOf, locate, type On } from '../state/drafts.ts';
import { prefs } from '../state/prefs.ts';
import { useServer, useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { highlight, langOf } from '../text/highlight.ts';
import { isOld, isText, milestoneName, rawURL, srcURL } from '../text/world.ts';
import { Copy } from './Copy.tsx';
import { Failed } from './Failed.tsx';
import { Frame, type Side, Toggle } from './Frame.tsx';
import { isPicture, PictureFile } from './PictureFile.tsx';
import { useArrival, type ViewProps, whileActive } from './useView.ts';

type File = Extract<Address, { kind: 'file' }>;
export function FileView({ address, active }: ViewProps<File>) {
  const { path, at } = address,
    base = useApp(s => s.prefs.base),
    file = api.useFileQuery(whileActive(active, { path, at, base })),
    [asText, setAsText] = useState(false);
  useArrival(address.key, !!file.data);
  if (file.error && !file.data) return <Failed error={file.error} />;
  if (!file.data) return null;
  const f = file.data,
    // an SVG is both
    other = path.endsWith('.svg') && (
      <Toggle name="Source" on={asText} set={setAsText} />
    ),
    side =
      f.mentions.length || f.outline?.length
        ? { name: 'Outline', children: <Outline f={f} /> }
        : null;
  return isPicture(path) && !asText ? (
    <PictureFile
      f={f}
      active={active}
      side={side}
      tools={
        <>
          <Version f={f} />
          {other}
        </>
      }
    />
  ) : (
    <Source f={f} view={address.key} active={active} side={side}>
      {other}
    </Source>
  );
}

type Range = [first: number, last: number];
const upwards = (a: number, b: number): Range => [
  Math.min(a, b),
  Math.max(a, b),
];
const within = (n: number, r: Range | null) => !!r && n >= r[0] && n <= r[1];

function Source({
  f,
  view,
  active,
  side,
  children,
}: {
  f: FileAnswer;
  view: string;
  active: boolean;
  side: Side | null;
  children: React.ReactNode; // more tools
}) {
  const world = useWorld(),
    send = useSend(),
    { wrap, removed } = useApp(s => s.prefs),
    lines = useMemo(() => f.text.split('\n'), [f.text]),
    html = useMemo(
      () =>
        highlight(
          f.text,
          langOf(f.path, f.text),
          { world, path: f.path, at: f.at, meaning: f.meaning },
          f,
        ),
      [world, f.text, f.path, f.at, f.meaning, f.links, f.names],
    ),
    key = `line:${view}`,
    draft = useApp(s => s.drafts[key]),
    begun = linesOf(draft),
    on = useMemo(() => {
      if (!begun) return null;
      const [line, end] = locate(lines, begun);
      return { ...begun, line, end, quote: lines.slice(line - 1, end) };
    }, [begun, lines]),
    onLines = ([line, end]: Range, sel?: string): On => ({
      path: f.path,
      at: f.at,
      line,
      end,
      quote: lines.slice(line - 1, end),
      sel,
    }),
    ask = (r: Range) => send(beginOn(key, onLines(r), draft?.kind === 'note')),
    pick = usePick(on && [on.line, on.end], ask),
    name = lastPart(f.path);
  return (
    <Frame
      title={name}
      folder={f.path.slice(0, -name.length)}
      active={active}
      version={f.text}
      tools={
        <>
          <Tools f={f} last={lines.length} />
          {children}
        </>
      }
      side={side}
    >
      {f.threads
        .filter(t => !t.at)
        .map(t => (
          <ThreadView key={t.id} t={t} />
        ))}
      <div
        className={`lines${wrap ? '' : ' nowrap'}${removed ? ' showold' : ''}`}
        onPointerDown={pick.begin}
        onContextMenu={e =>
          send(
            textMenu(e, {
              url: view,
              root: e.currentTarget,
              spots: '.ln[data-n]',
              words: '.tx',
              name: (a, b) =>
                a === b
                  ? 'line ' + a.dataset.n
                  : `lines ${a.dataset.n} to ${b.dataset.n}`,
              on: (a, b, sel) => onLines([+a.dataset.n!, +b.dataset.n!], sel),
              draft: () => key,
            }),
          )
        }
      >
        <Lines html={html} f={f} picked={pick.range} removed={removed}>
          {n =>
            on?.end === n && (
              <NewThread
                draftKey={key}
                on={on}
                name={nameOf(on, draft!.kind)}
              />
            )
          }
        </Lines>
      </div>
    </Frame>
  );
}
const nameOf = (on: On, kind: string) =>
  kind === 'note'
    ? 'Save note'
    : on.line === on.end
      ? 'Comment on line ' + on.line
      : `Comment on lines ${on.line} to ${on.end}`;

// Lines are picked by a press on their numbers, or a drag over them. With Shift, the
// lines that are picked already are extended.
function usePick(chosen: Range | null, done: (r: Range) => void) {
  const [drag, setDrag] = useState<Range | null>(null),
    stop = useRef<() => void>(undefined);
  useEffect(() => () => stop.current?.(), []);
  const begin = (e: React.PointerEvent<HTMLElement>) => {
    const line = (x: Element | null) => {
        const n = x?.closest<HTMLElement>('.ln[data-n]')?.dataset.n;
        return n ? +n : null;
      },
      root = e.currentTarget,
      number = (e.target as Element).closest('.no'),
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

// what changed: new lines, and those that were there before one
function changes(hunks: Hunk[], length: number) {
  const added = new Set<number>(),
    gone = new Map<number, string[]>();
  for (const h of hunks) {
    for (let i = h.at; i < h.at + h.n && i <= length; i++) added.add(i);
    if (h.old.length) gone.set(h.at, h.old);
  }
  return { added, gone };
}
function Lines({
  html,
  f,
  picked,
  removed,
  children,
}: {
  html: string[];
  f: FileAnswer;
  picked: Range | null;
  removed: boolean;
  children: (n: number) => React.ReactNode; // below a line
}) {
  const { added, gone } = useMemo(
      () => changes(f.hunks, html.length),
      [f.hunks, html.length],
    ),
    { below, marked } = useMemo(() => {
      const below = new Map<number, Thread[]>(),
        marked = new Set<number>();
      for (const t of f.threads) {
        if (!t.at) continue;
        below.set(t.to!, [...(below.get(t.to!) ?? []), t]);
        // the numbers of lines with an open comment
        if (!t.resolved) for (let i = t.at; i <= t.to!; i++) marked.add(i);
      }
      return { below, marked };
    }, [f.threads]),
    old = (n: number) =>
      removed &&
      gone.get(n)?.map((s, i) => (
        <div className="ln old" key={i}>
          <span className="no" />
          <span className="tx">{s}</span>
        </div>
      ));
  return (
    <>
      {html.map((h, i) => {
        const n = i + 1,
          cls =
            (added.has(n) ? ' new' : '') +
            (gone.has(n) && !removed ? ' cut' : '') +
            (marked.has(n) ? ' has' : '') +
            (within(n, picked) ? ' sel' : '');
        return (
          <Fragment key={n}>
            {old(n)}
            <Line n={n} html={h} cls={cls} />
            {children(n)}
            {below.get(n)?.map(t => (
              <ThreadView key={t.id} t={t} />
            ))}
          </Fragment>
        );
      })}
      {old(html.length + 1)}
    </>
  );
}
const Line = memo(function Line({
  n,
  html,
  cls,
}: {
  n: number;
  html: string;
  cls: string;
}) {
  return (
    <div className={'ln' + cls} data-n={n}>
      <button
        type="button"
        className="no"
        tabIndex={-1}
        aria-label={'Comment on line ' + n}
      >
        {n}
      </button>
      <span className="tx" dangerouslySetInnerHTML={{ __html: html }} />
    </div>
  );
});

// the file as it is now, or as it was at a milestone
function Version({ f }: { f: FileAnswer }) {
  const world = useWorld(),
    send = useSend(),
    { tags } = useServer();
  if (isOld(world, f.path) || !tags.length) return null;
  return (
    <select
      className={'btn' + (f.at ? ' then' : '')}
      aria-label="Which version of the file"
      value={f.at}
      onChange={e => send(open(rawURL(world, f.path, 0, 0, e.target.value)))}
    >
      <option value="">as it is now</option>
      {tags.map(t => (
        <option key={t} value={t}>
          as of {milestoneName(world, t)}
        </option>
      ))}
    </select>
  );
}

function Tools({ f, last }: { f: FileAnswer; last: number }) {
  const world = useWorld(),
    send = useSend(),
    { wrap, removed } = useApp(s => s.prefs),
    ours = !isOld(world, f.path);
  const next = (e: React.MouseEvent) => {
    const view = viewAround(e.currentTarget)!,
      edge = view.querySelector('.vscroll')!.getBoundingClientRect().top + 44,
      all = f.hunks.flatMap(
        h => view.querySelector(`.ln[data-n="${Math.min(h.at, last)}"]`) ?? [],
      ),
      to = all.find(x => x.getBoundingClientRect().top > edge) ?? all[0];
    if (to) scrollTo(view, to, 40);
  };
  return (
    <>
      <Version f={f} />
      {f.hunks.length > 0 && (
        <>
          <Toggle
            name="Removed"
            on={removed}
            set={on => send(prefs.set({ removed: on }))}
          />
          <button type="button" className="btn" onClick={next}>
            Next change
          </button>
        </>
      )}
      <Toggle name="Wrap" on={wrap} set={on => send(prefs.set({ wrap: on }))} />
      {ours && <Copy f={f} />}
      {ours && isText(world, f.path) && (
        <button
          type="button"
          className="btn"
          onClick={() => send(open(srcURL(world, f.path)))}
        >
          Read
        </button>
      )}
    </>
  );
}

function Outline({ f }: { f: FileAnswer }) {
  const world = useWorld();
  return (
    <>
      {f.mentions.length > 0 && <h3>Explained in</h3>}
      {f.mentions.map(([p, title, ls]) => (
        <Go key={p} to={srcURL(world, p, ls[0])}>
          {title}
        </Go>
      ))}
      {!!f.outline?.length && <h3>Defined here</h3>}
      {f.outline?.map(n => (
        <Go
          key={n.id}
          to={rawURL(world, f.path, n.line, 0, f.at)}
          className={'fn ' + n.kind}
        >
          {n.name}
        </Go>
      ))}
    </>
  );
}
