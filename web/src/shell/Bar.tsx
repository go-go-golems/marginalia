// The bar at the top: the pages, who is here, and how things look.
import { useState } from 'react';
import { shallowEqual } from 'react-redux';
import { People } from '../people/People.tsx';
import { api } from '../api/client.ts';
import { MOST, sendAside } from '../comments/actions.ts';
import { parse } from '../navigation/address.ts';
import { dock, type Arrangement } from '../dock/slice.ts';
import { aside } from '../state/drafts.ts';
import { prefs } from '../state/prefs.ts';
import {
  selectNews,
  selectWork,
  useServer,
  useWorld,
} from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { listURL } from '../text/world.ts';
import { Go } from './Html.tsx';
import { showMenu, showSearch } from './overlay.ts';
import { KEY } from './Search.tsx';

export function Bar() {
  const world = useWorld(),
    send = useSend(),
    hideFiles = useApp(s => s.prefs.hideFiles);
  return (
    <header className="bar">
      <button
        type="button"
        className="btn"
        aria-controls="files"
        aria-pressed={!hideFiles}
        onClick={() => send(prefs.set({ hideFiles: !hideFiles }))}
      >
        Files
      </button>
      <button
        type="button"
        className="btn"
        title={KEY}
        aria-haspopup="dialog"
        onClick={() => showSearch({})}
      >
        Search
      </button>
      <Go to="/" className="brand">
        {world.config.title}
      </Go>
      <Pages />
      <NotSent />
      <Watch />
      <Facets />
      <People />
      <Layouts />
      <Theme />
    </header>
  );
}

// The page that the view in use belongs to: a lab to the labs, a commit to the commits
function useCurrent() {
  const world = useWorld(),
    a = useApp(s => (s.dock.focus ? parse(s.dock.focus, world) : null), same);
  if (a?.kind === 'doc') {
    const c = world.texts.get(a.path)?.of;
    return c && listURL(c);
  }
  if (a?.kind === 'studio' || a?.kind === 'work' || a?.kind === 'paper')
    return '/studio';
  return a?.kind === 'ticket'
    ? '/tickets'
    : a?.kind === 'commit'
      ? '/commits'
      : a?.key;
}
const same = (a: { key: string } | null, b: { key: string } | null) =>
  a?.key === b?.key;

function Pages() {
  const { collections, pages, studio } = useWorld().config,
    tickets = useApp(s => !!selectWork(s)?.tickets.length),
    current = useCurrent(),
    home = collections.find(c => c.home),
    link = (to: string, name: React.ReactNode) => (
      <a
        data-in=""
        key={to}
        href={to}
        aria-current={to === current || undefined}
      >
        {name}
      </a>
    );
  return (
    <nav aria-label="Pages">
      {link('/', home?.name ?? 'Start')}
      {collections
        .filter(c => c.about && !c.home)
        .map(c => link(listURL(c), c.name))}
      {pages.map(p => link(p.address, p.title))}
      {studio && link('/studio', 'Studio')}
      {tickets && link('/tickets', 'Tickets')}
      {tickets && link('/diary', 'Diary')}
      {link('/commits', 'Commits')}
      {link(
        '/comments',
        <>
          Comments
          <Count />
        </>,
      )}
      {link('/notes', 'Notes')}
    </nav>
  );
}
function Count() {
  const { waiting } = useServer(),
    news = useApp(selectNews).length;
  if (!news && !waiting) return null;
  return (
    <span
      className={'count' + (news ? ' new' : '')}
      title={news ? 'new answers' : 'waiting for an answer'}
    >
      {news || waiting}
    </span>
  );
}

// Finished comments that wait to be sent together. One that is being written again is
// not finished
function NotSent() {
  const send = useSend(),
    some = useApp(s => aside(s.drafts).filter(d => d.later), shallowEqual),
    [busy, setBusy] = useState(false);
  if (!some.length) return null;
  return (
    <span className="unsent">
      <Go to="/comments">{some.length} not sent</Go>
      <button
        type="button"
        className="btn primary"
        disabled={busy}
        onClick={() => {
          setBusy(true);
          void send(sendAside(some.slice(0, MOST))).finally(() =>
            setBusy(false),
          );
        }}
      >
        {some.length > MOST
          ? `Send ${MOST}`
          : some.length > 1
            ? 'Send all'
            : 'Send'}
      </button>
    </span>
  );
}

function Watch() {
  const { watching } = useServer(),
    base = useApp(s => s.prefs.base),
    { isError } = api.useStateQuery(base);
  return (
    <span
      className={'stat' + (isError ? ' wait' : watching ? ' on' : '')}
      id="watch"
      role="status"
    >
      {isError
        ? 'The server is not running'
        : watching
          ? 'LLM reads comments'
          : ''}
    </span>
  );
}

// parts of a text can be for one facet: for one of two processors, for example
function Facets() {
  const { facets } = useWorld().config,
    send = useSend(),
    now = useApp(s => s.prefs.facet);
  if (!facets?.length) return null;
  return (
    <span className="switch" role="group" aria-label="Show the text for">
      {[...facets, { id: '', label: facets.length > 2 ? 'All' : 'Both' }].map(
        (f, i) => (
          <button
            type="button"
            key={f.id}
            className={f.id ? 'facet-' + i : ''}
            aria-pressed={now === f.id}
            onClick={() => send(prefs.set({ facet: f.id }))}
          >
            {f.label}
          </button>
        ),
      )}
    </span>
  );
}

function Layouts() {
  const send = useSend(),
    { source } = useWorld().config,
    { files } = useServer(),
    folder = source.first?.[0],
    some = files.find(p => folder && p.startsWith(folder + '/')) ?? files[0],
    arrange = (how: Arrangement) => () =>
      send(dock.arranged({ how, read: '/', src: '/src/' + some }));
  return (
    <button
      type="button"
      className="btn"
      id="layouts"
      aria-haspopup="menu"
      onClick={e =>
        showMenu({
          by: e.currentTarget,
          items: [
            { text: 'Text beside source', act: arrange('row') },
            { text: 'Text above source', act: arrange('col') },
            { text: 'Everything in one tile', act: arrange('one') },
          ],
        })
      }
    >
      Layout
    </button>
  );
}

const isDark = (theme: string | null) =>
  theme ? theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
function Theme() {
  const send = useSend(),
    dark = isDark(useApp(s => s.prefs.theme));
  return (
    <button
      type="button"
      className="btn"
      id="theme"
      onClick={() => send(prefs.set({ theme: dark ? 'light' : 'dark' }))}
    >
      {dark ? 'Light' : 'Dark'}
    </button>
  );
}
