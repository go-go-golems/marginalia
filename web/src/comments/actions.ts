// Everything that a person can do with comments and notes.
import { flushSync } from 'react-dom';
import { api, type NewThread, why } from '../api/client.ts';
import type { Message, Thread } from '../api/types.ts';
import { open } from '../navigation/open.ts';
import { toast } from '../shell/overlay.ts';
import {
  type Beginning,
  type Draft,
  drafts,
  type Thing,
} from '../state/drafts.ts';
import { prefs } from '../state/prefs.ts';
import type { Thunk } from '../state/store.ts';
import { asksNext, isNote } from './thread.ts';

const field = (key: string) =>
  document.querySelector<HTMLElement>(`[data-draft="${CSS.escape(key)}"]`);
// begin to write, or go on: the field is there and has the keyboard
export const begin =
  (d: Beginning): Thunk =>
  send => {
    flushSync(() => send(drafts.begun(d)));
    field(d.key)?.focus({ preventScroll: true });
  };
export const beginOn = (key: string, on: Thing, note = false) =>
  begin({ key, kind: note ? 'note' : 'comment', on });
export const replyKey = (t: Thread) => 'reply:' + t.id;
export const editKey = (t: Thread, m: Message) => `edit:${t.id}:${m.id}`;
export const reply = (t: Thread) =>
  begin({ key: replyKey(t), kind: 'reply', thread: t.id, ask: asksNext(t) });
export const edit = (t: Thread, m: Message) =>
  begin({
    key: editKey(t, m),
    kind: 'edit',
    thread: t.id,
    message: m.id,
    note: isNote(t),
    text: m.text,
    ask: m.ask,
  });

const { start, act, me } = api.endpoints;
// Save a draft. on: what it is about, with its lines as they are now. It throws if that fails, and the
// draft stays.
export const save =
  (d: Draft, on: Thing | null, name = ''): Thunk<Promise<void>> =>
  async send => {
    const text = d.text.trim(),
      { ask } = d;
    if (name) await send(me.initiate({ name })).unwrap();
    switch (d.kind) {
      case 'comment':
      case 'note':
        await send(
          start.initiate({
            ...on,
            text,
            ask,
            ...(d.kind === 'note' && { kind: 'note' }),
          }),
        ).unwrap();
        break;
      case 'reply':
        await send(
          act.initiate({ thread: d.thread, act: 'message', text, ask }),
        ).unwrap();
        break;
      case 'edit':
        await send(
          act.initiate({
            thread: d.thread,
            act: 'edit',
            id: d.message,
            text,
            ask,
          }),
        ).unwrap();
    }
    send(drafts.ended(d.key));
  };

const orSay = (p: Promise<unknown>, then?: () => void) =>
  p.then(then, x => toast(why(x)));
export const resolve =
  (t: Thread): Thunk =>
  send => {
    // a resolved one is folded, whatever was chosen before
    send(prefs.foldThreads({ [t.id]: t.resolved }));
    void orSay(
      send(
        act.initiate({ thread: t.id, act: 'resolve', value: !t.resolved }),
      ).unwrap(),
    );
  };
export const remove =
  (t: Thread): Thunk =>
  send =>
    void orSay(send(act.initiate({ thread: t.id, act: 'delete' })).unwrap());
export const takeBack =
  (t: Thread, m: Message, value = true): Thunk =>
  send =>
    void orSay(
      send(
        act.initiate({ thread: t.id, act: 'withdraw', id: m.id, value }),
      ).unwrap(),
      () =>
        value &&
        toast('Taken back.', {
          name: 'Undo',
          run: () => send(takeBack(t, m, false)),
        }),
    );
export const bookmark =
  (what: NewThread): Thunk =>
  send =>
    void orSay(send(start.initiate({ ...what, kind: 'note' })).unwrap(), () =>
      toast('Bookmarked.', {
        name: 'My notes',
        run: () => send(open('/notes')),
      }),
    );
