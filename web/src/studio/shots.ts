// The pictures of a work, put in order: by what they show, and by round.
import type { Picture, Round, StudioWork, Thread } from '../api/types.ts';
import type { Draft } from '../state/drafts.ts';
import type { Look } from '../state/looks.ts';

export const fileOf = (p: Picture) => p.file.slice(p.file.lastIndexOf('/') + 1);

const address = (...names: string[]) =>
  '/studio/' + names.map(encodeURIComponent).join('/');
export const workURL = (work: string) => address('work', work);
export const pictureURL = (work: string, p: Picture) =>
  address('picture', work, fileOf(p));
export const roundURL = (work: string, r: Round) =>
  address('round', work, r.key);
export const paperURL = (work: string, paper: string) =>
  address('paper', work, paper);
export const src = (p: { file: string }) =>
  '/gallery/' + p.file.split('/').map(encodeURIComponent).join('/');

// what a thread of the studio is on. The server writes an address a little different
// from ours, so they are compared by their names
export function targetOf(url: string | null) {
  const [, studio, kind = '', ...names] = (url ?? '').split('/');
  if (studio !== 'studio' || !names.length)
    return { kind: '', work: '', name: '' };
  const [work = '', name = ''] = names.map(decodeURIComponent);
  return { kind, work, name };
}
export const threadsOn = (all: Thread[], kind: string, name = '') =>
  all.filter(t => {
    const x = targetOf(t.url);
    return x.kind === kind && x.name === name;
  });

// The picture or round that somebody is writing about, also when they answer. The page
// shows it only while it is the chosen one, so a newer one must not take its place.
export const writtenOn = (drafts: Draft[], w: StudioWork) =>
  drafts
    .filter(d => !d.later) // what is finished can wait
    .map(d =>
      'thread' in d ? w.threads.find(t => t.id === d.thread)?.url : d.on?.url,
    )
    .find(url => {
      const { kind, work } = targetOf(url ?? null);
      return work === w.id && (kind === 'picture' || kind === 'round');
    });

export const roundName = (r: Round) =>
  r.n !== null
    ? `Round ${r.n}`
    : r.key.startsWith('loose-')
      ? 'Outside of the rounds'
      : r.key;
export const viewName = (p: Picture) => (p.sheet ? 'sheet' : p.view);

export interface Shown {
  round: Round;
  picture: Picture | null; // a round can have none
}
type Taken = Shown & { picture: Picture };
export interface View {
  name: string;
  shots: Taken[]; // in the order of time
}
const same = (a: Picture, b: Picture) =>
  a.view === b.view && a.sheet === b.sheet;
// what the newest round shows comes first, the sheets last
export function viewsOf(rounds: Round[]): View[] {
  const all = rounds.flatMap(round =>
      round.pictures.map(picture => ({ round, picture })),
    ),
    names = new Set(
      rounds
        .toReversed()
        .flatMap(r => r.pictures.map(viewName))
        .sort((a, b) => +(a === 'sheet') - +(b === 'sheet')),
    );
  return [...names].map(name => ({
    name,
    shots: all.filter(x => viewName(x.picture) === name),
  }));
}

const first = (r: Round, like?: Picture | null) =>
  (like && r.pictures.find(p => same(p, like))) ??
  r.pictures.find(p => !p.sheet) ??
  r.pictures[0] ??
  null;

// the picture to show, or the newest one. A round is shown from where one has looked
// before
export function pick(rounds: Round[], look?: Look): Shown | null {
  const by = look && rounds.find(r => r.key === look.round);
  if (by)
    return {
      round: by,
      picture: by.pictures.find(p => fileOf(p) === look.file) ?? first(by),
    };
  const last = rounds.findLast(r => r.pictures.length) ?? rounds.at(-1);
  return last ? { round: last, picture: first(last) } : null;
}
export function lookAt(
  rounds: Round[],
  to: { file?: string; round?: string },
  now?: Picture | null,
): Look | null {
  const r = rounds.find(r =>
    to.file ? r.pictures.some(p => fileOf(p) === to.file) : r.key === to.round,
  );
  if (!r) return null;
  const p = to.file ? null : first(r, now);
  return { round: r.key, file: to.file ?? (p ? fileOf(p) : undefined) };
}
