// The card beside a link: what a name of the source, a word of the glossary, a file, a
// text, a ticket or a commit is, or what the script says about a part of the page. The script of the repository can extend or replace it.
import { useLayoutEffect, useMemo, useRef, type ReactNode } from 'react';
import { api } from '../api/client.ts';
import { Blocks } from '../pages/blocks.tsx';
import { NameDetails } from '../pages/NamePage.tsx';
import type { Card as CardState } from '../state/card.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp } from '../state/store.ts';
import type { Context } from '../text/world.ts';
import { entry } from '../text/world.ts';

export function Card() {
  const card = useApp(s => s.card);
  return card && <About card={card} />;
}
function About({ card }: { card: CardState }) {
  const world = useWorld(),
    facet = useApp(s => s.prefs.facet),
    { about, by, from } = card,
    { kind, id, at } = about,
    // of these two, the page itself knows more than the server's blocks can say
    ours = kind === 'symbol' || kind === 'word',
    { cards, docs } = world.config,
    asks =
      by && (cards.includes(by.rule) || docs.includes('link ' + by.rule))
        ? true
        : ours
          ? cards.includes(kind)
          : !!kind,
    name = api.useNameQuery({ id, at }, { skip: kind !== 'symbol' }),
    answer = api.useCardQuery(
      {
        ...about,
        from,
        facet, // of a section, the parts for other readers are left out
        ...(by && { rule: by.rule, word: by.word, to: by.to }),
      },
      { skip: !asks },
    ),
    a = asks ? answer.currentData : undefined,
    ctx = useMemo<Context>(
      () => ({ world, path: a?.path, meaning: a?.meaning, own: a?.own }),
      [world, a],
    ),
    own =
      kind === 'symbol' ? (
        name.currentData && <NameDetails n={name.currentData} />
      ) : kind === 'word' ? (
        <Manual word={id} />
      ) : null;
  // it appears with all that it has, and does not grow under the pointer
  if ((asks && !a && !answer.isError) || (kind === 'symbol' && name.isFetching))
    return null;
  const inside = a
    ? a.blocks.length > 0 && <Blocks list={a.blocks} ctx={ctx} own={own} />
    : own;
  return inside || by?.hint ? (
    <Box card={card}>
      {by?.hint && <p className="hint">{by.hint}</p>}
      {inside}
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

// below the link, or above it, or where there is room; or beside it
function Box({ card, children }: { card: CardState; children: ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const e = box.current!,
      h = e.offsetHeight,
      last = innerHeight - h - 8, // further down, it would not fit
      below = card.bottom + 6,
      above = card.top - h - 6,
      top = card.beside
        ? card.top
        : below <= last
          ? below
          : above >= 8
            ? above
            : last;
    e.scrollTop = 0;
    // beside the window of the search there is less room than it likes
    e.style.maxWidth = card.beside ? innerWidth - card.left - 12 + 'px' : '';
    e.style.top = Math.max(8, Math.min(top, last)) + 'px';
    e.style.left =
      Math.max(8, Math.min(card.left, innerWidth - e.offsetWidth - 12)) + 'px';
  }, [card]);
  return (
    <div
      id="card"
      role="dialog"
      aria-label="About this link"
      data-view={card.view ?? undefined}
      ref={box}
    >
      {children}
    </div>
  );
}
