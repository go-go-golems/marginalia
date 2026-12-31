// What several parts of the page ask the state.
import { createSelector } from '@reduxjs/toolkit';
import { api } from '../api/client.ts';
import type { State } from '../api/types.ts';
import { makeWorld } from '../text/world.ts';
import { type RootState, useApp } from './store.ts';

// The server's state. While another commit is asked about, the last one stays
let last: State | undefined;
export const selectState = (s: RootState) =>
  (last = api.endpoints.state.select(s.prefs.base)(s).data ?? last);

export const selectWork = (s: RootState) => api.endpoints.work.select()(s).data;

// everything that links are made from, or null as long as it is not here
export const selectWorld = createSelector(
  [
    (s: RootState) => api.endpoints.config.select()(s).data,
    (s: RootState) => selectState(s)?.files,
    (s: RootState) => api.endpoints.old.select()(s).data,
    (s: RootState) => selectWork(s)?.collections,
    (s: RootState) => selectWork(s)?.folders,
  ],
  (config, files, old, lists, folders) =>
    config && files && old && lists
      ? makeWorld(config, files, old, lists, folders)
      : null,
);
// for all that is only drawn when the world is there
export const useWorld = () => useApp(selectWorld)!;
export const useServer = () => useApp(selectState)!;

export const selectNews = createSelector(
  [(s: RootState) => selectState(s)?.answers, (s: RootState) => s.seen],
  (answers = [], seen) => answers.filter(a => !seen[a.id]),
);
