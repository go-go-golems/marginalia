// The small things that all pages of the studio have.
import { type ReactNode, useEffect, useState } from 'react';
import type { Picture, WorkState } from '../api/types.ts';
import { plural } from '../pages/parts.tsx';
import { when } from '../text/dates.ts';
import { pictureURL, src } from './shots.ts';

const PAGES = {
  '/studio': 'Now',
  '/studio/works': 'Works',
  '/studio/plan': 'Plan',
};
export const Pages = ({ now }: { now: keyof typeof PAGES }) => (
  <nav className="views" aria-label="Studio">
    {Object.entries(PAGES).map(([to, name]) => (
      <a data-in="" key={to} href={to} aria-current={to === now || undefined}>
        {name}
      </a>
    ))}
  </nav>
);

export const STATES: Record<WorkState, string> = {
  works: 'At work',
  waits: 'Waiting',
  taken: 'Taken',
  aside: 'Set aside',
  director: 'Pictures of the art director',
};
export const State = ({ is }: { is: WorkState }) => (
  <span className={'state ' + is}>{STATES[is]}</span>
);

const MINUTE = 60_000,
  // Of 40 finished works, 12 had a pause of 15 minutes. So this is a hint and no alarm:
  // an artist can think for as long, or render something
  QUIET = 15 * MINUTE;
export function ago(then: number, now: number) {
  const n = Math.floor((now - then) / MINUTE);
  if (n < 1) return 'just now';
  if (n < 60) return plural(n, 'minute') + ' ago';
  if (n < 12 * 60) return plural(Math.round(n / 60), 'hour') + ' ago';
  return when(then / 1000);
}
export const isQuiet = (sign: number, now: number) => now - sign > QUIET;

// the time, for words like "3 minutes ago"
export function useNow() {
  const [now, set] = useState(Date.now);
  useEffect(() => {
    const t = setInterval(() => set(Date.now()), MINUTE / 4);
    return () => clearInterval(t);
  }, []);
  return now;
}

export const Shot = ({ p }: { p: Picture }) => (
  <img
    src={src(p)}
    alt=""
    loading="lazy"
    decoding="async"
    width={p.w || undefined}
    height={p.h || undefined}
  />
);
// a small picture to press, with a word below
export const Thumb = ({
  work,
  p,
  now,
  children,
}: {
  work: string;
  p: Picture;
  now?: boolean;
  children: ReactNode;
}) => (
  <a
    data-in=""
    className="thumb"
    href={pictureURL(work, p)}
    aria-current={now || undefined}
  >
    <Shot p={p} />
    <span>{children}</span>
  </a>
);

export const None = ({ there }: { there: boolean }) => (
  <p className="dim">
    {there
      ? 'There are no works yet.'
      : 'There is no studio.db in the folder that .marginalia.yaml names. The first artist makes it.'}
  </p>
);
