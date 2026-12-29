// The pages about the work: the first page, collections of texts, tickets, diaries
// and commits.
import type {
  LogEntry,
  Step,
  Text,
  TextList,
  Ticket,
  Work,
} from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { Go } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { when } from '../text/dates.ts';
import { listURL, rawURL, srcURL } from '../text/world.ts';
import {
  Line,
  minutes,
  Page,
  plural,
  Row,
  Section,
  shorten,
} from './parts.tsx';

const ticketURL = (t: Ticket) => '/ticket/' + encodeURIComponent(t.id);
const undone = (t: Ticket) => t.tasks.filter(x => !x.done);

// ---- rows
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

// ---- the first page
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
export function Home({ d }: { d: Work }) {
  const world = useWorld(),
    { title, lead, guide } = world.config,
    home = d.collections.find(c => c.home),
    todo = d.tickets.flatMap(t => undone(t).map(x => ({ t, x }))),
    steps = d.tickets.flatMap(t => newestFirst(t).map(s => ({ t, s })));
  return (
    <Page>
      <header className="lead">
        <h1>{title}</h1>
        {lead && <p>{lead}</p>}
        {guide && (
          <p>
            <Go to={srcURL(world, guide)}>How to work with it</Go>
          </p>
        )}
      </header>
      {home && (
        <ol className="labs">
          {home.texts.map(t => (
            <Card key={t.path} t={t} of={home} />
          ))}
        </ol>
      )}
      <div className="two">
        {d.collections
          .filter(c => c.about && !c.home)
          .map(c => (
            <Section
              key={c.name}
              title={c.name}
              more={<Go to={listURL(c)}>all</Go>}
            >
              {c.texts.map(t => (
                <TextRow key={t.path} t={t} />
              ))}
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
        <Section
          title="Newest diary entries"
          more={<Go to="/diary">all</Go>}
        >
          {steps.slice(0, 6).map(({ t, s }) => (
            <StepRow key={s.path + s.line} s={s} ticket={t} />
          ))}
        </Section>
        <Section title="Tickets">
          {d.tickets.map(t => (
            <TicketRow key={t.id} t={t} />
          ))}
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
      <h1>{c.name}</h1>
      {c.about && <p className="lead">{c.about}</p>}
      {c.texts.map(t => (
        <TextRow key={t.path} t={t} />
      ))}
    </Page>
  );
}

export const Tickets = ({ d }: { d: Work }) => (
  <Page>
    <h1>Tickets</h1>
    {d.tickets.map(t => (
      <TicketRow key={t.id} t={t} />
    ))}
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
        key={t.id}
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
