// The store: all parts of the state, and what of it this browser remembers.
import {
  combineReducers,
  configureStore,
  type ThunkAction,
  type UnknownAction,
} from '@reduxjs/toolkit';
import { useDispatch, useSelector } from 'react-redux';
import { api } from '../api/client.ts';
import { dockReducer, restored, saved } from '../dock/slice.ts';
import { cardReducer } from './card.ts';
import { looksReducer } from './looks.ts';
import { type Draft, drafts, draftsReducer, follows } from './drafts.ts';
import { paramsReducer } from './params.ts';
import { peopleReducer } from './people.ts';
import { prefsReducer, usual } from './prefs.ts';
import { seenFrom, seenReducer } from './seen.ts';
import { storage } from './storage.ts';

const reducer = combineReducers({
  api: api.reducer,
  dock: dockReducer,
  prefs: prefsReducer,
  drafts: draftsReducer,
  seen: seenReducer,
  people: peopleReducer,
  card: cardReducer,
  params: paramsReducer,
  looks: looksReducer,
});
export type RootState = ReturnType<typeof reducer>;

const DRAFT = 'draft:'; // each one has its own place, since windows share the storage
const draftFrom = (x: unknown) => {
  const d = x as Draft | null;
  return typeof d?.key === 'string' && typeof d.text === 'string' ? d : null;
};
function remembered(): Partial<RootState> {
  const some = storage
    .keys(DRAFT)
    .map(k => draftFrom(storage.get(k)))
    .filter(d => d !== null);
  return {
    dock: restored(storage.get('dock')),
    prefs: { ...usual, ...(storage.get('prefs') as object | null), folded: {} },
    drafts: Object.fromEntries(some.map(d => [d.key, d])),
    seen: seenFrom(storage.get('seen')),
  };
}
function remember(now: RootState, was: RootState) {
  if (now.dock !== was.dock) storage.set('dock', saved(now.dock));
  if (now.prefs !== was.prefs) storage.set('prefs', now.prefs);
  if (now.seen !== was.seen)
    // another window may have seen more
    storage.set(
      'seen',
      Object.keys({ ...seenFrom(storage.get('seen')), ...now.seen }),
    );
  if (now.drafts !== was.drafts)
    for (const k of Object.keys({ ...was.drafts, ...now.drafts })) {
      const d = now.drafts[k];
      if (d !== was.drafts[k])
        storage.set(DRAFT + k, d?.text.trim() ? d : null);
    }
}

// the browser tells a window what another one has written into the storage
function hearDrafts(store: Store, take: (change: () => void) => void) {
  addEventListener('storage', e => {
    if (!e.key?.startsWith(DRAFT)) return;
    const key = e.key.slice(DRAFT.length),
      theirs = draftFrom(storage.get(e.key)),
      mine = store.getState().drafts[key];
    if (follows(key, mine, e.oldValue, theirs))
      take(() =>
        store.dispatch(theirs ? drafts.put(theirs) : drafts.ended(key)),
      );
  });
}

export function makeStore() {
  const store = configureStore({
    reducer,
    preloadedState: remembered(),
    middleware: usual => usual().concat(api.middleware),
  });
  let was = store.getState(),
    taking = false;
  store.subscribe(() => {
    const now = store.getState();
    if (!taking) remember(now, was);
    was = now;
  });
  // What comes from the storage is there already. To write it back could undo what the
  // other window has written since
  hearDrafts(store, change => {
    taking = true;
    change();
    taking = false;
  });
  return store;
}
export type Store = ReturnType<typeof makeStore>;
export type Dispatch = Store['dispatch'];
export type Thunk<R = void> = ThunkAction<R, RootState, unknown, UnknownAction>;
export const useApp = useSelector.withTypes<RootState>();
export const useSend = useDispatch.withTypes<Dispatch>();
