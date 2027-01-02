// The server's answers, in RTK Query's cache. live/live.ts says when they are out
// of date.
import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import type { Nth } from '../text/places.ts';
import type {
  Area,
  Brief,
  CardAnswer,
  Commit,
  Config,
  Detail,
  FileAnswer,
  Found,
  OwnPage,
  Paper,
  State,
  Studio,
  StudioWork,
  Thread,
  Work,
} from './types.ts';

export interface FileQuestion {
  path: string;
  at: string; // a milestone; empty: as it is now
  base: string; // changes since this commit are marked
}
export interface NewThread {
  kind?: 'note';
  text?: string;
  ask?: boolean;
  path?: string;
  at?: string;
  line?: number;
  end?: number;
  quote?: string[];
  sel?: string;
  nth?: Nth;
  area?: Area;
  url?: string; // a page that is not a file
  title?: string;
}
export interface OnThread {
  thread: string;
  act: 'message' | 'edit' | 'withdraw' | 'resolve' | 'delete';
  id?: number; // of a message
  text?: string;
  ask?: boolean;
  value?: boolean;
}

export const api = createApi({
  reducerPath: 'api',
  baseQuery: fetchBaseQuery({ baseUrl: '/api/' }),
  // Tree: changes with the files and with the rules of the script. These say where words
  // lead, so everything that has texts with links needs it. Talk: changes with the
  // comments. Names: changes when a source has told the server more about the names, also
  // in the past. Studio: changes with what its artists do
  tagTypes: ['State', 'Tree', 'Talk', 'Names', 'Studio'],
  endpoints: b => ({
    // the script can change, and with it what it says of the repository
    config: b.query<Config, void>({
      query: () => 'config',
      providesTags: ['Tree'],
    }),
    state: b.query<State, string>({
      query: base => ({ url: 'state', params: { base } }),
      providesTags: ['State'],
    }),
    work: b.query<Work, void>({ query: () => 'work', providesTags: ['Tree'] }),
    page: b.query<OwnPage, { address: string; set: string }>({
      query: params => ({ url: 'page', params }),
      providesTags: ['Tree', 'Names'],
    }),
    card: b.query<CardAnswer, Record<string, string>>({
      query: params => ({ url: 'card', params }),
      providesTags: ['Tree', 'Names'],
    }),
    old: b.query<string[], void>({ query: () => 'old' }),
    files: b.query<string[], string>({
      query: at => ({ url: 'files', params: { at } }),
    }),
    file: b.query<FileAnswer, FileQuestion>({
      query: params => ({ url: 'file', params }),
      // the past does not change, but its comments do, and the rules for its links
      providesTags: ['Talk', 'Names', 'Tree'],
    }),
    name: b.query<Detail, { id: string; at: string }>({
      query: params => ({ url: 'name', params }),
      providesTags: (_, _error, q) => (q.at ? ['Names'] : ['Names', 'Tree']),
    }),
    find: b.query<Brief[], string>({
      query: q => ({ url: 'find', params: { q } }),
      providesTags: ['Tree', 'Names'],
    }),
    search: b.query<Found, { q: string; kind: string }>({
      query: params => ({ url: 'search', params }),
      providesTags: ['Tree', 'Names'],
      keepUnusedDataFor: 5, // each letter is a question
    }),
    commit: b.query<Commit, string>({
      query: id => ({ url: 'commit', params: { id } }),
    }),
    threads: b.query<Thread[], void>({
      query: () => 'threads',
      providesTags: ['Talk', 'Names', 'Tree'],
    }),
    studio: b.query<Studio, void>({
      query: () => 'studio',
      providesTags: ['Studio', 'Talk'],
    }),
    studioWork: b.query<StudioWork, string>({
      query: id => ({ url: 'studio/work', params: { id } }),
      providesTags: ['Studio', 'Talk', 'Names', 'Tree'],
    }),
    studioPaper: b.query<Paper, { id: string; paper: string }>({
      query: params => ({ url: 'studio/paper', params }),
      providesTags: ['Studio', 'Talk', 'Names', 'Tree'],
    }),

    start: b.mutation<{ id: string }, NewThread>({
      query: body => ({ url: 'threads', method: 'POST', body }),
      invalidatesTags: ['State', 'Talk'],
    }),
    act: b.mutation<unknown, OnThread>({
      query: ({ thread, act, ...body }) => ({
        url: `threads/${thread}/${act}`,
        method: 'POST',
        body,
      }),
      invalidatesTags: ['State', 'Talk'],
    }),
    // all of them, or none
    sendAll: b.mutation<
      { ids: string[] },
      ((NewThread | OnThread) & { once?: string })[]
    >({
      query: items => ({ url: 'send', method: 'POST', body: { items } }),
      invalidatesTags: ['State', 'Talk'],
    }),
    me: b.mutation<unknown, { name: string; colour?: number }>({
      query: body => ({ url: 'me', method: 'POST', body }),
      invalidatesTags: ['State', 'Talk'],
    }),
  }),
});

// of several things in one request, those that cannot be saved
export const failedOf = (error: unknown) =>
  (error as { data?: { failed?: { item: number; why: string }[] } }).data
    ?.failed ?? [];
// what went wrong, in a sentence for the reader
export function why(error: unknown): string {
  const e = error as {
    status?: number | string;
    data?: { error?: string };
    message?: string;
  };
  if (e.status === 'FETCH_ERROR') return 'The server is not running.';
  return e.data?.error ?? e.message ?? 'Something went wrong.';
}
