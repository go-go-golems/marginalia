// The list at the left: texts, source, tickets, the earlier project and what
// changed, and the field that finds a file or a name.
import {
  type ReactNode,
  useDeferredValue,
  useEffect,
  useRef,
  useState,
} from 'react';
import { flushSync } from 'react-dom';
import { api } from '../api/client.ts';
import type { LogEntry } from '../api/types.ts';
import { lastPart, parse, pathOf } from '../navigation/address.ts';
import { added } from '../pages/parts.tsx';
import { prefs } from '../state/prefs.ts';
import { selectWork, useServer, useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import {
  isOld,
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
  const send = useSend(),
    field = useRef<HTMLInputElement>(null),
    tree = useRef<HTMLDivElement>(null),
    [typed, setTyped] = useState(''),
    words = useDeferredValue(typed.trim().toLowerCase());
  useEffect(() => {
    const slash = (e: globalThis.KeyboardEvent) => {
      if (e.key !== '/' || e.ctrlKey || e.metaKey) return;
      if ((e.target as Element).closest?.('input, textarea, select')) return;
      e.preventDefault();
      // at once: the next letters are typed already
      flushSync(() => void send(prefs.set({ hideFiles: false })));
      field.current?.focus();
    };
    document.addEventListener('keydown', slash);
    return () => document.removeEventListener('keydown', slash);
  }, [send]);
  return (
    <nav id="files" aria-label="Files">
      <input
        className="field"
        id="filter"
        ref={field}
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
function File({ path, text }: { path: string; text: string }) {
  const world = useWorld(),
    { threads, changed } = useServer(),
    current = useCurrentFile() === path,
    [open, waiting] = threads[path] ?? [0, 0],
    lines = changed[path];
  return (
    <a
      data-in=""
      href={srcURL(world, path)}
      title={path}
      aria-current={current ? 'page' : undefined}
    >
      <span>{text}</span>
      {open > 0 && (
        <small className={waiting ? 'wait' : undefined} title="comments">
          {open} ✎
        </small>
      )}
      {lines && <small className="good">{added(...lines)}</small>}
    </a>
  );
}
// Its contents are made when it is opened: the earlier project has 2,000 files.
function Folder({
  prefix,
  paths,
  name,
}: {
  prefix: string;
  paths: string[];
  name: string;
}) {
  const send = useSend(),
    chosen = useApp(s => s.prefs.folders.includes(prefix)),
    inside = useCurrentFile().startsWith(prefix),
    [shut, setShut] = useState(false), // although the file in use is in it
    open = chosen || (inside && !shut);
  return (
    <details open={open}>
      <summary
        onClick={e => {
          e.preventDefault();
          setShut(open);
          send(prefs.toggle({ list: 'folders', item: prefix, on: !open }));
        }}
      >
        {name}
      </summary>
      {open && <Inside prefix={prefix} paths={paths} />}
    </details>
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
      {own.map(p => (
        <File key={p} path={p} text={p.slice(prefix.length)} />
      ))}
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
  const collections = useApp(selectWork)?.collections ?? [],
    tickets = [
      ...new Set(
        within(files, 'ttmp/').flatMap(
          p => /^ttmp\/\d+\/\d+\/\d+\/[^/]+\//.exec(p)?.[0] ?? [],
        ),
      ),
    ].reverse();
  return (
    <div>
      {collections.map(c => (
        <Part key={c.name} name={c.name} facet={c.facet}>
          {() =>
            c.texts.length ? (
              c.texts.map(t => (
                <File key={t.path} path={t.path} text={textName(t.path)} />
              ))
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
            tickets.map(d => (
              <Folder
                key={d}
                prefix={d}
                paths={within(files, d)}
                name={short(d).slice(0, -1)}
              />
            ))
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
      {rest
        .filter(p => !p.includes('/'))
        .map(p => (
          <File key={p} path={p} text={p} />
        ))}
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
      {(all ? news : news.slice(0, MANY)).map(p => (
        <File key={p} path={p} text={short(p)} />
      ))}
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
    { data: names = [] } = api.useFindQuery(words, { skip: words.length < 2 }),
    files = [...world.files.all, ...world.old.all].filter(p =>
      p.toLowerCase().includes(words),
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
      {files.slice(0, 80).map(p => (
        <File key={p} path={p} text={short(p)} />
      ))}
      {!files.length && <p className="dim">No file has that name.</p>}
    </div>
  );
}
