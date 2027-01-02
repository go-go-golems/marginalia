// One comment with its answers, or a note to oneself.
import { type MouseEvent, useEffect, useRef, useState } from 'react';
import type { Message, Thread } from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { viewAround } from '../navigation/arrive.ts';
import { Go, Rich } from '../shell/Html.tsx';
import { prefs } from '../state/prefs.ts';
import { saw } from '../state/seen.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { when } from '../text/dates.ts';
import {
  edit,
  editKey,
  remove,
  reply,
  replyKey,
  resolve,
  takeBack,
} from './actions.ts';
import { Composer, OnWords } from './Composer.tsx';
import {
  answerId,
  authorOf,
  canMend,
  isAmong,
  isLLM,
  isNote,
  threadURL,
} from './thread.ts';
import { useWords } from './words.ts';

// where: say which file it is on, for a list of threads
export function ThreadView({ t, where }: { t: Thread; where?: boolean }) {
  const draft = useApp(s =>
      s.drafts[replyKey(t)]
        ? 'reply'
        : t.messages.find(m => s.drafts[editKey(t, m)])?.id,
    ),
    chosen = useApp(s => s.prefs.threads[t.id]),
    open = draft !== undefined || (chosen ?? !t.resolved),
    edited = t.messages.find(m => m.id === draft),
    state = isNote(t)
      ? ' mine'
      : (t.waiting ? ' waiting' : '') + (t.resolved ? ' done' : ''),
    root = useRef<HTMLDetailsElement>(null),
    [near, setNear] = useState(false);
  useWords(
    root,
    { line: t.at, end: t.to, sel: t.sel, nth: t.nth },
    // what is settled is not marked everywhere
    near ? 'near' : t.resolved ? null : isNote(t) ? 'noted' : 'said',
  );
  return (
    <details
      className={'thread' + state}
      data-id={t.id}
      open={open}
      ref={root}
      onPointerEnter={() => setNear(true)}
      onPointerLeave={() => setNear(false)}
    >
      <Head t={t} open={open} />
      <div className="said">
        <About t={t} where={where} />
        {t.messages.map(m => (
          <MessageView key={m.id} t={t} m={m} />
        ))}
        {isNote(t) ? <NoteActions t={t} /> : <Actions t={t} />}
      </div>
      {draft === 'reply' && <Composer draftKey={replyKey(t)} name="Reply" />}
      {edited && (
        <Composer
          draftKey={editKey(t, edited)}
          name={isNote(t) ? 'Save note' : 'Save'}
        />
      )}
    </details>
  );
}

// the line that stays when a thread is folded
function Head({ t, open }: { t: Thread; open: boolean }) {
  const send = useSend(),
    fresh = useApp(s =>
      t.messages.some(m => isLLM(m) && !s.seen[answerId(t, m)]),
    ),
    first = t.messages[0]!.text,
    n = t.messages.length;
  // with Shift, the others in this view follow
  const fold = (e: MouseEvent) => {
    e.preventDefault();
    const all = e.shiftKey
      ? [
          ...viewAround(e.currentTarget)!.querySelectorAll<HTMLElement>(
            'details.thread',
          ),
        ].map(x => x.dataset.id!)
      : [t.id];
    send(prefs.foldThreads(Object.fromEntries(all.map(id => [id, !open]))));
  };
  return (
    <summary
      title="Fold or unfold. With Shift: all on this page"
      onClick={fold}
    >
      <span className="kind">
        {isNote(t)
          ? first
            ? 'Note'
            : 'Bookmark'
          : t.resolved
            ? 'Resolved'
            : 'Comment'}
      </span>
      <span className="first">{first.slice(0, 200)}</span>
      <span className="n">
        {fresh && <b className="wait">New </b>}
        {t.waiting && <b className="wait">Waiting </b>}
        {!isNote(t) && `${n} ${n === 1 ? 'message' : 'messages'}`}
      </span>
    </summary>
  );
}

// what the thread is on
function About({ t, where }: { t: Thread; where?: boolean }) {
  const w = useWorld(),
    place = t.path
      ? lastPart(t.path) + (t.line ? ':' + t.line : '')
      : (t.title ?? t.url),
    changed = t.exact === false;
  return (
    <>
      {where && place && (
        <Go to={threadURL(w, t)} className="where">
          {place}
        </Go>
      )}
      {changed && !!t.line && (
        <div className="was">
          <b>These lines have changed since. They were:</b>
          {t.quote?.join('\n')}
        </div>
      )}
      {changed && !t.line && (
        <div className="was">
          <b>
            This picture has changed since.{t.cutout && ' This is how it was:'}
          </b>
        </div>
      )}
      {t.cutout && (changed || where) && (
        <img className="cutout" src={`/api/threads/${t.id}/area`} alt="" />
      )}
      {t.sel && <OnWords words={t.sel} />}
    </>
  );
}

function MessageView({ t, m }: { t: Thread; m: Message }) {
  const world = useWorld(),
    send = useSend(),
    fresh = useUnread(answerId(t, m), isLLM(m)),
    note = isNote(t);
  return (
    <div className={'msg ' + (note ? '' : m.author)} ref={fresh.ref}>
      <span className="who">
        <b className={!note && m.person ? 'person-' + m.colour : undefined}>
          {note ? (m.text ? 'Note to myself' : 'Bookmark') : authorOf(m)}
        </b>{' '}
        {when(m.ts)}
        {fresh.was && (
          <>
            {' '}
            <b className="wait">New</b>
          </>
        )}
        {!note && canMend(t, m) && (
          <span className="mend">
            <button className="edit" onClick={() => send(edit(t, m))}>
              Edit
            </button>
            <button className="back" onClick={() => send(takeBack(t, m))}>
              Take back
            </button>
          </span>
        )}
      </span>
      <Rich
        text={m.text}
        ctx={{
          world,
          path: t.path ?? '',
          meaning: t.meaning,
          own: t.own,
        }}
      />
    </div>
  );
}
// An answer is read once it has been on the screen, in a window that is shown. It
// is marked as new until the thread is drawn again from the beginning.
function useUnread(id: string, answer: boolean) {
  const send = useSend(),
    ref = useRef<HTMLDivElement>(null),
    seen = useApp(s => !!s.seen[id]),
    [was] = useState(answer && !seen);
  useEffect(() => {
    if (!answer || seen) return;
    const eye = new IntersectionObserver(es => {
      if (!document.hidden && es.some(e => e.isIntersecting)) send(saw([id]));
    });
    eye.observe(ref.current!);
    return () => eye.disconnect();
  }, [answer, id, seen, send]);
  return { ref, was };
}

function Actions({ t }: { t: Thread }) {
  const send = useSend();
  return (
    <div className="act">
      <span className={'stat ' + (t.waiting ? 'wait' : 'dim')}>
        {t.waiting ? 'Waiting for an answer' : isAmong(t) && 'LLM is not asked'}
      </span>
      <button className="btn" onClick={() => send(reply(t))}>
        Reply
      </button>
      <button className="btn" onClick={() => send(resolve(t))}>
        {t.resolved ? 'Reopen' : 'Resolve'}
      </button>
    </div>
  );
}
function NoteActions({ t }: { t: Thread }) {
  const send = useSend(),
    m = t.messages[0]!,
    [sure, setSure] = useState(!m.text); // a text is worth a second press
  return (
    <div className="act">
      <span className="stat" />
      <button className="btn" onClick={() => send(edit(t, m))}>
        {m.text ? 'Edit' : 'Add a note'}
      </button>
      <button
        className="btn"
        onClick={() => (sure ? send(remove(t)) : setSure(true))}
      >
        {sure && m.text ? 'Delete for good?' : 'Delete'}
      </button>
    </div>
  );
}
