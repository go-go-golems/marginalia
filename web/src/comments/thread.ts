// What can be said about a thread without drawing it.
import type { Message, Thread } from '../api/types.ts';
import { srcURL, type World } from '../text/world.ts';

export const isLLM = (m: Message) => m.author === 'claude';
export const isNote = (t: Thread) => t.kind === 'note';
export const authorOf = (m: Message) =>
  isLLM(m) ? 'LLM' : m.mine ? 'You' : m.name || (m.person ? 'Guest' : 'Reader');
// the name of an answer in state/seen.ts
export const answerId = (t: Thread, m: Message) => `${t.id}:${m.id}`;

export const threadURL = (
  w: World,
  t: { id: string; path: string | null; url?: string | null; kind?: string },
) =>
  // in the studio we can go to the comment, any other page is only a bookmark
  (t.url?.startsWith('/studio/') ? t.url + '#t-' + t.id : t.url) ??
  (t.path ? srcURL(w, t.path) : t.kind === 'note' ? '/notes' : '/comments') +
    '#t-' +
    t.id;

const lastAnswer = (t: Thread) => t.messages.findLastIndex(isLLM);
// people have written since the LLM's last answer, and it is not asked
export const isAmong = (t: Thread) =>
  !t.waiting && !t.resolved && lastAnswer(t) < t.messages.length - 1;
// what nobody has answered yet can be changed or taken back by its author
export const canMend = (t: Thread, m: Message) =>
  !t.resolved &&
  !isLLM(m) &&
  (m.mine || !m.person) &&
  t.messages.indexOf(m) > lastAnswer(t);
// a reply goes on as the message before it: with the LLM, or among people
export const asksNext = (t: Thread) =>
  t.messages.findLast(m => !isLLM(m))?.ask ?? true;

// the server has the same rule: comments.Asks
export const mentionsLLM = (text: string) => /(?<!\w)@llm\b/i.test(text);

export interface Group {
  title: string;
  has: (t: Thread) => boolean;
}
export const COMMENTS: Group[] = [
  { title: 'Waiting for an answer', has: t => t.waiting },
  { title: 'Among people', has: isAmong },
  {
    title: 'Answered',
    has: t => !t.waiting && !t.resolved && !isAmong(t),
  },
  { title: 'Resolved', has: t => t.resolved },
];
export const NOTES: Group[] = [
  { title: 'Notes', has: t => !!t.messages[0]!.text },
  { title: 'Bookmarks', has: t => !t.messages[0]!.text },
];
