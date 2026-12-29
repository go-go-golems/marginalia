// The card beside a word: what a name of the source or a word of the glossary is.
import { useLayoutEffect, useRef } from 'react';
import { api } from '../api/client.ts';
import { NameDetails } from '../pages/NamePage.tsx';
import type { Card as CardState } from '../state/card.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp } from '../state/store.ts';
import { entry } from '../text/world.ts';

export function Card() {
  const card = useApp(s => s.card);
  if (!card) return null;
  return 'word' in card.about ? (
    <Box card={card}>
      <Manual word={card.about.word} />
    </Box>
  ) : (
    <NameCard card={card} about={card.about} />
  );
}
function NameCard({
  card,
  about,
}: {
  card: CardState;
  about: { id: string; at: string };
}) {
  const { currentData: n } = api.useNameQuery(about);
  return n ? (
    <Box card={card}>
      <NameDetails n={n} />
    </Box>
  ) : null;
}
function Manual({ word }: { word: string }) {
  const e = entry(useWorld(), word);
  return e ? (
    <>
      <h3>{word}</h3>
      <p>{e.about}</p>
      <p>
        <a href={e.url} target="_blank" rel="noopener noreferrer">
          {e.from}
        </a>
      </p>
    </>
  ) : null;
}

// below the word, or above it, or where there is room
function Box({
  card,
  children,
}: {
  card: CardState;
  children: React.ReactNode;
}) {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const e = box.current!,
      h = e.offsetHeight,
      below = card.bottom + 6,
      above = card.top - h - 6;
    e.scrollTop = 0;
    e.style.top =
      (below + h < innerHeight
        ? below
        : above > 0
          ? above
          : Math.max(8, innerHeight - h - 8)) + 'px';
    e.style.left =
      Math.max(8, Math.min(card.left, innerWidth - e.offsetWidth - 12)) + 'px';
  }, [card]);
  return (
    <div
      id="card"
      role="dialog"
      aria-label="About this name"
      data-view={card.view ?? undefined}
      ref={box}
    >
      {children}
    </div>
  );
}
