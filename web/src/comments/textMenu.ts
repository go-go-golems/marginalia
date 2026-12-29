// The menu of the right button in a text: comment on the selected words, or on the
// line or paragraph under the pointer. With Shift, the browser shows its own.
import type { MouseEvent } from 'react';
import { copy, type Item, showMenu } from '../shell/overlay.ts';
import type { On } from '../state/drafts.ts';
import type { Thunk } from '../state/store.ts';
import { linkItems } from '../shell/linkItems.ts';
import { beginOn, bookmark } from './actions.ts';

export interface TextPlace {
  url: string; // of the text, without a line
  root: HTMLElement; // a selection counts only inside it
  spots: string; // CSS: what one comments on, lines or paragraphs
  words?: string; // CSS: the text in such a spot, without its number
  name: (first: HTMLElement, last: HTMLElement) => string; // "line 3"
  on: (first: HTMLElement, last: HTMLElement, sel?: string) => On;
  draft: (on: On) => string; // the key of a draft there
}

const cut = (s: string, n = 32) =>
  s.length > n ? s.slice(0, n).trim() + '…' : s.replace(/\s+/g, ' ');

// the first and last of the spots that a range has text of
function spotsIn(all: HTMLElement[], range: Range, words?: string) {
  const inner = (e: HTMLElement) =>
      (words && e.querySelector<HTMLElement>(words)) || e,
    some = all.filter(e => {
      if (!range.intersectsNode(inner(e))) return false;
      const r = document.createRange();
      r.selectNodeContents(inner(e));
      // only the edge of the next line, after a drag to a line's end?
      return (
        r.compareBoundaryPoints(Range.END_TO_START, range) < 0 &&
        r.compareBoundaryPoints(Range.START_TO_END, range) > 0
      );
    });
  // the selected text, without the numbers of the lines
  const text = some
    .map(inner)
    .map(e => {
      const r = range.cloneRange();
      if (!e.contains(range.startContainer)) r.setStart(e, 0);
      if (!e.contains(range.endContainer)) r.setEnd(e, e.childNodes.length);
      return r.toString();
    })
    .join('\n')
    .trim();
  return some.length ? { first: some[0]!, last: some.at(-1)!, text } : null;
}

export const textMenu =
  (e: MouseEvent, p: TextPlace): Thunk =>
  send => {
    const target = e.target as Element;
    if (e.shiftKey || target.closest('textarea, input, .thread, .end')) return;
    const s = getSelection(),
      range = s?.rangeCount && !s.isCollapsed ? s.getRangeAt(0) : null,
      chosen =
        range && p.root.contains(range.commonAncestorContainer)
          ? spotsIn(
              [...p.root.querySelectorAll<HTMLElement>(p.spots)],
              range,
              p.words,
            )
          : null,
      under = target.closest<HTMLElement>(p.spots),
      first = chosen?.first ?? under,
      last = chosen?.last ?? under;
    if (!first || !last) return;
    const sel = chosen?.text,
      on = p.on(first, last, sel),
      name = p.name(first, last),
      // a document has one address for each paragraph, a file for some lines
      lines = p.words && on.end > on.line ? '-' + on.end : '',
      write = (note: boolean) => () => send(beginOn(p.draft(on), on, note)),
      items: Item[] = [
        ...(sel ? [] : send(linkItems(target))),
        {
          text: sel ? `Comment on “${cut(sel)}”` : 'Comment on ' + name,
          act: write(false),
        },
        { text: 'Note to myself', act: write(true) },
        { text: 'Bookmark', act: () => send(bookmark({ ...on })) },
      ];
    if (sel) items.push({ text: 'Copy', act: () => void copy(sel) });
    items.push({
      text: 'Copy a link to ' + name,
      act: () => void copy(`${location.origin}${p.url}#L${on.line}${lines}`),
    });
    e.preventDefault();
    showMenu({ by: { x: e.clientX, y: e.clientY }, items });
  };
