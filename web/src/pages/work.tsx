// The pages about the work: the first page, collections of texts, tickets, diaries
// and commits.
import type { LogEntry, Step, Ticket, Work } from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { Go } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { when } from '../text/dates.ts';
import { listURL, rawURL, srcURL } from '../text/world.ts';
import { List, ticketURL, undone } from './lists.tsx';
import { Line, Page, plural, Row, Section, shorten, Why } from './parts.tsx';

const StepRow = ({ s, ticket }: { s: Step; ticket?: Ticket }) => (
  <Row
    to={srcURL(useWorld(), s.path, s.line)}
    title={`${s.n}. ${s.title}`}
    about={shorten(s.about, 190)}
    side={ticket?.id}
  />
);
const CommitRow = ({ c, ahead }: { c: LogEntry; ahead: string[] }) => (
  <Row
    to={'/commit/' + c.id}
    title={c.subject}
    side={when(+c.ts) + (ahead.includes(c.id) ? ' · not pushed' : '')}
  />
);
const newestFirst = (t: Ticket) => [...t.steps].reverse();

export function Home({ d }: { d: Work }) {
  const world = useWorld(),
    { title, lead, guide } = world.config,
    home = d.collections.find(c => c.home),
    todo = d.tickets.flatMap(t => undone(t).map(x => ({ t, x }))),
    steps = d.tickets.flatMap(t => newestFirst(t).map(s => ({ t, s })));
  return (
    <Page>
      <header className="lead">
        <h1>
          {title} {home && <Why of={`collection ${home.name}`} />}
        </h1>
        {lead && <p>{lead}</p>}
        {guide && (
          <p>
            <Go to={srcURL(world, guide)}>How to work with it</Go>
          </p>
        )}
      </header>
      {home && <List d={d} at={home.address} />}
      <div className="two">
        {d.collections
          .filter(c => c.about && !c.home)
          .map(c => (
            <Section
              key={c.name}
              title={
                <>
                  {c.name} <Why of={`collection ${c.name}`} />
                </>
              }
              more={<Go to={listURL(c)}>all</Go>}
            >
              {c.texts.length > 0 && <List d={d} at={c.address} />}
            </Section>
          ))}
        <Section title="Open tasks">
          {todo.length > 0 && (
            <ul className="todo">
              {todo.map(({ t, x }, i) => (
                <li key={i}>
                  <Line text={x.text} />{' '}
                  <Go to={ticketURL(t)} className="dim">
                    {t.id}
                  </Go>
                </li>
              ))}
            </ul>
          )}
        </Section>
        <Section title="Newest diary entries" more={<Go to="/diary">all</Go>}>
          {steps.slice(0, 6).map(({ t, s }) => (
            <StepRow key={s.path + s.line} s={s} ticket={t} />
          ))}
        </Section>
        <Section title="Tickets" more={<Go to="/tickets">all</Go>}>
          {d.tickets.length > 0 && <List d={d} at="/tickets" />}
        </Section>
        <Section
          title="Commits"
          more={
            <>
              <Go to="/commits">all</Go>
              {d.dirty > 0 && ` · ${plural(d.dirty, 'file')} not committed`}
            </>
          }
        >
          {d.log.slice(0, 8).map(c => (
            <CommitRow key={c.id} c={c} ahead={d.ahead} />
          ))}
        </Section>
      </div>
    </Page>
  );
}

export function Texts({ d, name }: { d: Work; name: string }) {
  const c = d.collections.find(c => c.name === name)!;
  return (
    <Page>
      <h1>
        {c.name} <Why of={`collection ${c.name}`} />
      </h1>
      {c.about && <p className="lead">{c.about}</p>}
      <List d={d} at={c.address} />
    </Page>
  );
}

export const Tickets = ({ d }: { d: Work }) => (
  <Page>
    <h1>
      Tickets <Why of="tickets" />
    </h1>
    <List d={d} at="/tickets" />
  </Page>
);

export function TicketPage({ d, id }: { d: Work; id: string }) {
  const world = useWorld(),
    t = d.tickets.find(t => t.id === id);
  if (!t) return <Page className="dim">There is no such ticket.</Page>;
  const docs = (list: Ticket['docs']) =>
      list.map(x => (
        <Row
          key={x.path}
          to={srcURL(world, x.path)}
          title={x.title}
          about={x.about}
          side={x.words > 0 && plural(x.words, 'word')}
        />
      )),
    tasks = [...undone(t), ...t.tasks.filter(x => x.done)];
  return (
    <Page>
      <p className="eyebrow">
        {t.id} · {t.status}
      </p>
      <h1>{t.title}</h1>
      {t.about && (
        <p className="lead">
          <Line text={t.about} />
        </p>
      )}
      <Section title="Documents">{docs(t.docs)}</Section>
      <div className="two">
        <Section
          title="Tasks"
          more={`${tasks.length - undone(t).length} of ${tasks.length} done`}
        >
          {tasks.length > 0 && (
            <ul className="todo">
              {tasks.map((x, i) => (
                <li key={i} className={x.done ? 'done' : undefined}>
                  <Line text={x.text} />
                </li>
              ))}
            </ul>
          )}
        </Section>
        <Section title="Diary">
          {newestFirst(t).map(s => (
            <StepRow key={s.path + s.line} s={s} />
          ))}
        </Section>
        <Section title="Results and sources">{docs(t.sources)}</Section>
        <Section title="Scripts">
          {t.scripts.map(x => (
            <Row
              key={x.path}
              to={rawURL(world, x.path)}
              title={lastPart(x.path)}
              about={x.about}
            />
          ))}
        </Section>
        <Section title="Files it is about">
          {Object.entries(t.related).map(([p, note]) => (
            <Row
              key={p}
              to={srcURL(world, p)}
              title={lastPart(p)}
              about={note}
            />
          ))}
        </Section>
      </div>
    </Page>
  );
}

export const Diary = ({ d }: { d: Work }) => (
  <Page>
    <h1>Diary</h1>
    <p className="lead">What was tried, what failed and what was decided.</p>
    {d.tickets.map(t => (
      <Section
        key={t.index}
        title={<Go to={ticketURL(t)}>{t.id}</Go>}
        more={t.title}
      >
        {newestFirst(t).map(s => (
          <StepRow key={s.path + s.line} s={s} />
        ))}
      </Section>
    ))}
  </Page>
);

export const Commits = ({ d }: { d: Work }) => (
  <Page>
    <h1>Commits</h1>
    {d.log.map(c => (
      <CommitRow key={c.id} c={c} ahead={d.ahead} />
    ))}
  </Page>
);
