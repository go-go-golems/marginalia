// How a document can be folded: each block with the headings that it is under.
import { slug } from '../text/html.ts';
import type { Block } from '../text/markdown.ts';

export interface Part {
  block: Block;
  slug?: string; // of a heading
  fold?: string; // what a heading folds
  under: string[]; // the folds that hide it
}
// Neighbouring blocks for the same facet are one piece, which can be folded, too.
export interface Piece {
  only?: string;
  fold: string;
  under: string[];
  parts: Part[];
}
export function pieces(blocks: Block[], path: string): Piece[] {
  const out: Piece[] = [],
    used = new Map<string, number>();
  let open: { level: number; fold: string }[] = [];
  for (const block of blocks) {
    const level = +(/^h(\d)$/.exec(block.kind)?.[1] ?? 0);
    if (level) open = open.filter(o => o.level < level);
    const under = open.map(o => o.fold);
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
    const part: Part = {
      block,
      under: block.only ? [piece.fold, ...under] : under,
    };
    if (level) {
      part.slug = slug(block.text);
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
