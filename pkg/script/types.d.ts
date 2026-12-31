// The words of .marginalia.js and .marginalia.d, for an editor. Made by: marginalia types
// Write this above a script:
//   // @ts-check
//   /// <reference path="./marginalia.d.ts" />
declare module 'marginalia' {
  /** Begins the description of a repository: module.exports = site("…") */
  export function site(title: string): SiteBuilder;
  /** A part of it, as a file in .marginalia.d gives one: s => s.page("…", …) */
  export type Part = (s: SiteBuilder) => unknown;

  /** All tickets */
  export function tickets(): Query<Ticket>;
  /** The texts of one collection, or of all */
  export function texts(collection?: string): Query<Text>;
  /** What the source in these files defines, such as "pkg/*.go" */
  export function symbols(files: string): Query<SourceSymbol>;
  /** Something that a reader can set on a page: c.params.name has its value */
  export function param(name: string, how: How<ParamBuilder>): Param;
  /** Words of your own for some builders: .use(…) adds them */
  export function fragment(name: string, kinds: FragmentWords): Fragment;
  /** Which folder an entry belongs to */
  export const by: {
    year(x: { date: string }): string;
    month(x: { date: string }): string;
    day(x: { date: string }): string;
    status(x: { status: string }): string;
    topic(x: { topics: string[] }): string[];
    /** GOJA of GOJA-069 */
    prefix(x: { id: string }): string | undefined;
  };
  /** All words, each with a sentence about it */
  export function words(): Record<string, Record<string, string>>;

  type First<F> = F extends (first: infer A, ...rest: any[]) => any ? A : never;
  /** A function that gets the builder, or an object with a value for each word */
  export type How<B> =
    ((b: B) => unknown) | { [Word in keyof B]?: First<B[Word]> };
  type Key = string | number | null | undefined;
  /** The name of a folder, or of several */
  export type Keys = Key | Key[];
  type Compare<T> = (a: T, b: T) => number;
  export type Entry = Ticket | Text | SourceSymbol;
  export interface Param {
    readonly name: string;
  }
  export interface Fragment {
    readonly fragment: string;
  }
  export interface Doc {
    /** Markdown */
    text?: string;
    example?: string;
    /** a file of the repository, or an address */
    see?: string;
  }
  /** What a rule can say about a line in a list */
  export interface Line {
    to?: string | Entry | null;
    title?: unknown;
    side?: unknown;
    about?: unknown;
  }
  export interface Context {
    /** what the reader has set */
    params: Record<string, any>;
    /** such as 2026-12-31 */
    today: string;
    /** in a card: the text with the link */
    from?: string;
    /** the entries of a query */
    get<E>(query: Query<E>): E[];
  }
  export interface Repo {
    ticket(id: string | ((t: Ticket) => unknown)): Ticket | null;
    text(path: string | ((t: Text) => unknown)): Text | null;
    symbol(name: string): SourceSymbol | null;
  }

  // ---- what the rules get
  /*entries*/
  /** What a card can be for */
  export interface Things {
    symbol: SourceSymbol;
    word: Word;
    file: File;
    text: Text;
    ticket: Ticket;
    commit: Commit;
  }

  // ---- the words
  /*builders*/
}
