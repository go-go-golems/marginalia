// What a reader has set on the pages that a script describes: for the address of each
// page, the text behind its "?". This browser does not remember it, but the address does.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

const slice = createSlice({
  name: 'params',
  initialState: {} as Record<string, string>,
  reducers: {
    set: (s, a: PayloadAction<{ page: string; set: string }>) => {
      s[a.payload.page] = a.payload.set;
    },
  },
});
export const params = slice.actions;
export const paramsReducer = slice.reducer;
