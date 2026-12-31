// What there is in the repository, for everything that makes links: files, texts
// with an address of their own, the earlier project, and the glossary.
import type {
  Brief,
  Collection,
  Config,
  Entry,
  Folder,
  Folders,
  Meaning,
  OwnLinks,
  Text,
  TextList,
} from '../api/types.ts';

// Files finds a file by the end of its path without looking at all of them.
export class Files {
  readonly all: readonly string[];
  private readonly set: Set<string>;
  private readonly named = new Map<string, string[]>();
  constructor(all: readonly string[]) {
    this.all = all;
    this.set = new Set(all);
    for (const p of all) {
      const n = p.slice(p.lastIndexOf('/') + 1),
        some = this.named.get(n);
      if (some) some.push(p);
      else this.named.set(n, [p]);
    }
  }
  has(p: string) {
    return this.set.has(p);
  }
  // those whose path ends with "end", which begins with a slash
  ending(end: string) {
    const n = end.slice(end.lastIndexOf('/') + 1);
    return (this.named.get(n) ?? []).filter(p => p.endsWith(end));
  }
}

// "lab" for the milestones lab-01, lab-02 and so on
const milestoneWord = (prefix: string) => prefix.replace(/\W+$/, '');
export const milestoneName = (w: World, tag: string) => {
  const n = tag.slice(w.config.milestone.length);
  return /^\d+$/.test(n) ? `${milestoneWord(w.config.milestone)} ${+n}` : tag;
};

export interface World {
  config: Config;
  files: Files;
  old: Files;
  prefix: string; // of the earlier project's paths: "devloop/"
  urls: Map<string, string>; // path -> address, for texts with their own
  paths: Map<string, string>; // and back
  texts: Map<string, { of: Collection; text: Text }>;
  words: Map<string, string>; // each spelling in the glossary -> its entry
  lists: List[]; // those that can have folders
}
interface List {
  name: string;
  address: string;
  below: string; // the beginning of the addresses of its folders
  folders: Folder[];
}

export const listURL = (c: Collection) => c.address;

export function makeWorld(
  config: Config,
  files: string[],
  old: string[],
  lists: TextList[],
  folders: Record<string, Folders> = {},
): World {
  const w: World = {
    config,
    files: new Files(files),
    old: new Files(old),
    prefix: config.earlier ? config.earlier.name + '/' : '\0',
    urls: new Map(),
    paths: new Map(),
    texts: new Map(),
    words: new Map(),
    lists: [
      { name: 'Tickets', address: '/tickets', below: '/tickets' },
      ...lists,
    ].map(({ name, address, below }) => ({
      name,
      address,
      below,
      folders: folders[address]?.folders ?? [],
    })),
  };
  for (const c of lists) {
    const first = milestoneWord(c.milestone);
    for (const t of c.texts) {
      w.texts.set(t.path, { of: c, text: t });
      if (!first) continue;
      const url = `/${first}/${encodeURIComponent(t.slug)}`;
      w.urls.set(t.path, url);
      w.paths.set(url, t.path);
    }
  }
  for (const [k, e] of Object.entries(config.glossary))
    for (const s of [k, ...(e.also ?? [])]) w.words.set(s, k);
  return w;
}

// the glossary's entry for a word: a register, or an instruction
export const word = (w: World, s: string) => {
  const k = w.words.get(s);
  return k && !w.config.glossary[k]!.instruction ? k : '';
};
export const instruction = (w: World, s: string) => {
  const k = w.words.get(s);
  return k && w.config.glossary[k]!.instruction ? k : '';
};
export const entry = (w: World, k: string): Entry | undefined =>
  w.config.glossary[k];

export const isOld = (w: World, p: string) => p.startsWith(w.prefix);
export const speaksOfOld = (w: World, text: string) =>
  !!w.config.earlier &&
  text.toLowerCase().includes(w.config.earlier.name.toLowerCase());

// The list that the address of a folder belongs to, and the way down to it. If the
// folder is gone, the way ends at the last one that is there.
export function folderAt(w: World, to: string) {
  const list = w.lists.find(l => to.startsWith(l.below + '/'));
  if (!list) return null;
  const way: Folder[] = [];
  for (let some: Folder[] | undefined = list.folders; some;) {
    const next: Folder | undefined = some.find(f =>
      (to + '/').startsWith(f.to + '/'),
    );
    if (next) way.push(next);
    some = next?.folders;
  }
  return { list, way };
}

// ---- addresses
type Line = number | string | null | undefined;
const enc = (p: string) => p.split('/').map(encodeURIComponent).join('/');
const lineHash = (a: Line, b: Line) =>
  a ? `#L${a}${b && +b !== +a ? '-' + b : ''}` : '';
const asOf = (w: World, at: string | undefined, path: string) =>
  at && !isOld(w, path) ? '?at=' + at : '';
// a file as it is, line by line
export const rawURL = (w: World, p: string, a?: Line, b?: Line, at?: string) =>
  '/src/' + enc(p) + asOf(w, at, p) + lineHash(a, b);
// Whether a file is a text to read. HTML is one only in a collection.
export const isText = (w: World, p: string) =>
  (p.endsWith('.md') && !isOld(w, p)) || w.texts.has(p);
// the page for a file: a text of a collection, a document to read, or source
export const srcURL = (
  w: World,
  p: string,
  a?: Line,
  b?: Line,
  at?: string,
) => {
  const own = w.urls.get(p);
  if (own) return own + lineHash(a, b);
  if (isText(w, p)) return '/doc/' + enc(p) + lineHash(a, b);
  return rawURL(w, p, a, b, at);
};
export const nameURL = (w: World, n: Brief, at?: string) =>
  '/name/' + enc(n.id) + asOf(w, at, n.path);

// Where a text comes from, and what its words mean.
export interface Context {
  world: World;
  path?: string; // the file it is in
  at?: string; // the milestone whose source it talks about
  files?: Files; // the files of that milestone
  meaning?: Meaning; // names of our source
  own?: OwnLinks; // words for which the script has a rule
  old?: Meaning; // names that only the earlier project has
}
