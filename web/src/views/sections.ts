// How a document can be folded: each block with the headings that it is under. The script
// of a repository can close sections, leave them out and change their order.
import type { DocView, Thread } from '../api/types.ts';
import { slug } from '../text/html.ts';
import type { Block } from '../text/markdown.ts';

export interface Part {
  block: Block;
  slug?: string; // of a heading
  fold?: string; // what a heading folds
  under: string[]; // the folds that hide it
  about?: string; // a sentence of the script, below a heading
}
// Neighbouring blocks for the same facet are one piece, which can be folded, too.
export interface Piece {
  only?: string;
  fold: string;
  under: string[];
  parts: Part[];
}
// Each block goes with the last heading above it.
export function inOrder(blocks: Block[], order: number[]): Block[] {
  const starts = [0, ...order].sort((a, b) => a - b),
    of = new Map<number, Block[]>(starts.map(l => [l, []]));
  for (const b of blocks) of.get(starts.findLast(l => l <= b.a)!)!.push(b);
  return [0, ...order].flatMap(l => of.get(l)!);
}
// the fold of a section that is left out: its heading is under it, too
const leftOut = (path: string, line: number) => `${path}#left-out-${line}`;

export function pieces(all: Block[], path: string, view?: DocView): Piece[] {
  const blocks = view?.order ? inOrder(all, view.order) : all,
    out: Piece[] = [],
    used = new Map<string, number>();
  let open: { level: number; fold: string }[] = [];
  for (const block of blocks) {
    const level = +(/^h(\d)$/.exec(block.kind)?.[1] ?? 0);
    if (level) open = open.filter(o => o.level < level);
    let under = open.map(o => o.fold);
    let piece = out.at(-1);
    if (!piece || piece.only !== block.only) {
      piece = {
        only: block.only,
        fold: `${path}#piece-${out.length}`,
        under,
        parts: [],
      };
      out.push(piece);
    }
    const how = level > 1 ? view?.sections[block.a] : undefined;
    if (how?.hide) {
      open.push({ level, fold: leftOut(path, block.a) });
      under = open.map(o => o.fold);
    }
    const part: Part = {
      block,
      under: block.only ? [piece.fold, ...under] : under,
    };
    if (level) {
      part.slug = slug(block.text);
      part.about = view?.sections[block.a]?.about;
      const n = (used.get(part.slug) ?? 0) + 1;
      used.set(part.slug, n);
      // the title of the whole text folds nothing
      if (level > 1) {
        part.fold = `${path}#${part.slug}${n > 1 ? ':' + n : ''}`;
        open.push({ level, fold: part.fold });
      }
    }
    piece.parts.push(part);
  }
  return out;
}

// Which parts are the same as before, after the file has changed: those with the same
// text, and between two of them one after the other. Who writes on one keeps the cursor.
export interface Kept {
  texts: string[];
  keys: number[];
  next: number;
}
export function keep(was: Kept, texts: string[]): Kept {
  const keys: number[] = [];
  let next = was.next,
    old = 0; // the first of before that has not been found again
  const pair = (to: number, until: number) => {
    while (keys.length < to) keys.push(old < until ? was.keys[old++]! : next++);
    old = until;
  };
  texts.forEach((t, i) => {
    const at = was.texts.indexOf(t, old);
    if (at < 0) return;
    pair(i, at);
    pair(i + 1, at + 1);
  });
  pair(texts.length, was.texts.length);
  return { texts, keys, next };
}

// The part with a line. Its place on the page says nothing: a view can change the order.
export const partAt = (parts: Part[], line: number) =>
  parts.reduce<Part | undefined>(
    (best, p) =>
      p.block.a <= line && p.block.a > (best?.block.a ?? 0) ? p : best,
    undefined,
  );
// What is closed until the reader opens it. A section with an open comment is not:
// somebody has to answer it.
export function shutBy(
  parts: Part[],
  path: string,
  view: DocView | undefined,
  threads: Map<Part, Thread[]>,
) {
  const shut = new Set<string>(),
    left = new Set<string>();
  for (const { block, fold } of parts) {
    const how = fold && view?.sections[block.a];
    if (how && how.fold) shut.add(fold);
    if (how && how.hide) left.add(leftOut(path, block.a));
  }
  for (const [p, some] of threads)
    if (some.some(t => t.kind === 'comment' && !t.resolved))
      for (const fold of [...p.under, p.fold ?? '']) {
        shut.delete(fold);
        left.delete(fold);
      }
  return { shut: new Set([...shut, ...left]), left: [...left] };
}
export const isAway = (
  under: string[],
  folded: Record<string, boolean>,
  shut: Set<string>,
) => under.some(x => folded[x] ?? shut.has(x));
