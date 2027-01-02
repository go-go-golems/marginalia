// The field for one draft. Its text is in the store, so it survives a reload, a
// failed save, and that the text around it is drawn again.
import { type FormEvent, type KeyboardEvent, useRef, useState } from 'react';
import { why } from '../api/client.ts';
import { type Draft, drafts, type Thing } from '../state/drafts.ts';
import { useServer } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { save } from './actions.ts';
import { mentionsLLM } from './thread.ts';
import { useWords } from './words.ts';

export function Composer({
  draftKey,
  name,
  on = null,
}: {
  draftKey: string;
  name: string; // what the button says
  on?: Thing | null; // with its lines as they are now
}) {
  const send = useSend(),
    draft = useApp(s => s.drafts[draftKey]),
    me = useServer().me,
    [who, setWho] = useState(''),
    [busy, setBusy] = useState(false),
    [error, setError] = useState('');
  if (!draft) return null;
  const note = draft.kind === 'note' || (draft.kind === 'edit' && draft.note),
    mentioned = mentionsLLM(draft.text);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (busy || !draft.text.trim()) return;
    setBusy(true);
    try {
      await send(save(draft, on, who.trim()));
    } catch (x) {
      setError(why(x) + ' Your text is kept.');
      setBusy(false);
    }
  };
  const keys = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key !== 'Enter' || !(e.ctrlKey || e.metaKey)) return;
    e.preventDefault();
    e.currentTarget.form!.requestSubmit();
  };
  return (
    <form className="write" onSubmit={submit}>
      <textarea
        className="field"
        data-draft={draftKey}
        aria-label={name}
        placeholder={
          note ? 'A note to yourself' : 'Ask a question or leave a comment'
        }
        value={draft.text}
        onChange={e =>
          send(drafts.typed({ key: draftKey, text: e.target.value }))
        }
        onKeyDown={keys}
      />
      <div className="act">
        {!note && me && !me.name && (
          <input
            className="field name"
            aria-label="Your name"
            placeholder="Your name"
            maxLength={40}
            value={who}
            onChange={e => setWho(e.target.value)}
          />
        )}
        <button className="btn primary" disabled={busy}>
          {name}
        </button>
        <button
          type="button"
          className="btn"
          onClick={() => send(drafts.ended(draftKey))}
        >
          Cancel
        </button>
        {!note && <AskLLM draft={draft} mentioned={mentioned} />}
        <span className="dim">Ctrl+Enter sends</span>
        <span className="wait" role="alert">
          {error}
        </span>
      </div>
    </form>
  );
}

// Without the tick, only people are asked. @llm in the text also asks.
function AskLLM({ draft, mentioned }: { draft: Draft; mentioned: boolean }) {
  const send = useSend();
  return (
    <label
      className="ask"
      title="Without it, only people are asked. @llm also asks"
    >
      <input
        type="checkbox"
        disabled={mentioned}
        checked={mentioned || draft.ask}
        onChange={e =>
          send(drafts.asked({ key: draft.key, ask: e.target.checked }))
        }
      />
      Ask LLM
    </label>
  );
}

const LONGEST = 600; // characters of the words that a comment is on
export const OnWords = ({ words }: { words: string }) => (
  <div className="was">
    <b>On these words:</b>
    {words.length > LONGEST ? words.slice(0, LONGEST) + ' …' : words}
  </div>
);
// a new comment or note, with the words that it is on
export function NewThread(props: {
  draftKey: string;
  name: string;
  on?: Thing | null;
}) {
  const root = useRef<HTMLElement>(null);
  // the selection is gone as soon as the field has the keyboard
  useWords(root, props.on ?? {}, 'near');
  return (
    <section className="thread fresh" ref={root}>
      {props.on?.sel && <OnWords words={props.on.sel} />}
      <Composer {...props} />
    </section>
  );
}
