// A document to read: its paragraphs with their comments, folded sections, and at
// the end of a lab what it changed.
import { memo, type ReactNode, useCallback, useMemo, useRef } from 'react';
import { api } from '../api/client.ts';
import type { FileAnswer, Thread } from '../api/types.ts';
import { beginOn } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { ThreadView } from '../comments/ThreadView.tsx';
import { textMenu } from '../comments/textMenu.ts';
import { type Address, lastPart } from '../navigation/address.ts';
import { open } from '../navigation/open.ts';
import { Blocks } from '../pages/blocks.tsx';
import { plural, Why } from '../pages/parts.tsx';
import { Go, Html } from '../shell/Html.tsx';
import {
  type Draft,
  linesOf,
  locate,
  type On,
  type Thing,
} from '../state/drafts.ts';
import { prefs } from '../state/prefs.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { numbersIn } from '../text/codelines.ts';
import { noLinks } from '../text/html.ts';
import {
  type Block,
  blockHTML,
  blocks,
  front,
  headingHTML,
  oneLine,
} from '../text/markdown.ts';
import { type Context, Files, rawURL, srcURL } from '../text/world.ts';
import { Copy } from './Copy.tsx';
import { Failed } from './Failed.tsx';
import { Frame } from './Frame.tsx';
import { InCode, isInCode, type Placed } from './InCode.tsx';
import { MilestoneEnd } from './MilestoneEnd.tsx';
import {
  isAway,
  keep,
  type Kept,
  type Part,
  partAt,
  type Piece,
  pieces,
  shutBy,
} from './sections.ts';
import { type Range, usePick } from './usePick.ts';
import { useArrival, type ViewProps, whileActive } from './useView.ts';

type Doc = Extract<Address, { kind: 'doc' }>;
export function DocumentView({ address, active }: ViewProps<Doc>) {
  const { path } = address,
    base = useApp(s => s.prefs.base),
    file = api.useFileQuery(whileActive(active, { path, at: '', base })),
    tag = file.data?.tag,
    // a lab talks about the files as they were at its end
    then = api.useFilesQuery(tag ?? '', { skip: !tag }),
    ready = !!file.data && (!tag || !!then.data);
  useArrival(address.key, ready);
  if (file.error && !file.data) return <Failed error={file.error} />;
  return ready ? (
    <FileText
      f={file.data!}
      files={tag ? then.data : undefined}
      active={active}
    />
  ) : null;
}
function FileText(props: {
  f: FileAnswer;
  files: string[] | undefined;
  active: boolean;
}) {
  const { path } = props.f,
    world = useWorld(),
    send = useSend(),
    on = useMemo(() => ({ path }), [path]),
    name = lastPart(path);
  return (
    <Text
      {...props}
      id={path}
      on={on}
      url={srcURL(world, path)}
      title={name}
      folder={path
        .slice(0, -name.length)
        .replace(/^ttmp\/[\d/]+([^/]+?)--[^/]*/, '$1')}
      tools={
        <>
          <Copy f={props.f} />
          <button
            type="button"
            className="btn"
            onClick={() => send(open(rawURL(world, path)))}
          >
            Source
          </button>
        </>
      }
      end={props.f.files && <MilestoneEnd f={props.f} />}
    />
  );
}

const NOTHING: Record<string, boolean> = {};
// the lines of a listing: a drag over them does not leave it
const LINES = { line: '.cl', press: '.on', inside: 'pre' };
// Any text with its comments: a file, or a paper of the studio.
export function Text({
  f,
  files,
  active,
  id,
  on: what,
  url,
  title,
  folder,
  tools,
  above,
  end,
}: {
  f: FileAnswer;
  files?: string[];
  active: boolean;
  id: string; // for its drafts, and for what is folded
  on: Thing; // what a comment on it is about, without its lines
  url: string;
  title: string;
  folder: string;
  tools?: ReactNode;
  above?: ReactNode;
  end?: ReactNode;
}) {
  const world = useWorld(),
    send = useSend(),
    facets = world.config.facets ?? undefined,
    ctx = useMemo<Context>(
      () => ({
        world,
        path: f.path,
        at: f.tag,
        files: files && new Files(files),
        meaning: f.meaning,
        own: f.own,
        old: f.old,
      }),
      [world, f.path, f.tag, files, f.meaning, f.own, f.old],
    ),
    lines = useMemo(() => f.text.split('\n'), [f.text]),
    all = useMemo(
      () =>
        pieces(
          f.blocks ?? blocks(f.text, facets?.map(x => x.id) ?? []),
          id,
          f.view,
        ),
      [f.text, f.blocks, f.view, id, facets],
    ),
    parts = useMemo(() => all.flatMap(p => p.parts), [all]),
    kept = useRef<Kept>({ texts: [], keys: [], next: 0 }),
    keys = useMemo(() => {
      kept.current = keep(
        kept.current,
        parts.map(({ block: b }) => b.kind + (b.html ?? b.text)),
      );
      return new Map(parts.map((p, i) => [p, kept.current.keys[i]!]));
    }, [parts]),
    facet = useApp(s => s.prefs.facet),
    // what is on the text of the block that ends at a line
    threads = useMemo(() => {
      const at = new Map<Part, Thread[]>();
      for (const t of f.threads) {
        const p = (t.at && partAt(parts, t.to!)) || parts.at(-1);
        if (p) at.set(p, [...(at.get(p) ?? []), t]);
      }
      return at;
    }, [f.threads, parts]),
    { shut, left } = useMemo(
      () => shutBy(parts, id, f.view, threads),
      [parts, id, f.view, threads],
    ),
    folded = useApp(s => s.prefs.folded),
    without = left.filter(x => folded[x] ?? true),
    heads = parts.filter(
      p =>
        /^h[23]$/.test(p.block.kind) && !p.under.some(x => without.includes(x)),
    ),
    final = partAt(parts, Infinity),
    onOf = useCallback(
      (a: Part, last = a, sel?: string): On => {
        // in a view, what stands below can come first in the file
        const b = last.block.a < a.block.a ? a : last;
        return {
          ...what,
          at: '',
          line: a.block.a,
          end: b.block.b,
          quote: lines.slice(a.block.a - 1, b.block.b),
          sel,
        };
      },
      [what, lines],
    ),
    draft = (on: On) => `doc:${id}:${on.line}`,
    ask = useCallback(
      (p: Part) => {
        const on = onOf(p);
        send(beginOn(draft(on), on));
      },
      [id, onOf, send],
    ),
    onLines = (line: number, end: number, sel?: string): On => ({
      ...what,
      at: '',
      line,
      end,
      quote: lines.slice(line - 1, end),
      sel,
    }),
    // in HTML, a listing can begin in the first line of its block
    draftOfLines = (on: On) => `doc:${id}:code ${on.line}`,
    pick = usePick(LINES, null, ([a, b]) => {
      const on = onLines(a, b);
      send(beginOn(draftOfLines(on), on));
    });
  return (
    <Frame
      title={title}
      folder={folder}
      active={active}
      version={f.text}
      tools={tools}
      side={
        heads.length > 2
          ? {
              name: 'Outline',
              children: (
                <>
                  <h3>In this text</h3>
                  {heads.map((p, i) => (
                    <Go
                      key={i}
                      to={`${url}#${p.slug}`}
                      className={p.block.kind}
                    >
                      <Html html={noLinks(oneLine(p.block.text, { world }))} />
                    </Go>
                  ))}
                </>
              ),
            }
          : null
      }
    >
      <article
        className="prose"
        onPointerDown={pick.begin}
        onContextMenu={e => {
          const part = (x: HTMLElement) =>
              parts.find(p => p.block.a === +x.dataset.a!)!,
            code = (x: HTMLElement) => x.matches('.cl');
          send(
            textMenu(e, {
              url,
              root: e.currentTarget,
              // a selection of several lines has the whole listing around it
              spots: (place, words) =>
                place.closest('.cl') ||
                (words && place.closest('pre')?.querySelector('.cl'))
                  ? '.cl'
                  : '.blk',
              name: (first, last) =>
                !code(first)
                  ? 'this paragraph'
                  : first === last
                    ? 'this line'
                    : 'these lines',
              on: (first, last, sel) =>
                code(first)
                  ? onLines(+first.dataset.n!, +last.dataset.n!, sel)
                  : onOf(part(first), part(last), sel),
              draft: (on, first) =>
                code(first) ? draftOfLines(on) : draft(on),
            }),
          );
        }}
      >
        {f.mistakes?.map(x => (
          <div key={x} className="mistake">
            <p>There is a mistake in the script:</p>
            <pre>{x}</pre>
          </div>
        ))}
        {f.view && world.config.docs.includes(`view ${f.view.name}`) && (
          <p className="eyebrow">
            {f.view.name} <Why of={`view ${f.view.name}`} />
          </p>
        )}
        {above ??
          (f.view?.head ? (
            <div className="above">
              <Blocks
                list={f.view.head}
                ctx={ctx}
                own={<Origin text={f.text} />}
              />
            </div>
          ) : (
            <Origin text={f.text} />
          ))}
        {without.length > 0 && (
          <p className="eyebrow">
            {plural(without.length, 'section')}{' '}
            {without.length > 1 ? 'are' : 'is'} not shown.{' '}
            <button
              type="button"
              className="btn"
              onClick={() =>
                send(prefs.fold(Object.fromEntries(left.map(x => [x, false]))))
              }
            >
              Show
            </button>
          </p>
        )}
        {all.map(piece =>
          piece.only && facet && piece.only !== facet ? null : (
            <PieceView key={piece.fold} piece={piece} ctx={ctx} shut={shut}>
              {p => (
                <PartView
                  key={keys.get(p)}
                  p={p}
                  ctx={ctx}
                  on={what}
                  lines={lines}
                  threads={threads.get(p)}
                  picked={pick.range && inBlock(pick.range, p.block)}
                  last={p === final}
                  shut={shut}
                  ask={ask}
                />
              )}
            </PieceView>
          ),
        )}
        {end}
      </article>
    </Frame>
  );
}

// where a document is from: its ticket, or the commit that a report describes
function Origin({ text }: { text: string }) {
  const meta = useMemo(() => front(text), [text]);
  return (
    <>
      {meta.Ticket && (
        <p className="eyebrow">
          <Go to={'/ticket/' + encodeURIComponent(meta.Ticket)}>
            {meta.Ticket}
          </Go>
          {[meta.DocType, meta.LastUpdated?.slice(0, 10)]
            .filter(Boolean)
            .map(x => ' · ' + x)}
        </p>
      )}
      {meta.commit && (
        <p className="eyebrow">
          {(meta.written ?? meta.created ?? '').slice(0, 16).replace('T', ', ')}
          {' · '}
          <Go to={'/commit/' + encodeURIComponent(meta.commit)}>
            commit {meta.commit}
          </Go>
          {meta.model && ' · ' + meta.model}
          {meta.session && (
            <span title={`Session ${meta.session} in ${meta.worktree}`}>
              {' · '}session {meta.session.slice(0, 8)}
            </span>
          )}
        </p>
      )}
    </>
  );
}

// Blocks for one facet have a line at their side, and can be folded together.
function PieceView({
  piece,
  ctx,
  shut,
  children,
}: {
  piece: Piece;
  ctx: Context;
  shut: Set<string>;
  children: (p: Part) => React.ReactNode;
}) {
  const send = useSend(),
    folded = useApp(s => s.prefs.folded),
    facets = ctx.world.config.facets ?? [],
    i = facets.findIndex(f => f.id === piece.only),
    open = !folded[piece.fold];
  if (i < 0) return piece.parts.map(children);
  if (isAway(piece.under, folded, shut)) return null;
  return (
    <details className={`callout only facet-${i}`} open={open}>
      <summary
        onClick={e => {
          e.preventDefault();
          send(prefs.fold({ [piece.fold]: open }));
        }}
      >
        {facets[i]!.label}
      </summary>
      {piece.parts.map(children)}
    </details>
  );
}

const inBlock = (r: Range, b: Block) => (r[0] >= b.a && r[1] <= b.b ? r : null);
const NONE: Thread[] = [];

// One block, with what is written on it.
const PartView = memo(function PartView({
  p,
  ctx,
  on,
  lines,
  threads = NONE,
  picked,
  last,
  shut,
  ask,
}: {
  p: Part;
  ctx: Context;
  on: Thing;
  lines: string[];
  threads: Thread[] | undefined;
  picked: Range | null; // lines of a listing, while somebody drags over them
  last: boolean;
  shut: Set<string>; // closed until the reader opens it
  ask: (p: Part) => void;
}) {
  const { block } = p,
    html = useMemo(
      () => (p.fold ? headingHTML(block, ctx) : blockHTML(block, ctx, true)),
      [block, ctx, p.fold],
    ),
    root = useRef<HTMLDivElement>(null),
    code = useMemo(() => numbersIn(html), [html]),
    inside = threads.filter(t => t.at && isInCode(code, block, t.at, t.to!)),
    folded = useApp(s => (p.under.length ? s.prefs.folded : NOTHING)),
    away = isAway(p.under, folded, shut);
  return (
    <>
      <div
        className={`blk ${block.kind}${away ? ' away' : ''}`}
        data-a={block.a}
        data-slug={p.slug}
        data-ids={block.ids?.join(' ')}
        data-under={away ? JSON.stringify(p.under) : undefined}
        ref={root}
      >
        <button
          type="button"
          className="add"
          aria-label="Comment on this paragraph"
          onClick={() => ask(p)}
        >
          +
        </button>
        {p.fold ? (
          <Heading p={p} html={html} shut={shut.has(p.fold)} />
        ) : (
          <Html as="div" html={html} ctx={ctx} />
        )}
        {p.about && (
          <Html as="p" className="about" html={oneLine(p.about, ctx)} />
        )}
      </div>
      {/* behind the block: an effect of a child would run before the block is there */}
      {code.size > 0 && (
        <CodeTalk
          {...{ root, html, code, threads: inside, picked }}
          {...{ of: on, lines, p, last }}
        />
      )}
      <div className={away ? 'away' : undefined}>
        {threads
          .filter(t => !inside.includes(t))
          .map(t => (
            <ThreadView key={t.id} t={t} />
          ))}
        <Drafts of={on} lines={lines} p={p} last={last} code={code} />
      </div>
    </>
  );
});

function Heading({ p, html, shut }: { p: Part; html: string; shut: boolean }) {
  const send = useSend(),
    open = useApp(s => !(s.prefs.folded[p.fold!] ?? shut)),
    As = p.block.kind as 'h2' | 'h3' | 'h4';
  return (
    <As
      onClick={e => {
        const link = (e.target as Element).closest('a');
        if (!link && getSelection()?.isCollapsed !== false)
          send(prefs.fold({ [p.fold!]: open }));
      }}
    >
      <Html html={html} />
      <button
        type="button"
        className="fold"
        aria-label="Fold this section"
        aria-expanded={open}
      />
    </As>
  );
}

const onDoc = (d: Draft, of: Thing) => {
  const on = linesOf(d);
  return on && on.path === of.path && on.url === of.url && /^doc:/.test(d.key)
    ? on
    : null;
};
// The unsent comments on this block, or on the listing in it. The text may have changed
// since they were begun, so their place is looked up each time.
interface OfBlock {
  of: Thing;
  lines: string[];
  p: Part;
  last: boolean;
  code: Set<number>; // the lines of a listing
}
function useDrafts(
  { of, lines, p: { block }, last, code }: OfBlock,
  inside: boolean,
) {
  const all = useApp(s => s.drafts);
  return Object.values(all).flatMap(d => {
    const was = onDoc(d, of);
    if (!was) return [];
    const [line, end] = locate(lines, was);
    if (end < block.a || (end > block.b && !last)) return [];
    if (isInCode(code, block, line, end) !== inside) return [];
    return [
      { d, on: { ...was, line, end, quote: lines.slice(line - 1, end) } },
    ];
  });
}
const DraftView = ({ d, on }: { d: Draft; on: On }) => (
  <NewThread
    draftKey={d.key}
    name={d.kind === 'note' ? 'Save note' : 'Comment'}
    on={on}
  />
);
const Drafts = (props: OfBlock) =>
  useDrafts(props, false).map(x => <DraftView key={x.d.key} {...x} />);

// What is written on single lines of the listing in this block.
function CodeTalk({
  root,
  html,
  threads,
  picked,
  ...of
}: OfBlock & {
  root: React.RefObject<HTMLElement | null>;
  html: string;
  threads: Thread[];
  picked: Range | null;
}) {
  const drafts = useDrafts(of, true),
    placed: Placed[] = [
      ...threads.map(t => ({
        key: t.id,
        end: t.to!,
        what: <ThreadView t={t} />,
      })),
      ...drafts.map(({ d, on }) => ({
        key: d.key,
        end: on.end,
        what: <DraftView d={d} on={on} />,
      })),
    ];
  return (
    <InCode
      root={root}
      html={html}
      placed={placed}
      open={threads.filter(t => !t.resolved).map(t => [t.at!, t.to!])}
      picked={[
        ...(picked ? [picked] : []),
        ...drafts.map(({ on }): Range => [on.line, on.end]),
      ]}
    />
  );
}
