// Who else is reading, and where. The server sends the whole list each time.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { Place } from '../api/types.ts';

const slice = createSlice({
  name: 'people',
  initialState: [] as Place[],
  reducers: { arrived: (_, a: PayloadAction<Place[]>) => a.payload },
});
export const { arrived } = slice.actions;
export const peopleReducer = slice.reducer;
