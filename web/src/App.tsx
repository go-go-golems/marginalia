// The page: a bar, the list of files, and the dock with the views.
import { useCallback, useEffect, useRef } from 'react';
import { api, why } from './api/client.ts';
import { Dock } from './dock/Dock.tsx';
import { parse } from './navigation/address.ts';
import { labels } from './navigation/open.ts';
import { Bar } from './shell/Bar.tsx';
import { Card } from './shell/Card.tsx';
import { Columns } from './shell/Columns.tsx';
import { FileList } from './shell/FileList.tsx';
import { Go } from './shell/Html.tsx';
import { Menu } from './shell/Menu.tsx';
import { usePointer } from './shell/pointer.ts';
import { showSearch } from './shell/overlay.ts';
import { Search } from './shell/Search.tsx';
import { Toasts } from './shell/Toasts.tsx';
import { Tracker } from './shell/Tracker.tsx';
import { selectWorld, useServer, useWorld } from './state/selectors.ts';
import { useApp } from './state/store.ts';
import { View } from './views/View.tsx';

export function App() {
  const base = useApp(s => s.prefs.base),
    first = [
      api.useConfigQuery(),
      api.useStateQuery(base),
      api.useWorkQuery(),
      api.useOldQuery(),
    ],
    failed = first.find(q => q.isError && !q.data),
    ready = useApp(s => !!selectWorld(s));
  useEffect(() => {
    if (!failed) return;
    const t = setTimeout(() => location.reload(), 4000);
    return () => clearTimeout(t);
  }, [failed]);
  if (ready) return <Window />;
  return failed ? <p className="page dim">{why(failed.error)}</p> : null;
}

function Window() {
  const theme = useApp(s => s.prefs.theme);
  usePointer();
  useEffect(() => {
    if (theme) document.documentElement.dataset.theme = theme;
  }, [theme]);
  return (
    <>
      <Bar />
      <Stale />
      <Problems />
      <Columns list={<FileList />}>
        <Views />
      </Columns>
      <Search />
      <Card />
      <Menu />
      <div id="corner">
        <Toasts />
        <Tracker />
      </div>
    </>
  );
}

function Views() {
  const world = useWorld(),
    dock = useApp(s => s.dock),
    label = labels(dock, world),
    view = useCallback(
      (key: string, active: boolean) => {
        const a = parse(key, world);
        return a ? (
          <View address={a} active={active} />
        ) : (
          <p className="page dim">There is no such page.</p>
        );
      },
      [world],
    );
  return (
    <Dock
      label={label}
      view={view}
      className={key => parse(key, world)?.kind ?? ''}
      onAdd={into => showSearch({ into })}
    >
      <p className="page dim">
        Nothing is open. <Go to="/">Show the first page</Go>
      </p>
    </Dock>
  );
}

// The script of the repository has changed, but its changes do not count.
function Problems() {
  return useWorld().config.problems.map(p => (
    <div key={p.about} className="notice problem" role="status">
      {p.about}
      {p.text && <pre>{p.text}</pre>}
    </div>
  ));
}

// The page itself was built anew while it was open.
function Stale() {
  const { app } = useServer(),
    first = useRef(app);
  return first.current === app ? null : (
    <button type="button" className="stale" onClick={() => location.reload()}>
      This page itself has changed. Load it again
    </button>
  );
}
