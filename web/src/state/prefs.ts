// What the reader has chosen: how things look, and what is folded.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

export interface Prefs {
  theme: 'light' | 'dark' | null; // null: as the system
  facet: string; // empty: all
  base: string; // changes since this commit are marked
  wrap: boolean;
  removed: boolean; // lines that are gone are shown
  hideFiles: boolean;
  files: number; // the width of the list of files, in pixels
  side: number; // and of the outlines
  parts: string[]; // open sections of the list of files
  folders: string[]; // open folders there
  last: string[]; // keys of the views that were used last, the newest first
  threads: Record<string, boolean>; // open or folded, if not as usual
  // sections of texts that the reader has closed (true) or opened, until the page is
  // loaded again
  folded: Record<string, boolean>;
}
export const LEAST = 160; // pixels, for both widths
export const usual: Prefs = {
  theme: null,
  facet: '',
  base: 'HEAD',
  wrap: true,
  removed: false,
  hideFiles: false,
  files: 244,
  side: 208,
  parts: [],
  folders: [],
  last: [],
  threads: {},
  folded: {},
};
const toggled = (list: string[], x: string, on = !list.includes(x)) =>
  on ? [...new Set([...list, x])] : list.filter(y => y !== x);

const slice = createSlice({
  name: 'prefs',
  initialState: usual,
  reducers: {
    set: (s, a: PayloadAction<Partial<Prefs>>) => ({ ...s, ...a.payload }),
    // name something as open or shut, or without "on" the other way round
    toggle: (
      s,
      {
        payload: { list, item, on },
      }: PayloadAction<{
        list: 'parts' | 'folders';
        item: string;
        on?: boolean;
      }>,
    ) => {
      s[list] = toggled(s[list], item, on);
    },
    used: (s, { payload: key }: PayloadAction<string>) => {
      s.last = [key, ...s.last.filter(k => k !== key)].slice(0, 12);
    },
    fold: (s, a: PayloadAction<Record<string, boolean>>) => {
      Object.assign(s.folded, a.payload);
    },
    // null: as usual again
    foldThreads: (s, a: PayloadAction<Record<string, boolean | null>>) => {
      for (const [id, open] of Object.entries(a.payload))
        if (open === null) delete s.threads[id];
        else s.threads[id] = open;
    },
  },
});
export const prefs = slice.actions;
export const prefsReducer = slice.reducer;
