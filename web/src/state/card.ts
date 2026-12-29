// The card of a name or of a word in the glossary: what it is about, and where.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

export interface Card {
  about: { id: string; at: string } | { word: string };
  view: string | null; // the view that the word is in
  top: number; // of the word, in pixels
  bottom: number;
  left: number;
}
const slice = createSlice({
  name: 'card',
  initialState: null as Card | null,
  reducers: {
    shown: (_, a: PayloadAction<Card>) => a.payload,
    hidden: () => null,
  },
});
export const card = slice.actions;
export const cardReducer = slice.reducer;
