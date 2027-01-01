// The words of .marginalia.js, of .marginalia.d and of a script for marginalia run, for an
// editor. Made by: marginalia types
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
  /** What .records(name, …) of the site finds in the texts */
  export function records(name: string): Query<Recorded>;
  /** What the source in these files defines, such as "pkg/*.go" */
  export function symbols(files: string): Query<SourceSymbol>;
  /** Something that a reader can set on a page: c.params.name has its value */
  export function param(name: string, how: How<ParamBuilder>): Param;
  /** Words of your own for some builders: .use(…) adds them */
  export function fragment(name: string, kinds: FragmentWords): Fragment;
  /** Parts of a description that other repositories can use, too. They count where the
   *  repository says nothing itself */
  export function pack(name: string, how: How<PackBuilder>): Pack;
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
  export type Keys = Key | readonly Key[];
  type Compare<T> = (a: T, b: T) => number;
  export type Entry = Ticket | Text | SourceSymbol | Recorded;
  export interface Param {
    readonly name: string;
  }
  export interface Fragment {
    readonly fragment: string;
  }
  export interface PackPart {
    readonly pack: string;
  }
  /** With () all of it, and each part by its name */
  export type Pack<Parts extends string = string> = (() => PackPart) & {
    readonly [P in Parts]: PackPart;
  };
  export interface Doc {
    /** Markdown */
    text?: string;
    example?: string;
    /** a file of the repository, or an address */
    see?: string;
  }
  /** What a rule can say about a line in a list */
  export interface Line {
    to?: string | Entry | Section | null;
    title?: unknown;
    side?: unknown;
    about?: unknown;
  }
  /** A line in the window for searching: it leads somewhere, or copies a text */
  export interface SearchLine extends Line {
    /** what goes to the clipboard, in place of an address */
    copy?: string;
    /** what opens beside it */
    beside?: string | Entry;
    /** other words by which it is found: a text, or several */
    words?: unknown;
  }
  type Found = Entry | SearchLine;
  /** What a rule for records gives for a document. What is nothing is left out */
  export type RecordLines = readonly (
    RecordLine | null | undefined | false | ''
  )[];
  /** One of them. Other names are your own */
  export interface RecordLine {
    title: unknown;
    /** an address, a section, or the number of a line. Without it, the record leads to its document */
    to?: string | number | Entry | Section | Alone | null;
    side?: unknown;
    about?: unknown;
    /** such as 2026-12-31; without it, that of the document or of its ticket */
    date?: string | null;
    [own: string]: unknown;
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
  /** The values of each field, which .field(…) of the site has made. A list can be empty */
  export type Fields = Readonly<Record<string, readonly string[]>>;
  /*entries*/
  /** A document for rules that are asked again only when its file changes. Its ticket can
   *  change without it */
  export interface Alone extends Omit<Document, 'ticket' | 'fields'> {
    /** the whole file. Of an HTML text, it has one line for each block */
    text: string;
  }
  /** One of the records, as other rules get it */
  export interface Recorded {
    title: string;
    to: string;
    date: string;
    path: string;
    ticket: Ticket | null;
    fields: Fields;
    /** what else the rule gives */
    [own: string]: any;
  }
  /** What a field can be of, beside the records of a script */
  export interface Fielded {
    ticket: Ticket;
    text: Alone;
  }
  /** What a card can be for */
  export interface Things {
    symbol: SourceSymbol;
    word: Word;
    file: File;
    text: Document;
    ticket: Ticket;
    commit: Commit;
  }

  /** What a search can be for */
  export interface Finds {
    page: { to: string; title: string; side: string };
    ticket: Ticket;
    text: Text;
    symbol: SourceSymbol;
    file: File;
    commit: Pick<Commit, 'id' | 'subject' | 'date'>;
    /** the text in which a place is found */
    passage: Text;
  }

  // ---- the words
  /*builders*/
}

/** Folders, cards and more for the tickets of docmgr: s => s.use(docmgr()) */
declare module 'marginalia/docmgr' {
  import { Pack } from 'marginalia';
  const docmgr: Pack</*parts*/ string>;
  export = docmgr;
}

/** Only for a script that a person starts: marginalia run FILE */
declare module 'marginalia/live' {
  import { Query, SiteBuilder, SourceSymbol } from 'marginalia';

  /** Opens the repository of a folder, or of the present one; site takes the place of its settings */
  export function open(folder?: string, site?: SiteBuilder): Repository;
  /** What stands after the file: marginalia run FILE -- one two */
  export const args: readonly string[];

  export interface Repository {
    readonly title: string;
    readonly root: string;
    readonly comments: Comments;
    /** Begins a comment on a line, or on [first, last] */
    ask(path: string, lines: number | [number, number], text: string): Comment;
    /** Says on the page what the LLM does now, the present task first; nothing: it is idle */
    doing(...tasks: string[]): void;
    /** The entries of a query: get(tickets().where(t => t.open > 0)) */
    get<T>(query: Query<T>): T[];
    readonly symbols: {
      /** The names of the source that fit a text, the best first */
      find(text: string): SourceSymbol[];
    };
    /** What Ctrl-K finds, the best first; kind: only such, for example "ticket" */
    search(typed: string, options?: { kind?: string }): Hit[];
    /** What leads nowhere, as marginalia check */
    check(options?: { paths?: string[]; tickets?: boolean }): Finding[];
    /** A file of the repository, now or at a tag */
    read(path: string, tag?: string): string;
    /** Calls a function for each comment that waits, once for each new message, after the last line */
    on(what: 'comment', f: (c: Comment) => unknown): this;
    /** Serves the page after the last line, on port 8767 if there is no other */
    serve(options?: { port?: number; network?: string[] }): this;
  }
  /** It has an address, or a text to copy */
  export interface Hit {
    readonly kind: string;
    readonly title: string;
    readonly to: string | null;
    readonly side: string | null;
    readonly about: string | null;
    readonly copy: string | null;
    readonly beside: string | null;
  }
  export interface Comments {
    /** Those that wait for an answer, the oldest first */
    waiting(): Comment[];
    /** The same, but waits until there is one, or until the seconds are over */
    wait(options?: { seconds?: number; within?: string | string[] }): Comment[];
    get(id: string): Comment;
    all(options?: { state?: State; path?: string }): Comment[];
  }
  export type State = /*states*/ string;
  export interface Comment {
    readonly id: string;
    readonly state: State;
    /** what it is on; null: not on a file */
    readonly path: string | null;
    /** where the lines are now; null: on the whole file */
    readonly line: number | null;
    readonly end: number | null;
    /** false: the lines have changed since */
    readonly exact: boolean;
    /** the lines as they were */
    readonly quote: string[];
    readonly selected: string | null;
    readonly url: string | null;
    readonly title: string | null;
    /** of the last message */
    readonly text: string;
    readonly name: string | null;
    readonly when: string;
    readonly messages: Message[];
    /** Answers as the LLM, in Markdown */
    reply(text: string): Comment;
    resolve(): Comment;
  }
  export interface Message {
    readonly by: 'reader' | 'llm';
    readonly name: string | null;
    readonly text: string;
    readonly when: string;
    /** false: for the other people, and not for the LLM */
    readonly ask: boolean;
  }
  export interface Finding {
    kind: string;
    path: string;
    line: number;
    written: string;
    problem: string;
  }
}
