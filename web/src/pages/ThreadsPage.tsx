// All comments, or all notes to oneself, in groups.
import { shallowEqual } from 'react-redux';
import type { Thread } from '../api/types.ts';
import { begin } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { COMMENTS, draftPlace, isNote, NOTES } from '../comments/thread.ts';
import { ThreadView } from '../comments/ThreadView.tsx';
import { Go } from '../shell/Html.tsx';
import { aside } from '../state/drafts.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { Page } from './parts.tsx';

const KINDS = {
  comments: {
    title: 'Comments',
    groups: COMMENTS,
    begin: 'Ask a general question',
    save: 'Ask',
    none:
      'No comments yet. Select some words in a text or a file, and use the ' +
      'right mouse button. Or press a line number in a file, or the + beside a ' +
      'paragraph.',
  },
  notes: {
    title: 'My notes',
    groups: NOTES,
    begin: 'New note',
    save: 'Save note',
    none:
      'Nothing here yet. Use the right mouse button on a line, a paragraph or ' +
      'some selected words, and choose “Note to myself” or “Bookmark”. Notes ' +
      'stay on this computer, and the LLM is not shown them.',
  },
};
// What was put aside. Each one is also in its text, but that may be closed
function NotSent({ all }: { all: Thread[] }) {
  const world = useWorld(),
    some = useApp(s => aside(s.drafts), shallowEqual);
  if (!some.length) return null;
  return (
    <>
      <h2>Not sent yet</h2>
      {some.map(d => {
        const at = draftPlace(world, d, all);
        return (
          <NewThread
            key={d.key}
            draftKey={d.key}
            name={d.kind === 'edit' ? 'Save' : 'Send'}
            on={'on' in d ? d.on : undefined}
            where={
              at &&
              (at.url ? (
                <Go to={at.url} className="where">
                  {at.name}
                </Go>
              ) : (
                <span className="where">{at.name}</span>
              ))
            }
          />
        );
      })}
    </>
  );
}

export function ThreadsPage({
  all,
  kind,
}: {
  all: Thread[];
  kind: keyof typeof KINDS;
}) {
  const send = useSend(),
    k = KINDS[kind],
    writing = useApp(s => !!s.drafts[kind]),
    some = all.filter(t => isNote(t) === (kind === 'notes'));
  return (
    <Page>
      <h1>{k.title}</h1>
      <button
        type="button"
        className="btn"
        onClick={() =>
          send(
            begin({
              key: kind,
              kind: kind === 'notes' ? 'note' : 'comment',
              on: null,
            }),
          )
        }
      >
        {k.begin}
      </button>
      <div className="list">
        {writing && <NewThread draftKey={kind} name={k.save} />}
        {kind === 'comments' && <NotSent all={some} />}
        {k.groups.flatMap(g => {
          const these = some.filter(g.has);
          return these.length
            ? [
                <h2 key={g.title}>{g.title}</h2>,
                ...these.map(t => <ThreadView key={t.id} t={t} where />),
              ]
            : [];
        })}
        {!some.length && <p className="dim">{k.none}</p>}
      </div>
    </Page>
  );
}
