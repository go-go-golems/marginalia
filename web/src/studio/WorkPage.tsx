// One work: a picture large, the same view of the other rounds below it, and what was
// said about it. All other rounds are a line each.
import { type MouseEvent, type ReactNode, useEffect, useState } from 'react';
import type { Picture, Round, StudioWork, Thread } from '../api/types.ts';
import { beginOn, bookmark } from '../comments/actions.ts';
import { wordsIn } from '../comments/words.ts';
import { NewThread, useAside } from '../comments/Composer.tsx';
import { threadURL } from '../comments/thread.ts';
import { ThreadView } from '../comments/ThreadView.tsx';
import { open } from '../navigation/open.ts';
import { Page, plural, Row, Section, shorten } from '../pages/parts.tsx';
import { Stage } from '../picture/Stage.tsx';
import { Go, Rich } from '../shell/Html.tsx';
import { copy, showMenu } from '../shell/overlay.ts';
import type { Thing } from '../state/drafts.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { when } from '../text/dates.ts';
import { ago, isQuiet, State, STATES, Thumb, useNow } from './parts.tsx';
import {
  fileOf,
  lookAt,
  paperURL,
  pick,
  pictureURL,
  roundName,
  roundURL,
  type Shown,
  src,
  targetOf,
  threadsOn,
  type View,
  viewName,
  viewsOf,
  workURL,
  writtenOn,
} from './shots.ts';

const at = (ms: number) => when(ms / 1000);
const openOn = (all: Thread[]) =>
  all.filter(t => !t.resolved && t.kind === 'comment').length;
const comments = (n: number) => n > 0 && plural(n, 'comment');

export function WorkPage({ w, focused }: { w: StudioWork; focused: boolean }) {
  const send = useSend(),
    look = useApp(s => s.looks[w.id]),
    begun = targetOf(
      useApp(s => writtenOn(Object.values(s.drafts), w)) ?? null,
    ),
    shown = pick(
      w.rounds,
      look ??
        lookAt(w.rounds, {
          [begun.kind === 'picture' ? 'file' : 'round']: begun.name,
        }) ??
        undefined,
    ),
    views = viewsOf(w.rounds),
    view =
      shown?.picture && views.find(v => v.name === viewName(shown.picture!));
  return (
    <Page className="wide studio work">
      <About w={w} />
      {views.length > 1 && (
        <nav className="views" aria-label="What the pictures show">
          {views.map(v => {
            const here = v.shots.findLast(s => s.round === shown?.round);
            return (
              <a
                data-in=""
                key={v.name}
                href={pictureURL(w.id, (here ?? v.shots.at(-1)!).picture)}
                aria-current={v === view || undefined}
                title={plural(v.shots.length, 'picture')}
              >
                {v.name}
              </a>
            );
          })}
        </nav>
      )}
      {shown?.picture && view && (
        <OneView
          key={view.name}
          w={w}
          view={view}
          round={shown.round}
          picture={shown.picture}
          focused={focused}
        />
      )}
      {shown && <TheRound w={w} {...shown} />}
      <Section title="All rounds">
        {w.rounds.toReversed().map(r => (
          <RoundRow key={r.key} w={w} r={r} />
        ))}
      </Section>
      <Section title="What was decided">
        {w.decisions.toReversed().map(d => (
          <Say key={d.at} by={`${STATES[d.what]}, ${at(d.at)}`} text={d.text} />
        ))}
      </Section>
      <Section title="The task">
        {w.tasks.map(t => (
          <div key={t.id}>
            <b>{t.title}</b> <small>{t.state}</small>
            {t.text && <Words text={t.text} />}
            {t.why && <Words text={t.why} />}
          </div>
        ))}
        {w.why && <Say by="Why this artist" text={w.why} />}
      </Section>
      <Section title="About all of this work">
        <On
          on={{ url: workURL(w.id) }}
          threads={threadsOn(w.threads, 'work', '')}
        />
        <button
          type="button"
          className="btn"
          onClick={() =>
            send(beginOn('about:' + workURL(w.id), { url: workURL(w.id) }))
          }
        >
          Comment on all of this work
        </button>
      </Section>
    </Page>
  );
}

function About({ w }: { w: StudioWork }) {
  const now = useNow();
  return (
    <>
      <p className="about">
        <State is={w.state} />{' '}
        {[
          w.who,
          [w.model, w.thinking].filter(Boolean).join(', '),
          w.place?.name,
          w.seconds > 0 && plural(Math.round(w.seconds / 60), 'minute'),
          w.steps > 0 && plural(w.steps, 'step'),
        ]
          .filter(Boolean)
          .join(' · ')}
        {w.state === 'works' && (
          <span className={isQuiet(w.sign, now) ? 'wait' : ''}>
            {' '}
            · last picture {ago(w.sign, now)}
          </span>
        )}
      </p>
      {w.papers.length > 0 && (
        <p className="about">
          Papers:{' '}
          {w.papers.map(p => {
            const n = openOn(threadsOn(w.threads, 'paper', p.id));
            return (
              <Go key={p.id} to={paperURL(w.id, p.id)} className="paper">
                {p.title}
                {n > 0 && <small> {comments(n)}</small>}
              </Go>
            );
          })}
        </p>
      )}
    </>
  );
}

// A picture, and the same view in all rounds.
function OneView({
  w,
  view,
  round,
  picture,
  focused,
}: {
  w: StudioWork;
  view: View;
  round: Round;
  picture: Picture;
  focused: boolean;
}) {
  const [with_, compareWith] = useState(''),
    i = view.shots.findIndex(s => s.picture === picture),
    against = view.shots.find(
      s => s.picture !== picture && fileOf(s.picture) === with_,
    ),
    shot = (s: { round: Round; picture: Picture }) => ({
      src: src(s.picture),
      alt: roundName(s.round),
      w: s.picture.w || undefined,
      h: s.picture.h || undefined,
    }),
    of = (p: Picture) => threadsOn(w.threads, 'picture', fileOf(p)),
    // what was said about this view, and is still open
    before = view.shots.flatMap(s =>
      s.picture === picture ? [] : of(s.picture).filter(t => !t.resolved),
    ),
    others = view.shots.filter(s => s.picture !== picture);
  useArrows(
    focused,
    (step, other) => {
      const all = other ? round.pictures : view.shots.map(s => s.picture);
      return all[all.indexOf(picture) + step];
    },
    w.id,
  );
  return (
    <>
      <Stage
        key={picture.file}
        shot={shot({ round, picture })}
        before={against ? shot(against) : null}
        threads={of(picture)}
        others={before}
        on={{ url: pictureURL(w.id, picture) }}
      >
        <b>
          {view.name}
          {view.name !== round.key && ', ' + roundName(round).toLowerCase()}
        </b>
        <small>{at(picture.at)}</small>
        {others.length > 0 && (
          <select
            className="btn"
            aria-label="Compare with another round"
            value={against ? with_ : ''}
            onChange={e => compareWith(e.target.value)}
          >
            <option value="">Compare with …</option>
            {others.toReversed().map(s => (
              <option key={s.picture.file} value={fileOf(s.picture)}>
                {roundName(s.round)}
              </option>
            ))}
          </select>
        )}
        {others.length > 0 && (
          <div className="strip" aria-label="This view in all rounds">
            {view.shots.map((s, k) => (
              <Thumb
                key={s.picture.file}
                work={w.id}
                p={s.picture}
                now={k === i}
              >
                {s.round.n ?? '–'}
                {of(s.picture).length > 0 && <i title="commented"> ●</i>}
              </Thumb>
            ))}
          </div>
        )}
      </Stage>
      <Section title="Said about this view in other rounds">
        {before.map(t => {
          const s = view.shots.find(
            s => fileOf(s.picture) === targetOf(t.url).name,
          );
          return <ThreadRow key={t.id} t={t} side={s && roundName(s.round)} />;
        })}
      </Section>
    </>
  );
}
function ThreadRow({ t, side }: { t: Thread; side: ReactNode }) {
  const world = useWorld();
  return (
    <Row
      to={threadURL(world, t)}
      title={shorten(t.messages[0]!.text, 140)}
      side={side}
    />
  );
}

// The arrow keys go through the rounds, and with Shift through the pictures of this one.
function useArrows(
  focused: boolean,
  next: (step: number, other: boolean) => Picture | undefined,
  work: string,
) {
  const send = useSend();
  useEffect(() => {
    if (!focused) return;
    const press = (e: KeyboardEvent) => {
      const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
      if (!step || e.ctrlKey || e.altKey || e.metaKey) return;
      if (
        (e.target as Element).closest?.(
          'input, textarea, select, audio, [role=tab], [role=menu]',
        )
      )
        return;
      const p = next(step, e.shiftKey);
      if (!p) return;
      e.preventDefault();
      send(open(pictureURL(work, p)));
    };
    document.addEventListener('keydown', press);
    return () => document.removeEventListener('keydown', press);
  });
}

const Words = ({ text }: { text: string }) => (
  <Rich className="words" text={text} ctx={{ world: useWorld() }} />
);
const Say = ({ by, text }: { by: string; text: string }) =>
  text ? (
    <div className="say">
      <small>{by}</small>
      <Words text={text} />
    </div>
  ) : null;

// what is written on something without lines, and what is being written
function On({ on, threads }: { on: Thing; threads: Thread[] }) {
  const key = 'about:' + on.url,
    draft = useApp(s => s.drafts[key]),
    later = useAside(key);
  return (
    <div className="list">
      {draft && (
        <NewThread
          draftKey={key}
          on={'on' in draft ? draft.on : on}
          name={draft.kind === 'note' ? 'Save note' : 'Comment'}
        />
      )}
      {later.map(d => (
        <NewThread
          key={d.key}
          draftKey={d.key}
          on={'on' in d ? d.on : on}
          name="Comment"
        />
      ))}
      {threads.map(t => (
        <ThreadView key={t.id} t={t} />
      ))}
    </div>
  );
}

// The chosen round: the words of both, and all of its pictures.
function TheRound({ w, round: r, picture }: { w: StudioWork } & Shown) {
  const send = useSend(),
    url = roundURL(w.id, r),
    key = 'about:' + url,
    // these rounds have the pictures that the art director has taken
    artist = w.state === 'director' ? 'The art director' : 'The artist';
  const menu = (e: MouseEvent<HTMLElement>) => {
    const s = getSelection(),
      range = s?.rangeCount && !s.isCollapsed ? s.getRangeAt(0) : null,
      words =
        range && e.currentTarget.contains(range.commonAncestorContainer)
          ? wordsIn(e.currentTarget.closest('.round')!, {}, range)
          : null;
    if (e.shiftKey || !words) return; // the browser's own
    e.preventDefault();
    const on = { url, ...words.saved },
      sel = words.all;
    showMenu({
      by: { x: e.clientX, y: e.clientY },
      items: [
        {
          text: `Comment on “${shorten(sel, 32)}”`,
          act: () => send(beginOn(key, on)),
        },
        { text: 'Note to myself', act: () => send(beginOn(key, on, true)) },
        { text: 'Bookmark', act: () => send(bookmark(on)) },
        { text: 'Copy', act: () => void copy(sel) },
      ],
    });
  };
  return (
    <section className="round">
      <h2>
        {roundName(r)} <small>{at(r.at)}</small>
        <button
          type="button"
          className="btn"
          onClick={() => send(beginOn(key, { url }))}
        >
          Comment on this round
        </button>
      </h2>
      <div className="said-both" onContextMenu={menu}>
        <Say by={artist} text={r.note} />
        <Say by={artist + ', about what comes next'} text={r.next} />
        <Say by="The art director" text={r.said} />
        <Say by="The art director’s judgement" text={r.verdict} />
        <Say by="What follows from it" text={r.follows} />
        {r.about && (
          <p className="about">
            About <Go to={workURL(r.about)}>{r.about}</Go>
          </p>
        )}
      </div>
      <On on={{ url }} threads={threadsOn(w.threads, 'round', r.key)} />
      {r.sounds.map(s => (
        <figure className="sound" key={s.file}>
          <figcaption>{s.label}</figcaption>
          <audio controls preload="none" src={src(s)} />
        </figure>
      ))}
      {r.pictures.length > 1 && (
        <div className="thumbs">
          {r.pictures.map(p => (
            <Thumb key={p.file} work={w.id} p={p} now={p === picture}>
              {viewName(p)}
            </Thumb>
          ))}
        </div>
      )}
    </section>
  );
}

function RoundRow({ w, r }: { w: StudioWork; r: Round }) {
  const files = new Set(r.pictures.map(fileOf)),
    n = openOn(
      w.threads.filter(t => {
        const x = targetOf(t.url);
        return x.kind === 'round'
          ? x.name === r.key
          : x.kind === 'picture' && files.has(x.name);
      }),
    );
  return (
    <Row
      to={roundURL(w.id, r)}
      title={roundName(r)}
      side={[comments(n), plural(r.pictures.length, 'picture'), at(r.at)]
        .filter(Boolean)
        .join(' · ')}
      about={r.verdict || r.note || r.said}
    />
  );
}
