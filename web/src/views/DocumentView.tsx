// A document to read: its paragraphs with their comments, folded sections, and at
// the end of a lab what it changed.
import { memo, type ReactNode, useCallback, useMemo } from 'react';
import { api } from '../api/client.ts';
import type { FileAnswer, Thread } from '../api/types.ts';
import { beginOn } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { ThreadView } from '../comments/ThreadView.tsx';
import { textMenu } from '../comments/textMenu.ts';
import { type Address, lastPart } from '../navigation/address.ts';
import { open } from '../navigation/open.ts';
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
import { noLinks } from '../text/html.ts';
import {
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
import { MilestoneEnd } from './MilestoneEnd.tsx';
import { type Part, type Piece, pieces } from './sections.ts';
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

const NOTHING: string[] = [];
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
        pieces(f.blocks ?? blocks(f.text, facets?.map(x => x.id) ?? []), id),
      [f.text, f.blocks, id, facets],
    ),
    parts = useMemo(() => all.flatMap(p => p.parts), [all]),
    heads = parts.filter(p => /^h[23]$/.test(p.block.kind)),
    facet = useApp(s => s.prefs.facet),
    // what is on the text of the block that ends at a line
    threads = useMemo(() => {
      const at = new Map<Part, Thread[]>();
      for (const t of f.threads) {
        const p =
          (t.at && parts.findLast(p => p.block.a <= t.to!)) || parts.at(-1);
        if (p) at.set(p, [...(at.get(p) ?? []), t]);
      }
      return at;
    }, [f.threads, parts]),
    onOf = useCallback(
      (a: Part, b = a, sel?: string): On => ({
        ...what,
        at: '',
        line: a.block.a,
        end: b.block.b,
        quote: lines.slice(a.block.a - 1, b.block.b),
        sel,
      }),
      [what, lines],
    ),
    draft = (on: On) => `doc:${id}:${on.line}`,
    ask = useCallback(
      (p: Part) => {
        const on = onOf(p);
        send(beginOn(draft(on), on));
      },
      [id, onOf, send],
    );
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
        onContextMenu={e => {
          const part = (x: HTMLElement) =>
            parts.find(p => p.block.a === +x.dataset.a!)!;
          send(
            textMenu(e, {
              url,
              root: e.currentTarget,
              spots: '.blk',
              name: () => 'this paragraph',
              on: (first, last, sel) => onOf(part(first), part(last), sel),
              draft,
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
        {above ?? <Origin text={f.text} />}
        {all.map(piece =>
          piece.only && facet && piece.only !== facet ? null : (
            <PieceView key={piece.fold} piece={piece} ctx={ctx}>
              {p => (
                <PartView
                  key={parts.indexOf(p)}
                  p={p}
                  ctx={ctx}
                  on={what}
                  lines={lines}
                  threads={threads.get(p)}
                  last={p === parts.at(-1)}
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

const hidden = (under: string[], folded: string[]) =>
  under.some(x => folded.includes(x));

// Blocks for one facet have a line at their side, and can be folded together.
function PieceView({
  piece,
  ctx,
  children,
}: {
  piece: Piece;
  ctx: Context;
  children: (p: Part) => React.ReactNode;
}) {
  const send = useSend(),
    folded = useApp(s => s.prefs.folded),
    facets = ctx.world.config.facets ?? [],
    i = facets.findIndex(f => f.id === piece.only),
    open = !folded.includes(piece.fold);
  if (i < 0) return piece.parts.map(children);
  if (hidden(piece.under, folded)) return null;
  return (
    <details className={`callout only facet-${i}`} open={open}>
      <summary
        onClick={e => {
          e.preventDefault();
          send(prefs.toggle({ list: 'folded', item: piece.fold }));
        }}
      >
        {facets[i]!.label}
      </summary>
      {piece.parts.map(children)}
    </details>
  );
}

// One block, with what is written on it.
const PartView = memo(function PartView({
  p,
  ctx,
  on,
  lines,
  threads,
  last,
  ask,
}: {
  p: Part;
  ctx: Context;
  on: Thing;
  lines: string[];
  threads: Thread[] | undefined;
  last: boolean;
  ask: (p: Part) => void;
}) {
  const { block } = p,
    html = useMemo(
      () => (p.fold ? headingHTML(block, ctx) : blockHTML(block, ctx)),
      [block, ctx, p.fold],
    ),
    folded = useApp(s => (p.under.length ? s.prefs.folded : NOTHING)),
    away = hidden(p.under, folded);
  return (
    <>
      <div
        className={`blk ${block.kind}${away ? ' away' : ''}`}
        data-a={block.a}
        data-slug={p.slug}
        data-ids={block.ids?.join(' ')}
        data-under={away ? JSON.stringify(p.under) : undefined}
      >
        <button
          type="button"
          className="add"
          aria-label="Comment on this paragraph"
          onClick={() => ask(p)}
        >
          +
        </button>
        {p.fold ? <Heading p={p} html={html} /> : <Html as="div" html={html} />}
      </div>
      <div className={away ? 'away' : undefined}>
        {threads?.map(t => (
          <ThreadView key={t.id} t={t} />
        ))}
        <Drafts of={on} lines={lines} p={p} last={last} />
      </div>
    </>
  );
});

function Heading({ p, html }: { p: Part; html: string }) {
  const send = useSend(),
    open = useApp(s => !s.prefs.folded.includes(p.fold!)),
    As = p.block.kind as 'h2' | 'h3' | 'h4';
  return (
    <As
      onClick={e => {
        const link = (e.target as Element).closest('a');
        if (!link && getSelection()?.isCollapsed !== false)
          send(prefs.toggle({ list: 'folded', item: p.fold! }));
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
// The unsent comments on this block. The text may have changed since they were
// begun, so their place is looked up each time.
function Drafts({
  of,
  lines,
  p: { block },
  last,
}: {
  of: Thing;
  lines: string[];
  p: Part;
  last: boolean;
}) {
  const all = useApp(s => s.drafts);
  return Object.values(all).map(d => {
    const was = onDoc(d, of);
    if (!was) return null;
    const [line, end] = locate(lines, was);
    if (end < block.a || (end > block.b && !last)) return null;
    const on = { ...was, line, end, quote: lines.slice(line - 1, end) };
    return (
      <NewThread
        key={d.key}
        draftKey={d.key}
        name={d.kind === 'note' ? 'Save note' : 'Comment'}
        on={on}
      />
    );
  });
}
