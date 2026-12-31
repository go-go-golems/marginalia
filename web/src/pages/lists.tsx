// The lists of tickets and of texts: as they are, or in the folders that a script
// of the repository divides them into.
import type { ReactNode } from 'react';
import type {
  Folder,
  Folders,
  Text,
  TextList,
  Ticket,
  Work,
} from '../api/types.ts';
import { Go } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { folderAt, srcURL } from '../text/world.ts';
import { Line, minutes, Page, plural, Row, shorten } from './parts.tsx';

export const ticketURL = (t: Ticket) => '/ticket/' + encodeURIComponent(t.id);
export const undone = (t: Ticket) => t.tasks.filter(x => !x.done);

const TextRow = ({ t }: { t: Text }) => (
  <Row
    to={srcURL(useWorld(), t.path)}
    title={t.title}
    about={t.about}
    side={[t.date, minutes(t.words)].filter(Boolean).join(' · ')}
  />
);
const TicketRow = ({ t }: { t: Ticket }) => (
  <Row
    to={ticketURL(t)}
    title={t.title}
    side={`${t.id} · ${t.status} · ${t.tasks.length - undone(t).length} of ${plural(t.tasks.length, 'task')} done`}
  />
);
// a text of the first page
const Card = ({ t, of }: { t: Text; of: TextList }) => (
  <li>
    <Go to={srcURL(useWorld(), t.path)}>
      <b className="n">{t.n}</b>
      <div>
        <h3>{t.title}</h3>
        <p>
          <Line text={shorten(t.about, 230)} inLink />
        </p>
        <small>
          {minutes(t.words)}
          {of.milestone && !t.tag && ' · being written'}
        </small>
      </div>
    </Go>
  </li>
);

type Draw = (paths: string[]) => ReactNode;
const some = <T,>(all: T[], path: (x: T) => string, paths: string[]) => {
  const by = new Map(all.map(x => [path(x), x]));
  return paths.flatMap(p => by.get(p) ?? []);
};
// what the list at this address has, and how entries of it look
function listOf(d: Work, at: string): { all: string[]; draw: Draw } {
  const c = d.collections.find(c => c.address === at);
  if (!c)
    return {
      // two tickets can have one name, so the path tells them apart
      all: d.tickets.map(t => t.index),
      draw: paths =>
        some(d.tickets, t => t.index, paths).map(t => (
          <TicketRow key={t.index} t={t} />
        )),
    };
  return {
    all: c.texts.map(t => t.path),
    draw: paths => {
      const texts = some(c.texts, t => t.path, paths);
      return c.home ? (
        <ol className="labs">
          {texts.map(t => (
            <Card key={t.path} t={t} of={c} />
          ))}
        </ol>
      ) : (
        texts.map(t => <TextRow key={t.path} t={t} />)
      );
    },
  };
}

const Inside = ({ f, draw }: { f: Folders; draw: Draw }) => (
  <>
    {f.folders?.map(x => (
      <Part key={x.to} f={x} draw={draw} first={f.folders!.length === 1} />
    ))}
    {f.list && draw(f.list)}
  </>
);
// The browser opens and closes it. Its title leads to a page of its own.
const Part = ({
  f,
  draw,
  first,
}: {
  f: Folder;
  draw: Draw;
  first: boolean;
}) => (
  <details className="folder" open={first}>
    <summary>
      <Go to={f.to}>{f.title}</Go>
      <i>{f.n}</i>
      {f.about && (
        <span>
          <Line text={f.about} />
        </span>
      )}
    </summary>
    <Inside f={f} draw={draw} />
  </details>
);

export function List({ d, at }: { d: Work; at: string }) {
  const { all, draw } = listOf(d, at),
    f = d.folders[at];
  if (!f) return draw(all);
  return (
    <>
      {f.error && (
        <div className="mistake">
          <p>
            This list has no folders, because there is a mistake in the script:
          </p>
          <pre>{f.error}</pre>
        </div>
      )}
      {!f.folders?.length && !f.list?.length && (
        <p className="dim">There is nothing in it.</p>
      )}
      <Inside f={f} draw={draw} />
    </>
  );
}

export function FolderPage({ d, to }: { d: Work; to: string }) {
  const { list, way } = folderAt(useWorld(), to)!,
    here = way.at(-1)?.to === to ? way.at(-1) : undefined,
    above = here ? way.slice(0, -1) : way;
  return (
    <Page>
      <nav className="eyebrow">
        <Go to={list.address}>{list.name}</Go>
        {above.map(f => (
          <span key={f.to}>
            {' › '}
            <Go to={f.to}>{f.title}</Go>
          </span>
        ))}
      </nav>
      {here ? (
        <>
          <h1>{here.title}</h1>
          {here.about && (
            <p className="lead">
              <Line text={here.about} />
            </p>
          )}
          <Inside f={here} draw={listOf(d, list.address).draw} />
        </>
      ) : (
        <p className="dim">There is no such folder.</p>
      )}
    </Page>
  );
}
