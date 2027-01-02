// What is being written. A draft is here and not in its field, so that a text can be
// drawn again while somebody writes on it. It is only given up by the person.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { Area } from '../api/types.ts';
import type { Nth } from '../text/places.ts';

// what a comment is about: a file or a page, and perhaps a part of it
export interface Thing {
  path?: string;
  at?: string;
  url?: string;
  sel?: string; // some words
  nth?: Nth; // and which of their places
  area?: Area; // of a picture
}
// some lines of it, with their text: they may move
export interface On extends Thing {
  at: string;
  line: number;
  end: number;
  quote: string[];
}
interface Common {
  key: string;
  text: string;
  ask: boolean; // the LLM shall answer
  // true: it is finished, and sent together with others. false: it was, and is being
  // written again
  later?: boolean;
  home?: string; // the key that it had before it was put aside: where it is shown
  when?: number; // it was put aside
  // Another one each time that it is put aside. The server saves it once under this name,
  // also if two windows send it, or if the answer to the first attempt was lost
  once?: string;
  problem?: string; // why it could not be sent
}
export type Draft = Common &
  (
    | { kind: 'comment' | 'note'; on: Thing | null } // null: on nothing special
    | { kind: 'reply'; thread: string }
    | { kind: 'edit'; thread: string; message: number; note: boolean }
  );
export type Beginning = Draft extends infer D
  ? D extends Draft
    ? Omit<D, 'text' | 'ask'> & { text?: string; ask?: boolean }
    : never
  : never;

const slice = createSlice({
  name: 'drafts',
  initialState: {} as Record<string, Draft>,
  reducers: {
    // if there is one already, it goes on: perhaps on other lines
    begun: (s, { payload: d }: PayloadAction<Beginning>) => {
      const was = s[d.key];
      s[d.key] = {
        ...d,
        text: was?.text || (d.text ?? ''),
        ask: was?.ask ?? d.ask ?? true,
        ...(was?.home && { later: false, home: was.home, when: was.when }),
      } as Draft;
    },
    typed: (s, a: PayloadAction<{ key: string; text: string }>) => {
      const d = s[a.payload.key];
      if (!d) return;
      d.text = a.payload.text;
      delete d.problem;
    },
    asked: (s, a: PayloadAction<{ key: string; ask: boolean }>) => {
      const d = s[a.payload.key];
      if (d) d.ask = a.payload.ask;
    },
    // Put aside. A new comment gets a key of its own, or the next one in the same file
    // would take its place. There is only one answer to a thread, so that one keeps it.
    later: (
      s,
      {
        payload: { key, as, on, when },
      }: PayloadAction<{
        key: string;
        as: string; // a name that nothing else has
        on: Thing | null; // with its lines as they are now
        when: number;
      }>,
    ) => {
      const d = s[key];
      if (!d) return;
      delete s[key];
      delete d.problem;
      if ('on' in d) {
        d.on = on ?? d.on;
        if (!d.home) d.key = as;
      }
      s[d.key] = { ...d, home: homeOf(d, key), later: true, when, once: as };
    },
    again: (s, a: PayloadAction<string>) => {
      const d = s[a.payload];
      if (d) d.later = false;
    },
    refused: (s, a: PayloadAction<{ key: string; why: string }>) => {
      const d = s[a.payload.key];
      if (!d) return;
      d.later = false;
      d.problem = a.payload.why;
    },
    put: (s, a: PayloadAction<Draft>) => {
      s[a.payload.key] = a.payload;
    },
    ended: (s, a: PayloadAction<string>) => {
      delete s[a.payload];
    },
  },
});
export const drafts = slice.actions;
export const draftsReducer = slice.reducer;

// where a draft belongs to, as the key that it was begun with
export const homeOf = (d: Draft, key = d.key) => d.home ?? key;
// Those that have been put aside, the first one first. One that is being written again
// is still one of them.
export const aside = (all: Record<string, Draft>) =>
  Object.values(all)
    .filter(d => d.later !== undefined)
    .sort((a, b) => a.when! - b.when!);

export const LATER = 'later:'; // the keys of comments that were put aside
// Another window has changed a draft in the storage that both share: does this one do
// the same? Yes if it was put aside: or this window would send it once more. No if both
// write on the same paragraph, because then these are two texts.
export function follows(
  key: string,
  mine: Draft | undefined,
  was: string | null,
  theirs: Draft | null,
) {
  if (key.startsWith(LATER)) return true;
  if (!mine) return theirs?.later === true;
  return mine.later !== undefined && JSON.stringify(mine) === was;
}

// the lines that a draft is on, if it is on lines
export const linesOf = (d: Draft | undefined): On | null =>
  d && 'on' in d && d.on && 'line' in d.on ? (d.on as On) : null;

// Where the lines of a draft are now: the nearest place with the same text, or else
// the old numbers.
export function locate(lines: string[], on: On): [first: number, last: number] {
  const q = on.quote,
    fits = (i: number) => q.every((s, k) => lines[i - 1 + k] === s);
  let best = 0;
  if (q.length)
    for (let i = 1; i <= lines.length; i++)
      if (
        fits(i) &&
        (!best || Math.abs(i - on.line) < Math.abs(best - on.line))
      )
        best = i;
  if (best) return [best, best + q.length - 1];
  const last = Math.min(on.end, lines.length);
  return [Math.min(on.line, last), last];
}
