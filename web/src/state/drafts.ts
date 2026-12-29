// What is being written. A draft is here and not in its field, so that a text can be
// drawn again while somebody writes on it. It is only given up by the person.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

// the lines that a comment is about, with their text: they may move
export interface On {
  path: string;
  at: string;
  line: number;
  end: number;
  quote: string[];
  sel?: string; // some words of them
}
interface Common {
  key: string;
  text: string;
  ask: boolean; // the LLM shall answer
}
export type Draft = Common &
  (
    | { kind: 'comment' | 'note'; on: On | null } // null: on nothing special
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
      } as Draft;
    },
    typed: (s, a: PayloadAction<{ key: string; text: string }>) => {
      const d = s[a.payload.key];
      if (d) d.text = a.payload.text;
    },
    asked: (s, a: PayloadAction<{ key: string; ask: boolean }>) => {
      const d = s[a.payload.key];
      if (d) d.ask = a.payload.ask;
    },
    ended: (s, a: PayloadAction<string>) => {
      delete s[a.payload];
    },
  },
});
export const drafts = slice.actions;
export const draftsReducer = slice.reducer;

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
