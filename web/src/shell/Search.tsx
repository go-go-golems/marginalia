// The window over the page that finds everything: pages, tickets, texts, names, files,
// commits, words inside of texts, and what a script of the repository adds. Ctrl-K opens it.
import {
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { flushSync } from 'react-dom';
import { api, why } from '../api/client.ts';
import type { Hit } from '../api/types.ts';
import { tiles } from '../dock/tree.ts';
import { labelOf, parse } from '../navigation/address.ts';
import { open, openAt } from '../navigation/open.ts';
import { selectWorld, useWorld } from '../state/selectors.ts';
import { type Thunk, useApp, useSend } from '../state/store.ts';
import {
  copy,
  hideSearch,
  type SearchState,
  showSearch,
  useOverlay,
} from './overlay.ts';

const MAC = /Mac|iPhone|iPad/.test(navigator.platform),
  CTRL = MAC ? '⌘' : 'Ctrl ';
export const KEY = CTRL + 'K';
// what one of each kind is called; a kind of a script has its own name
const ONE = new Map([
  ['page', 'Page'],
  ['ticket', 'Ticket'],
  ['text', 'Text'],
  ['symbol', 'Name'],
  ['file', 'File'],
  ['commit', 'Commit'],
  ['passage', 'In the text'],
  ['field', 'Field'],
]);
const LAST = 6, // of what was opened last
  AGAIN = 700; // ms, as long as the server has not read all texts

export function Search() {
  const { search } = useOverlay();
  useEffect(() => {
    const key = (e: globalThis.KeyboardEvent) => {
      // on a Mac, Ctrl-K deletes to the end of the line
      if (e.key.toLowerCase() !== 'k' || e.altKey || e.shiftKey) return;
      if (MAC ? !e.metaKey || e.ctrlKey : !e.ctrlKey || e.metaKey) return;
      e.preventDefault();
      // at once: the next letters are typed already
      flushSync(() => (search ? hideSearch() : showSearch({})));
    };
    document.addEventListener('keydown', key);
    return () => document.removeEventListener('keydown', key);
  }, [search]);
  return search && <Window into={search.into} />;
}

// Opens what was found, or copies its text. beside: on the right of what is in use
const choose =
  (h: Hit, beside: boolean, into?: string): Thunk =>
  (send, get) => {
    hideSearch();
    if (h.copy) return void copy(h.copy);
    const s = get(),
      w = selectWorld(s)!,
      a = h.to ? parse(h.to, w) : null,
      second = h.beside ? parse(h.beside, w) : null,
      by =
        (into && tiles(s.dock.tree).find(t => t.id === into)?.active) ||
        s.dock.focus;
    if (a)
      if (beside && by) send(openAt(a, by, 'right'));
      else send(open(h.to!, into ? { into } : { from: by }));
    else if (h.to) window.open(h.to, '_blank', 'noopener');
    if (a && second) send(openAt(second, a.key, 'right'));
  };

function useLast(): Hit[] {
  const w = useWorld(),
    now = useApp(s => s.dock.focus),
    last = useApp(s => s.prefs.last);
  return last
    .filter(k => k !== now)
    .flatMap(k => {
      const a = parse(k, w);
      if (!a) return [];
      const { label, small } = labelOf(a, w),
        title = w.texts.get('path' in a ? a.path : '')?.text.title ?? label;
      return { kind: 'Opened last', to: k, title, side: small };
    })
    .slice(0, LAST);
}

function Window({ into }: SearchState) {
  const send = useSend(),
    box = useRef<HTMLDivElement>(null),
    field = useRef<HTMLInputElement>(null),
    [typed, setTyped] = useState(''),
    [kind, setKind] = useState(''),
    [at, setAt] = useState(0),
    // Enter was pressed before the answer to the last letter was there
    [waits, setWaits] = useState<'here' | 'beside' | null>(null),
    words = typed.trim(),
    [reading, setReading] = useState(false),
    answer = api.useSearchQuery(
      { q: words, kind },
      { pollingInterval: reading ? AGAIN : 0 },
    ),
    { data, currentData } = answer,
    marks = data?.words ?? [],
    last = useLast(),
    hits =
      words || kind
        ? (data?.hits ?? [])
        : [
            ...last,
            ...(data?.hits.filter(h => !last.some(l => l.to === h.to)) ?? []),
          ],
    all = data?.kinds.reduce((n, k) => n + k.n, 0) ?? 0,
    now = Math.min(at, hits.length - 1);

  useLayoutEffect(() => {
    const before = document.activeElement;
    field.current!.focus();
    return () => {
      if (before instanceof HTMLElement && before.isConnected)
        before.focus({ preventScroll: true });
    };
  }, []);
  useEffect(() => {
    box.current
      ?.querySelector('[aria-selected="true"]')
      ?.scrollIntoView({ block: 'nearest' });
  }, [now, data]);
  useEffect(() => setReading(!!data?.reading), [data]);
  useEffect(() => {
    if (!waits || (!currentData && !answer.isError)) return;
    setWaits(null);
    const h = hits[now];
    if (h) take(h, waits === 'beside');
  });

  const ask = (words: string, kind: string) => {
    setTyped(words);
    setKind(kind);
    setAt(0);
    setWaits(null);
  };
  // a line that helps with typing keeps the window open
  const take = (h: Hit, beside: boolean) => {
    if (h.fill === undefined) return send(choose(h, beside, into));
    ask(h.fill, '');
    field.current!.focus();
  };
  const keys = (e: KeyboardEvent) => {
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key],
      names = ['', ...(data?.kinds.map(k => k.name) ?? [])];
    if (e.nativeEvent.isComposing) return; // Enter ends a word in Japanese
    if (e.key === 'Escape') {
      e.stopPropagation(); // what is below stays as it is
      hideSearch();
    } else if (step && hits.length)
      setAt((now + step + hits.length) % hits.length);
    else if (e.key === 'Enter')
      setWaits(e.ctrlKey || e.metaKey ? 'beside' : 'here');
    else if (e.key === 'Tab') {
      const i = names.indexOf(kind) + (e.shiftKey ? -1 : 1);
      ask(typed, names.at(i % names.length)!);
    } else return;
    e.preventDefault();
  };
  const press = (e: MouseEvent, h: Hit) => {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.button) return; // a tab of the browser
    e.preventDefault();
    take(h, false);
  };
  const chip = (name: string, title: string, n: number) => (
    <button
      type="button"
      key={name}
      tabIndex={-1}
      aria-pressed={kind === name}
      onClick={() => ask(typed, name)}
    >
      {title} <small>{n}</small>
    </button>
  );
  return (
    <div
      className="over"
      onPointerDown={e => e.target === e.currentTarget && hideSearch()}
    >
      <div
        className="search"
        role="dialog"
        aria-modal="true"
        aria-label="Search"
        ref={box}
        onKeyDown={keys}
      >
        <input
          ref={field}
          type="text"
          role="combobox"
          aria-expanded={hits.length > 0}
          aria-controls="found"
          aria-activedescendant={hits.length ? 'found-' + now : undefined}
          aria-autocomplete="list"
          aria-label="Search"
          placeholder="Search everything"
          autoComplete="off"
          spellCheck={false}
          value={typed}
          onChange={e => ask(e.target.value, kind)}
        />
        {data && (words || kind) && (
          // the field keeps the focus
          <div className="kinds" onPointerDown={e => e.preventDefault()}>
            {chip('', 'All', all)}
            {data.kinds.map(k => chip(k.name, k.title, k.n))}
          </div>
        )}
        <div id="found" role="listbox" aria-label="What was found">
          {hits.map((h, i) => (
            <a
              key={i}
              id={'found-' + i}
              role="option"
              tabIndex={-1}
              aria-selected={i === now}
              href={h.to}
              {...(h.to?.startsWith('/') && { 'data-in': '', 'data-card': '' })}
              onPointerMove={() => i !== now && setAt(i)}
              onClick={e => press(e, h)}
            >
              <b>{marked(h.title, marks)}</b>
              {h.side && <small>{marked(h.side, marks)}</small>}
              <i>{ONE.get(h.kind) ?? h.kind}</i>
              {h.about && <p>{marked(h.about, marks)}</p>}
            </a>
          ))}
          {words && currentData && !hits.length && !currentData.reading && (
            <p className="dim">Nothing fits all of this.</p>
          )}
          {words && data?.reading && (
            <p className="dim">The texts are still being read.</p>
          )}
          {answer.isError && <p className="wait">{why(answer.error)}</p>}
        </div>
        {data?.problems.map(p => (
          <pre key={p} className="mistake">
            {p}
          </pre>
        ))}
        <footer>
          <kbd>↵</kbd> open <kbd>{CTRL}↵</kbd> beside <kbd>Tab</kbd> one kind{' '}
          <kbd>Esc</kbd> close
        </footer>
      </div>
    </div>
  );
}

// the typed words stand out where they are
function marked(text: string, words: string[]): ReactNode {
  if (!words.length) return text;
  const some = words.map(w => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  return text
    .split(new RegExp(`(${some.join('|')})`, 'gi'))
    .map((s, i) => (i % 2 ? <mark key={i}>{s}</mark> : s));
}
