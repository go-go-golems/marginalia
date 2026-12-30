// A document to read: its paragraphs with their comments, folded sections, and at
// the end of a lab what it changed.
import { memo, useCallback, useMemo } from 'react';
import { api } from '../api/client.ts';
import type { FileAnswer, Thread } from '../api/types.ts';
import { beginOn } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { ThreadView } from '../comments/ThreadView.tsx';
import { textMenu } from '../comments/textMenu.ts';
import { type Address, lastPart } from '../navigation/address.ts';
import { open } from '../navigation/open.ts';
import { Go, Html } from '../shell/Html.tsx';
import { type Draft, locate, type On } from '../state/drafts.ts';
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
    <Text f={file.data!} files={tag ? then.data : undefined} active={active} />
  ) : null;
}

const NOTHING: string[] = [];
function Text({
  f,
  files,
  active,
}: {
  f: FileAnswer;
  files?: string[];
  active: boolean;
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
        old: f.old,
      }),
      [world, f.path, f.tag, files, f.meaning, f.old],
    ),
    lines = useMemo(() => f.text.split('\n'), [f.text]),
    all = useMemo(
      () =>
        pieces(
          f.blocks ?? blocks(f.text, facets?.map(x => x.id) ?? []),
          f.path,
        ),
      [f.text, f.blocks, f.path, facets],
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
        path: f.path,
        at: '',
        line: a.block.a,
        end: b.block.b,
        quote: lines.slice(a.block.a - 1, b.block.b),
        sel,
      }),
      [f.path, lines],
    ),
    draft = (on: On) => `doc:${f.path}:${on.line}`,
    ask = useCallback(
      (p: Part) => {
        const on = onOf(p);
        send(beginOn(draft(on), on));
      },
      [f.path, onOf, send],
    );
  const name = lastPart(f.path),
    folder = f.path
      .slice(0, -name.length)
      .replace(/^ttmp\/[\d/]+([^/]+?)--[^/]*/, '$1'),
    url = srcURL(world, f.path);
  return (
    <Frame
      title={name}
      folder={folder}
      active={active}
      version={f.text}
      tools={
        <button
          type="button"
          className="btn"
          onClick={() => send(open(rawURL(world, f.path)))}
        >
          Source
        </button>
      }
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
        <Origin text={f.text} />
        {all.map(piece =>
          piece.only && facet && piece.only !== facet ? null : (
            <PieceView key={piece.fold} piece={piece} ctx={ctx}>
              {p => (
                <PartView
                  key={parts.indexOf(p)}
                  p={p}
                  ctx={ctx}
                  lines={lines}
                  threads={threads.get(p)}
                  last={p === parts.at(-1)}
                  ask={ask}
                />
              )}
            </PieceView>
          ),
        )}
        {f.files && <MilestoneEnd f={f} />}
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
  lines,
  threads,
  last,
  ask,
}: {
  p: Part;
  ctx: Context;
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
    path = ctx.path!,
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
        <Drafts path={path} lines={lines} p={p} last={last} />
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

const onDoc = (d: Draft, path: string): d is Draft & { on: On } =>
  (d.kind === 'comment' || d.kind === 'note') &&
  d.on?.path === path &&
  d.key.startsWith('doc:');
// The unsent comments on this block. The text may have changed since they were
// begun, so their place is looked up each time.
function Drafts({
  path,
  lines,
  p: { block },
  last,
}: {
  path: string;
  lines: string[];
  p: Part;
  last: boolean;
}) {
  const all = useApp(s => s.drafts);
  return Object.values(all).map(d => {
    if (!onDoc(d, path)) return null;
    const [line, end] = locate(lines, d.on);
    if (end < block.a || (end > block.b && !last)) return null;
    const on = { ...d.on, line, end, quote: lines.slice(line - 1, end) };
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
