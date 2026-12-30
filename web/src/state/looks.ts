// Which round and picture of a work one looks at. Without an entry it is the newest.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

export interface Look {
  round: string; // its key
  file?: string; // the last part of a picture's name in the gallery
}
const slice = createSlice({
  name: 'looks',
  initialState: {} as Record<string, Look>,
  reducers: {
    at: (s, a: PayloadAction<Look & { work: string }>) => {
      const { work, ...look } = a.payload;
      s[work] = look;
    },
  },
});
export const looks = slice.actions;
export const looksReducer = slice.reducer;
