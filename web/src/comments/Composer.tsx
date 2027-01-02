// The field for one draft. Its text is in the store, so it survives a reload, a
// failed save, and that the text around it is drawn again.
import {
  type FormEvent,
  type KeyboardEvent,
  type ReactNode,
  useRef,
  useState,
} from 'react';
import { shallowEqual } from 'react-redux';
import { why } from '../api/client.ts';
import { Rich } from '../shell/Html.tsx';
import { aside, type Draft, drafts, type Thing } from '../state/drafts.ts';
import { useServer, useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { giveUp, putAside, save, writeAgain } from './actions.ts';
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

  const finish = async (how: typeof save) => {
    if (busy || !draft.text.trim()) return;
    setBusy(true);
    try {
      await send(how(draft, on, who.trim()));
    } catch (x) {
      setError(why(x) + ' Your text is kept.');
      setBusy(false);
    }
  };
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void finish(save);
  };
  const keys = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key !== 'Enter' || !(e.ctrlKey || e.metaKey)) return;
    e.preventDefault();
    void finish(e.shiftKey && !note ? putAside : save);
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
        {!note && (
          <button
            type="button"
            className="btn"
            title="Keep it, and send it together with others. Ctrl+Shift+Enter"
            disabled={busy}
            onClick={() => void finish(putAside)}
          >
            Later
          </button>
        )}
        <button
          type="button"
          className="btn"
          onClick={() => send(giveUp(draft))}
        >
          {draft.later === undefined ? 'Cancel' : 'Discard'}
        </button>
        {!note && <AskLLM draft={draft} mentioned={mentioned} />}
        <span className="dim">Ctrl+Enter sends</span>
        <span className="wait" role="alert">
          {error || draft.problem}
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
// what is finished, and will be sent together with others
function Aside({ d, on }: { d: Draft; on: Thing | null }) {
  const send = useSend(),
    world = useWorld();
  return (
    <div className="aside">
      <div className="msg">
        <span className="who">
          <b>Not sent yet</b>
        </span>
        <Rich text={d.text} ctx={{ world, path: on?.path ?? '' }} />
      </div>
      <div className="act">
        <span className="stat dim">
          {!d.ask && !mentionsLLM(d.text) && 'LLM is not asked'}
        </span>
        <button
          type="button"
          className="btn"
          onClick={e => send(writeAgain(d, e.currentTarget))}
        >
          Edit
        </button>
        <button type="button" className="btn" onClick={() => send(giveUp(d))}>
          Discard
        </button>
      </div>
    </div>
  );
}
interface Writing {
  draftKey: string;
  name: string;
  on?: Thing | null;
}
// a draft, as it is now: a field, or what is finished
export function Written(props: Writing) {
  const d = useApp(s => s.drafts[props.draftKey]);
  return d?.later ? (
    <Aside d={d} on={props.on ?? null} />
  ) : (
    <Composer {...props} />
  );
}
// a new comment or note, with the words that it is on
export function NewThread({
  where,
  ...props
}: Writing & {
  where?: ReactNode; // for a list
}) {
  const root = useRef<HTMLElement>(null),
    [near, setNear] = useState(false),
    later = useApp(s => s.drafts[props.draftKey]?.later);
  // the selection is gone as soon as the field has the keyboard
  useWords(root, props.on ?? {}, later && !near ? 'said' : 'near');
  return (
    <section
      className={'thread fresh' + (later ? ' later' : '')}
      ref={root}
      onPointerEnter={() => setNear(true)}
      onPointerLeave={() => setNear(false)}
    >
      {where}
      {props.on?.sel && <OnWords words={props.on.sel} />}
      <Written {...props} />
    </section>
  );
}
// what was put aside in a view. home: the key that its drafts are begun with
export const useAside = (home: string) =>
  useApp(s => aside(s.drafts).filter(d => d.home === home), shallowEqual);
