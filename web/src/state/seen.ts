// Which answers have been read: "THREAD:MESSAGE".
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

const slice = createSlice({
  name: 'seen',
  initialState: {} as Record<string, true>,
  reducers: {
    saw: (s, a: PayloadAction<string[]>) => {
      for (const id of a.payload) s[id] = true;
    },
  },
});
export const { saw } = slice.actions;
export const seenReducer = slice.reducer;
export const seenFrom = (x: unknown): Record<string, true> =>
  Object.fromEntries((Array.isArray(x) ? x : []).map(id => [String(id), true]));
