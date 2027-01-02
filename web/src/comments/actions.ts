// Everything that a person can do with comments and notes.
import { flushSync } from 'react-dom';
import { nanoid } from '@reduxjs/toolkit';
import {
  api,
  failedOf,
  type NewThread,
  type OnThread,
  why,
} from '../api/client.ts';
import type { Message, Thread } from '../api/types.ts';
import { viewAround } from '../navigation/arrive.ts';
import { open } from '../navigation/open.ts';
import { toast } from '../shell/overlay.ts';
import {
  type Beginning,
  type Draft,
  drafts,
  LATER,
  type Thing,
} from '../state/drafts.ts';
import { prefs } from '../state/prefs.ts';
import type { Thunk } from '../state/store.ts';
import { asksNext, isNote } from './thread.ts';

const field = (key: string, within: ParentNode = document) =>
  within.querySelector<HTMLElement>(`[data-draft="${CSS.escape(key)}"]`);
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

const { start, act, me, sendAll: all } = api.endpoints;
// A draft as the server gets it. on: what it is about, with its lines as they are now
function itemOf(d: Draft, on: Thing | null): NewThread | OnThread {
  const text = d.text.trim(),
    { ask } = d;
  switch (d.kind) {
    case 'comment':
      return { ...on, text, ask };
    case 'note':
      return { ...on, text, ask, kind: 'note' };
    case 'reply':
      return { thread: d.thread, act: 'message', text, ask };
    case 'edit':
      return { thread: d.thread, act: 'edit', id: d.message, text, ask };
  }
}
// Save a draft. It throws if that fails, and the draft stays.
export const save =
  (d: Draft, on: Thing | null, name = ''): Thunk<Promise<void>> =>
  async send => {
    if (name) await send(me.initiate({ name })).unwrap();
    const x = itemOf(d, on);
    if ('thread' in x) await send(act.initiate(x)).unwrap();
    else await send(start.initiate(x)).unwrap();
    send(drafts.ended(d.key));
  };
// Put it aside: it is finished, and is sent together with others
export const putAside =
  (d: Draft, on: Thing | null, name = ''): Thunk<Promise<void>> =>
  async send => {
    if (name) await send(me.initiate({ name })).unwrap();
    send(
      drafts.later({ key: d.key, as: LATER + nanoid(), on, when: Date.now() }),
    );
  };
// and write it again. near: what was pressed. The same draft can be in two views
export const writeAgain =
  (d: Draft, near: Element): Thunk =>
  send => {
    const view = viewAround(near) ?? document;
    flushSync(() => send(drafts.again(d.key)));
    field(d.key, view)?.focus({ preventScroll: true });
  };
export const giveUp =
  (d: Draft): Thunk =>
  send => {
    send(drafts.ended(d.key));
    if (d.text.trim())
      toast('Discarded.', { name: 'Undo', run: () => send(drafts.put(d)) });
  };
export const MOST = 100; // in one request, as in pkg/server/write.go
// What was put aside, in one request: whoever waits for comments gets all of it at once. If
// one cannot be saved, none is, and that one is open again. some: at most MOST
export const sendAside =
  (some: Draft[]): Thunk<Promise<void>> =>
  async (send, state) => {
    const items = some.map(d => ({
      ...itemOf(d, 'on' in d ? d.on : null),
      once: d.once,
    }));
    try {
      await send(all.initiate(items)).unwrap();
      // one that was changed meanwhile has words that are not sent
      for (const d of some)
        if (state().drafts[d.key] === d) send(drafts.ended(d.key));
      toast(some.length === 1 ? 'Sent.' : `${some.length} comments are sent.`);
    } catch (x) {
      for (const { item, why } of failedOf(x)) {
        const d = some[item];
        if (d) send(drafts.refused({ key: d.key, why }));
      }
      toast(why(x), { name: 'Show', run: () => send(open('/comments')) });
    }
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
