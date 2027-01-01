// The list at the left: texts, source, tickets, the earlier project and what
// changed, and the field that finds a file or a name.
import {
  type ReactNode,
  useDeferredValue,
  useEffect,
  useRef,
  useState,
} from 'react';
import { api } from '../api/client.ts';
import type { FileLabel, Folders, LogEntry } from '../api/types.ts';
import { lastPart, parse, pathOf } from '../navigation/address.ts';
import { added } from '../pages/parts.tsx';
import { prefs } from '../state/prefs.ts';
import { selectWork, useServer, useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import {
  isOld,
  isText,
  milestoneName,
  rawURL,
  srcURL,
  type World,
} from '../text/world.ts';
import { Go } from './Html.tsx';

const SOURCE = 'Source',
  TICKETS = 'Tickets',
  CHANGED = 'Changed',
  OLD = 'The earlier project';

export function FileList() {
  const tree = useRef<HTMLDivElement>(null),
    [typed, setTyped] = useState(''),
    words = useDeferredValue(typed.trim().toLowerCase());
  return (
    <nav id="files" aria-label="Files">
      <input
        className="field"
        id="filter"
        type="search"
        placeholder="Find a file or a name  /"
        aria-label="Find a file or a name"
        autoComplete="off"
        spellCheck={false}
        value={typed}
        onChange={e => setTyped(e.target.value)}
        onKeyDown={e => {
          if (e.key === 'Enter') tree.current?.querySelector('a')?.click();
          if (e.key !== 'Escape') return;
          setTyped('');
          e.currentTarget.blur();
        }}
      />
      <div id="tree" ref={tree}>
        {words ? <Found words={words} /> : <Everything />}
      </div>
    </nav>
  );
}

// ---- one file, one folder
// the file of the view in use; for another kind of view, the last one
function useCurrentFile() {
  const world = useWorld(),
    now = useApp(s => s.dock.focus && pathOf(parse(s.dock.focus, world))),
    last = useRef('');
  if (now) last.current = now;
  return last.current;
}
const NONE: Record<string, FileLabel> = {};
// what a script of the repository calls the files
const useLabels = () => useApp(selectWork)?.labels.names ?? NONE;
function File({
  path,
  text,
  behind,
  side,
}: {
  path: string;
  text: string;
  behind?: string; // in small letters
  side?: string;
}) {
  const world = useWorld(),
    { threads, changed } = useServer(),
    current = useCurrentFile() === path,
    [open, waiting] = threads[path] ?? [0, 0],
    lines = changed[path],
    read = isText(world, path);
  return (
    <a
      data-in=""
      href={srcURL(world, path)}
      // a text has a card, in which its path stands
      data-card={read ? '' : undefined}
      title={read ? undefined : path}
      aria-current={current ? 'page' : undefined}
    >
      <span>
        {text}
        {behind && <small className="behind"> {behind}</small>}
      </span>
      {side && <small>{side}</small>}
      {open > 0 && (
        <small className={waiting ? 'wait' : undefined} title="comments">
          {open} ✎
        </small>
      )}
      {lines && <small className="good">{added(...lines)}</small>}
    </a>
  );
}
// The files of one place. If two of them have the same label, their names stand behind.
function Files({
  paths,
  name,
}: {
  paths: string[];
  name: (p: string) => string;
}) {
  const labels = useLabels(),
    n = new Map<string | undefined, number>();
  for (const p of paths) {
    const l = labels[p]?.label;
    n.set(l, (n.get(l) ?? 0) + 1);
  }
  return paths.map(p => {
    const { label, side } = labels[p] ?? {};
    return (
      <File
        key={p}
        path={p}
        text={label ?? name(p)}
        behind={label && n.get(label)! > 1 ? name(p) : ''}
        side={side}
      />
    );
  });
}
// Files from everywhere: here only the path says which one it is.
function Anywhere({ paths }: { paths: string[] }) {
  const labels = useLabels();
  return paths.map(p => (
    <File key={p} path={p} text={short(p)} behind={labels[p]?.label} />
  ));
}
// One that opens and closes. Its contents are made when it is opened: the earlier
// project has 2,000 files.
function Closed({
  id,
  name,
  n,
  inside,
  ticket,
  children,
}: {
  id: string; // what is remembered as open
  name: string;
  n?: number; // how many are in it
  inside: boolean; // the file in use is, so it is open by itself
  ticket?: string; // the index.md, if it is the folder of a ticket: its card appears beside it, pointer.ts
  children: () => ReactNode;
}) {
  const send = useSend(),
    chosen = useApp(s => s.prefs.folders.includes(id)),
    [shut, setShut] = useState(false), // although the file in use is in it
    open = chosen || (inside && !shut);
  return (
    <details open={open}>
      <summary
        data-ticket={ticket}
        onClick={e => {
          e.preventDefault();
          setShut(open);
          send(prefs.toggle({ list: 'folders', item: id, on: !open }));
        }}
      >
        {name}
        {n !== undefined && <small>{n}</small>}
      </summary>
      {open && children()}
    </details>
  );
}
function Folder({
  prefix,
  paths,
  name,
  ticket,
}: {
  prefix: string;
  paths: string[];
  name: string;
  ticket?: string;
}) {
  const inside = useCurrentFile().startsWith(prefix);
  return (
    <Closed id={prefix} name={name} inside={inside} ticket={ticket}>
      {() => <Inside prefix={prefix} paths={paths} />}
    </Closed>
  );
}
function Inside({ prefix, paths }: { prefix: string; paths: string[] }) {
  const inner = new Map<string, string[]>(),
    own: string[] = [];
  for (const p of paths) {
    const i = p.indexOf('/', prefix.length),
      d = p.slice(0, i + 1);
    if (i < 0) own.push(p);
    else if (inner.has(d)) inner.get(d)!.push(p);
    else inner.set(d, [p]);
  }
  return (
    <>
      {[...inner].map(([d, ps]) => (
        <Folder
          key={d}
          prefix={d}
          paths={ps}
          name={d.slice(prefix.length, -1)}
        />
      ))}
      <Files paths={own} name={p => p.slice(prefix.length)} />
    </>
  );
}

// ---- tickets, in the folders that a script gives them, as on their page
const dirOf = (index: string) => index.replace(/[^/]*$/, '');
const holds = (f: Folders, p: string): boolean =>
  !!f.folders?.some(x => holds(x, p)) ||
  !!f.list?.some(i => p.startsWith(dirOf(i)));
function Grouped({
  f,
  draw,
}: {
  f: Folders;
  draw: (dir: string) => ReactNode;
}) {
  const current = useCurrentFile();
  return (
    <>
      {f.folders?.map(x => (
        <Closed
          key={x.to}
          id={x.to}
          name={x.title}
          n={x.n}
          inside={holds(x, current)}
        >
          {() => <Grouped f={x} draw={draw} />}
        </Closed>
      ))}
      {f.list?.map(i => draw(dirOf(i)))}
    </>
  );
}

// ---- sections
function Part({
  name,
  facet,
  children,
}: {
  name: string;
  facet?: string;
  children: () => ReactNode; // made only when it is open
}) {
  const send = useSend(),
    open = useApp(s => s.prefs.parts.includes(name)),
    only = useApp(s => s.prefs.facet);
  if (facet && only && facet !== only) return null;
  return (
    <details className="part" data-part={name} open={open}>
      <summary
        onClick={e => {
          e.preventDefault();
          send(prefs.toggle({ list: 'parts', item: name }));
        }}
      >
        <h3>{name}</h3>
      </summary>
      {open && children()}
    </details>
  );
}
function partOf(p: string, w: World) {
  const list = w.texts.get(p)?.of.name;
  if (list) return list;
  if (isOld(w, p)) return OLD;
  return p.startsWith('ttmp/') ? TICKETS : SOURCE;
}
// "01-initial-boot.md" is "1  initial boot"
const textName = (p: string) =>
  lastPart(p)
    .replace(/\.(md|html)$/, '')
    .replace(/^0?(\d+)-/, '$1  ')
    .replaceAll('-', ' ')
    .replace(/^README$/, 'overview');
// a ticket's path without its date and title
const short = (p: string) => p.replace(/^ttmp\/[\d/]+\/([^/]+?)--[^/]*/, '$1');
const within = (files: readonly string[], d: string) =>
  files.filter(p => p.startsWith(d));

function Everything() {
  const world = useWorld(),
    send = useSend(),
    { files } = useServer(),
    current = useCurrentFile();
  // the section with the file in use opens by itself, but can be closed again
  useEffect(() => {
    if (current)
      send(
        prefs.toggle({ list: 'parts', item: partOf(current, world), on: true }),
      );
    // not again when only the world has changed
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [current, send]);
  const work = useApp(selectWork),
    collections = work?.collections ?? [],
    problems = work?.labels.problems ?? [],
    // two tickets can have the same ID
    indexes = new Map(work?.tickets.map(t => [dirOf(t.index), t.index])),
    groups = work?.folders['/tickets'],
    tickets = [
      ...new Set(
        within(files, 'ttmp/').flatMap(
          p => /^ttmp\/\d+\/\d+\/\d+\/[^/]+\//.exec(p)?.[0] ?? [],
        ),
      ),
    ].reverse(),
    ticket = (d: string) => (
      <Folder
        key={d}
        prefix={d}
        paths={within(files, d)}
        name={short(d).slice(0, -1)}
        ticket={indexes.get(d)}
      />
    );
  return (
    <div>
      {problems.map(p => (
        <pre key={p} className="mistake">
          {p}
        </pre>
      ))}
      {collections.map(c => (
        <Part key={c.name} name={c.name} facet={c.facet}>
          {() =>
            c.texts.length ? (
              <Files paths={c.texts.map(t => t.path)} name={textName} />
            ) : (
              <p className="dim">
                Nothing yet. Files like {c.files} appear here.
              </p>
            )
          }
        </Part>
      ))}
      <Part name={SOURCE}>{() => <Source />}</Part>
      {tickets.length > 0 && (
        <Part name={TICKETS}>
          {() =>
            groups ? (
              <>
                <Grouped f={groups} draw={ticket} />
                {/* those without an index.md are on no page */}
                {tickets.filter(d => !indexes.has(d)).map(ticket)}
              </>
            ) : (
              tickets.map(ticket)
            )
          }
        </Part>
      )}
      {world.old.all.length > 0 && (
        <Part name={OLD}>
          {() => (
            <Folder
              prefix={world.prefix}
              paths={[...world.old.all]}
              name={world.config.earlier!.name}
            />
          )}
        </Part>
      )}
      <Part name={CHANGED}>{() => <Changed />}</Part>
    </div>
  );
}
// Folders of source; those with nothing but texts and tickets have their own sections.
function Source() {
  const { files } = useServer(),
    world = useWorld(),
    first = world.config.source.first ?? [],
    rest = files.filter(p => !world.texts.has(p) && !p.startsWith('ttmp/')),
    tops = new Set(
      rest.filter(p => p.includes('/')).map(p => p.slice(0, p.indexOf('/'))),
    ),
    order = [
      ...first.filter(d => tops.has(d)),
      ...[...tops].filter(d => !first.includes(d)),
    ];
  return (
    <>
      {order.map(d => (
        <Folder
          key={d}
          prefix={d + '/'}
          paths={within(rest, d + '/')}
          name={d}
        />
      ))}
      <Files paths={rest.filter(p => !p.includes('/'))} name={p => p} />
    </>
  );
}
const MANY = 25;
function Changed() {
  const send = useSend(),
    world = useWorld(),
    { changed, tags } = useServer(),
    base = useApp(s => s.prefs.base),
    log = useApp(selectWork)?.log ?? ([] as LogEntry[]),
    news = Object.keys(changed).sort(),
    [all, showAll] = useState(false);
  return (
    <>
      <select
        className="btn"
        aria-label="Show changes since"
        value={base}
        onChange={e => send(prefs.set({ base: e.target.value }))}
      >
        <option value="HEAD">the last commit</option>
        {[...tags].reverse().map(t => (
          <option key={t} value={t}>
            the end of {milestoneName(world, t)}
          </option>
        ))}
        {log.slice(1).map(c => (
          <option key={c.id} value={c.id}>
            {c.id} {c.subject}
          </option>
        ))}
      </select>
      <Anywhere paths={all ? news : news.slice(0, MANY)} />
      {!all && news.length > MANY && (
        <button type="button" className="btn" onClick={() => showAll(true)}>
          and {news.length - MANY} more
        </button>
      )}
      {!news.length && <p className="dim">Nothing.</p>}
    </>
  );
}

function Found({ words }: { words: string }) {
  const world = useWorld(),
    labels = useLabels(),
    { data: names = [] } = api.useFindQuery(words, { skip: words.length < 2 }),
    fits = (s = '') => s.toLowerCase().includes(words),
    files = [...world.files.all, ...world.old.all].filter(
      p => fits(p) || fits(labels[p]?.label),
    );
  return (
    <div>
      {names.length > 0 && <h3>Names</h3>}
      {names.slice(0, 14).map(n => (
        <Go key={n.id} to={rawURL(world, n.path, n.line)} className="fn">
          <span>{n.name}</span>
          <small>
            {isOld(world, n.path)
              ? world.config.earlier!.name
              : lastPart(n.path)}
          </small>
        </Go>
      ))}
      <h3>Files</h3>
      <Anywhere paths={files.slice(0, 80)} />
      {!files.length && <p className="dim">No file has that name.</p>}
    </div>
  );
}
