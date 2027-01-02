// The words that a comment is about, in the text on the page: which ones somebody has
// selected, and where they are now. Both count in the same text, so that "the 2nd of 3"
// means the same. The browser draws the marks (CSS Custom Highlight API), and the text
// stays as it is.
import { type RefObject, useEffect } from 'react';
import { texts } from '../people/spots.ts';
import {
  type Chosen,
  choose,
  chosen,
  LONGEST,
  type Nth,
  type Place,
  places,
} from '../text/places.ts';

const AROUND = '.lines, .prose, .round'; // the text that a comment stands in

// the text of some elements, and where its nodes begin in it
interface Seen {
  text: string;
  nodes: { node: Text; at: number }[];
}
function read(some: Element[]): Seen {
  const nodes: Seen['nodes'] = [];
  let text = '';
  for (const e of some) {
    if (text) text += '\n';
    for (const node of texts(e)) {
      nodes.push({ node, at: text.length });
      text += node.data;
    }
  }
  return { text, nodes };
}

// The text of some lines. In a document, this is a part of a listing, or the blocks that
// the lines are in. A figure of HTML can have both in one line, so there can be two.
function textsOf(
  root: Element,
  line: number | null | undefined,
  end: number | null | undefined,
): Seen[] {
  const all = (what: string) => [...root.querySelectorAll<HTMLElement>(what)];
  if (root.matches('.round')) return [read(all('.said-both'))];
  if (!line || !end) return [];
  if (root.matches('.lines'))
    return [
      read(
        all('.ln[data-n]')
          .slice(line - 1, end)
          .flatMap(e => e.querySelector('.tx') ?? []),
      ),
    ];
  const code = all('.cl').filter(
      e => +e.dataset.n! >= line && +e.dataset.n! <= end,
    ),
    isCode = [line, end].every(n => code.some(e => +e.dataset.n! === n)),
    blocks = all('.blk'),
    first = Math.max(
      ...blocks.map(e => +e.dataset.a!).filter(a => a <= line),
      0,
    ),
    these = blocks.filter(e => +e.dataset.a! >= first && +e.dataset.a! <= end);
  return [...(isCode ? [read(code)] : []), read(these)];
}

interface Lines {
  line?: number | null;
  end?: number | null;
}
// what is saved of a selection in these lines
export function wordsIn(root: Element, on: Lines, range: Range): Chosen | null {
  for (const { text, nodes } of textsOf(root, on.line, on.end)) {
    const some = nodes.filter(x => range.intersectsNode(x.node)),
      a = some[0],
      b = some.at(-1);
    if (!a || !b) continue;
    const it = chosen(text, [
      a.at + (a.node === range.startContainer ? range.startOffset : 0),
      b.at + (b.node === range.endContainer ? range.endOffset : b.node.length),
    ]);
    if (it) return it;
  }
  return null;
}

function rangeOf({ nodes }: Seen, [from, to]: Place): Range {
  const a = nodes.findLast(x => x.at <= from)!,
    b = nodes.findLast(x => x.at < to)!,
    r = document.createRange();
  r.setStart(a.node, from - a.at);
  r.setEnd(b.node, to - b.at);
  return r;
}
interface Words extends Lines {
  sel?: string | null;
  nth?: Nth | null;
}
function find(root: Element, { line, end, sel, nth }: Words): Range | null {
  for (const seen of textsOf(root, line, end)) {
    const all = places(seen.text, sel ?? '');
    if (!all.length) continue;
    const it = choose(all, nth);
    if (!it) return null;
    // only the beginning of very many words is saved, and the rest is in the same lines
    const cut = [...sel!].length >= LONGEST;
    return rangeOf(seen, cut ? [it[0], seen.text.trimEnd().length] : it);
  }
  return null;
}

// said: open comments. noted: what one has written to oneself. near: the one under the
// pointer, or that is being written
export type How = 'said' | 'noted' | 'near';
const drawn = new Map<How, Highlight>();
function highlightOf(how: How) {
  let h = drawn.get(how);
  if (!h) {
    drawn.set(how, (h = new Highlight()));
    h.priority = how === 'near' ? 1 : 0;
    CSS.highlights.set(how, h);
  }
  return h;
}
// when its text is replaced, a range is left without any, and nobody is told
const isWhole = (r: Range) =>
  !r.collapsed &&
  [r.startContainer, r.endContainer].every(
    x => x instanceof Text && x.isConnected,
  );

// Marks the words of a comment in the text around it, as long as the comment is there.
export function useWords(
  comment: RefObject<Element | null>,
  { line, end, sel, nth }: Words,
  how: How | null,
) {
  const [which, of] = nth ?? [];
  useEffect(() => {
    const root = comment.current?.closest(AROUND);
    if (!root || !sel || !how || !globalThis.CSS?.highlights) return;
    const h = highlightOf(how),
      nth: Nth | null = which && of ? [which, of] : null;
    let range: Range | null = null;
    const look = () => {
      if (range && isWhole(range)) return;
      if (range) h.delete(range);
      range = find(root, { line, end, sel, nth });
      if (range) h.add(range);
    };
    look();
    const eye = new MutationObserver(look);
    eye.observe(root, { childList: true, subtree: true });
    return () => {
      eye.disconnect();
      if (range) h.delete(range);
    };
  }, [comment, line, end, sel, which, of, how]);
}
