// The studio as a whole: what happens now, all works, and what is planned.
import type { Studio, Task, WorkCard, WorkState } from '../api/types.ts';
import { useState } from 'react';
import { Line, Page, plural, Row, Section, shorten } from '../pages/parts.tsx';
import { Go } from '../shell/Html.tsx';
import {
  ago,
  isQuiet,
  None,
  Pages,
  Shot,
  State,
  STATES,
  Thumb,
  useNow,
} from './parts.tsx';
import { roundName, roundURL, viewName, workURL } from './shots.ts';

const isWork = (w: WorkCard) => w.state !== 'director';
const newest = (a: WorkCard, b: WorkCard) => b.sign - a.sign;

function Card({ w, now }: { w: WorkCard; now: number }) {
  const words = w.state === 'works' ? w.words : w.verdict || w.words;
  return (
    <Go to={workURL(w.id)} className="card">
      <span className="shot">{w.last && <Shot p={w.last} />}</span>
      <b>
        {w.title} <small>{w.id}</small>
      </b>
      <span className="about">
        <State is={w.state} /> {w.who}
        {w.n > 0 && ` · round ${w.n}`}
        {w.open > 0 && ` · ${plural(w.open, 'comment')}`}
      </span>
      <span className={'about' + (quiet(w, now) ? ' wait' : '')}>
        {quiet(w, now) ? 'Last picture ' : ''}
        {ago(w.sign, now)}
      </span>
      {words && (
        <span className="words">
          <Line text={shorten(words, 180)} inLink />
        </span>
      )}
    </Go>
  );
}
const quiet = (w: WorkCard, now: number) =>
  w.state === 'works' && isQuiet(w.sign, now);
const Cards = ({ list, now }: { list: WorkCard[]; now: number }) => (
  <div className="cards">
    {list.map(w => (
      <Card key={w.id} w={w} now={now} />
    ))}
  </div>
);

export function NowPage({ d }: { d: Studio }) {
  const now = useNow(),
    of = (s: WorkState) => d.works.filter(w => w.state === s).sort(newest),
    busy = of('works'),
    waiting = of('waits');
  return (
    <Page className="studio">
      <Pages now="/studio" />
      {!d.works.length && <None there={d.there} />}
      {d.there && !busy.length && (
        <p className="lead">
          Nobody is at work. The last change was {ago(d.changed, now)}.
        </p>
      )}
      <Section title="At work">
        {!!busy.length && <Cards list={busy} now={now} />}
      </Section>
      <Section title="Waiting for the art director">
        {!!waiting.length && <Cards list={waiting} now={now} />}
      </Section>
      <Section title="The newest rounds">
        {d.latest.map(r => (
          <article className="latest" key={r.work + r.key}>
            <Go to={roundURL(r.work, r)}>
              <b>{r.title}</b>{' '}
              <small>
                {roundName(r)} · {ago(r.at, now)}
              </small>
            </Go>
            {(r.verdict || r.note || r.said) && (
              <p>
                <Line text={shorten(r.verdict || r.note || r.said, 260)} />
              </p>
            )}
            <div className="thumbs">
              {r.pictures.map(p => (
                <Thumb key={p.file} work={r.work} p={p}>
                  {viewName(p)}
                </Thumb>
              ))}
              {r.more > 0 && (
                <Go to={roundURL(r.work, r)} className="more">
                  {r.more} more
                </Go>
              )}
            </div>
          </article>
        ))}
      </Section>
      <Section title="What has happened">
        {d.events.slice(0, 20).map((e, i) => (
          <p className="event" key={i}>
            <small>{ago(e.at, now)}</small> <Line text={e.text} />
          </p>
        ))}
      </Section>
    </Page>
  );
}

const FILTERS: WorkState[] = ['works', 'waits', 'taken', 'aside'];
export function WorksPage({ d }: { d: Studio }) {
  const now = useNow(),
    [only, setOnly] = useState<WorkState | null>(null),
    all = d.works.filter(isWork).sort(newest),
    director = d.works.find(w => !isWork(w)),
    count = (s: WorkState) => all.filter(w => w.state === s).length;
  return (
    <Page className="studio">
      <Pages now="/studio/works" />
      {all.length ? (
        <span
          className="switch"
          role="group"
          aria-label="Show the works that are"
        >
          <button
            type="button"
            aria-pressed={!only}
            onClick={() => setOnly(null)}
          >
            All {all.length}
          </button>
          {FILTERS.filter(count).map(s => (
            <button
              type="button"
              key={s}
              aria-pressed={only === s}
              onClick={() => setOnly(s)}
            >
              {STATES[s]} {count(s)}
            </button>
          ))}
        </span>
      ) : (
        <None there={d.there} />
      )}
      <Cards list={all.filter(w => !only || w.state === only)} now={now} />
      {director && director.pictures > 0 && (
        <Section title="By the art director">
          <Row
            to={workURL(director.id)}
            title={plural(director.pictures, 'picture')}
            side={ago(director.sign, now)}
            about={director.words || director.verdict}
          />
        </Section>
      )}
    </Page>
  );
}

const DONE = /^(done|dropped)$/;
const TaskLine = ({ t }: { t: Task }) => (
  <li className={t.state}>
    <b>{t.title}</b> <small>{t.state}</small>{' '}
    {t.work && <Go to={workURL(t.work)}>{t.work}</Go>}
    {(t.text || t.why) && (
      <div className="dim">
        <Line text={shorten(t.text || t.why, 400)} />
      </div>
    )}
  </li>
);
export function PlanPage({ d }: { d: Studio }) {
  const tasks = (project: string) => {
      const some = d.tasks.filter(t => t.project === project);
      return [
        ...some.filter(t => !DONE.test(t.state)),
        ...some.filter(t => DONE.test(t.state)),
      ];
    },
    known = new Set(d.projects.map(p => p.id)),
    others = d.tasks.filter(t => !known.has(t.project));
  return (
    <Page className="studio">
      <Pages now="/studio/plan" />
      {!d.works.length && <None there={d.there} />}
      {d.projects.map(p => (
        <section key={p.id}>
          <h2>
            {p.title} <small>{p.state}</small>
          </h2>
          {p.why && (
            <p className="dim">
              <Line text={p.why} />
            </p>
          )}
          <ul className="todo">
            {tasks(p.id).map(t => (
              <TaskLine key={t.id} t={t} />
            ))}
          </ul>
        </section>
      ))}
      <Section title="Other tasks">
        {!!others.length && (
          <ul className="todo">
            {others.map(t => (
              <TaskLine key={t.id} t={t} />
            ))}
          </ul>
        )}
      </Section>
      <Section title="Chapters">
        {d.chapters.map(c => (
          <div className="row" key={c.id}>
            <b>{c.name}</b>
            <span>
              {c.sentence} {c.state && <small>{c.state}</small>}
            </span>
          </div>
        ))}
      </Section>
      <Section title="Artists" more="whom the art director can ask">
        {d.personas.map(p => (
          <details className="persona" key={p.id}>
            <summary>
              <b>{p.name}</b> <small>{p.profession}</small>
            </summary>
            {p.text && <p>{p.text}</p>}
            {p.looks && <p>Looks for: {p.looks}</p>}
            {p.hates && <p>Does not like: {p.hates}</p>}
            {p.model && <p className="dim">{p.model}</p>}
          </details>
        ))}
      </Section>
    </Page>
  );
}
