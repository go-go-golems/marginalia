// An address can name a picture, a round or a comment of a work. The page shows one
// picture at a time, so this one is chosen before anybody can go there.
import { flushSync } from 'react-dom';
import { api } from '../api/client.ts';
import { looks } from '../state/looks.ts';
import type { Thunk } from '../state/store.ts';
import { lookAt, pick, targetOf } from './shots.ts';

export const lookFor =
  (key: string, hash: string): Thunk =>
  (send, get) => {
    const { kind, work } = targetOf(key);
    if (kind !== 'work') return;
    const s = get(),
      w = api.endpoints.studioWork.select(work)(s).data;
    if (!w) return;
    const name = hash.slice(3),
      on = targetOf(w.threads.find(t => '#t-' + t.id === hash)?.url ?? null),
      now = pick(w.rounds, s.looks[work])?.picture,
      is = (letter: string, what: string) =>
        hash.startsWith(`#${letter}-`)
          ? name
          : on.kind === what
            ? on.name
            : undefined,
      look = lookAt(
        w.rounds,
        { file: is('p', 'picture'), round: is('r', 'round') },
        now,
      );
    if (look) flushSync(() => send(looks.at({ work, ...look })));
  };
