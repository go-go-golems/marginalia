// The card beside a link: what it leads to, and where the link is.
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

export type CardKind =
  | 'symbol'
  | 'word' // of the glossary
  | 'text'
  | 'file'
  | 'ticket'
  | 'commit'
  | 'doc' // a part of the script that it explains itself
  | ''; // another page of ours, or one elsewhere

export interface Card {
  about: { kind: CardKind; id: string; place: string; at: string };
  // a rule of the script has made the link from this word
  by?: { rule: string; word: string; to: string; hint: string };
  view: string | null; // the view that the link is in
  from: string; // the path of its text
  top: number; // of the link, in pixels
  bottom: number;
  left: number;
  beside: boolean; // the card is to begin there and at the top, and not below the link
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
