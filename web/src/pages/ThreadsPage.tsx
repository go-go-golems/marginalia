// All comments, or all notes to oneself, in groups.
import type { Thread } from '../api/types.ts';
import { begin } from '../comments/actions.ts';
import { NewThread } from '../comments/Composer.tsx';
import { COMMENTS, isNote, NOTES } from '../comments/thread.ts';
import { ThreadView } from '../comments/ThreadView.tsx';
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
