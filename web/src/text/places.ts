// Where some words stand in a text, and which of these places is meant.
export type Nth = [which: number, of: number]; // from 1
export type Place = [from: number, to: number]; // as in text.slice(from, to)

export const LONGEST = 2000; // characters of chosen words; the server keeps no more

const isSpace = (c: string) => /\s/.test(c);
// White space of any kind and length is one space: a paragraph is the same when its lines
// are broken at other words. at: where each character was before, and where the text ended.
function plain(text: string) {
  const at: number[] = [];
  let out = '';
  for (let i = 0; i < text.length; i++) {
    const space = isSpace(text[i]!);
    if (space && out.endsWith(' ')) continue;
    out += space ? ' ' : text[i]!;
    at.push(i);
  }
  return { out, at };
}

export function places(text: string, words: string): Place[] {
  const { out, at } = plain(text),
    some = plain(words).out.trim(),
    all: Place[] = [];
  if (some)
    for (let i = out.indexOf(some); i >= 0; i = out.indexOf(some, i + 1))
      all.push([at[i]!, at[i + some.length - 1]! + 1]);
  return all;
}

// Nothing is better than the wrong one. So if the number of places is not what it was, or
// nobody has counted and there are several, it is none.
export const choose = (all: Place[], nth: Nth | null | undefined) => {
  const [k, n] = nth ?? [1, 1];
  return all.length === n ? (all[k - 1] ?? null) : null;
};

export interface Chosen {
  sel: string;
  nth?: Nth;
}
// What is saved of a selection: its words, and which of their places it is.
export function chosen(text: string, [from, to]: Place): Chosen | null {
  const before = /^\s*/.exec(text.slice(from, to))![0].length,
    begin = from + before,
    sel = [...text.slice(begin, to)].slice(0, LONGEST).join('').trim(),
    all = places(text, sel),
    k = all.findIndex(p => p[0] === begin);
  if (!sel) return null;
  return k < 0 ? { sel } : { sel, nth: [k + 1, all.length] };
}
