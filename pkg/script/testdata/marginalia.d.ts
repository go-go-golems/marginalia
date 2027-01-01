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
  export interface Ticket {
    path: string;
    id: string;
    title: string;
    status: string;
    date: string;
    topics: string[];
    about: string;
    open: number;
    done: number;
    fields: Fields;
  }
  export interface Text {
    path: string;
    title: string;
    about: string;
    date: string;
    tag: string;
    words: number;
    collection: string;
    ticket: Ticket | null;
    fields: Fields;
  }
  export interface SourceSymbol {
    id: string;
    name: string;
    kind: string;
    path: string;
    line: number;
    about: string;
  }
  export interface File {
    path: string;
    name: string;
    title: string;
    front: Record<string, any>;
    ticket: Ticket | null;
    fields: Fields;
  }
  export interface Document {
    path: string;
    title: string;
    about: string;
    date: string;
    tag: string;
    words: number;
    collection: string;
    ticket: Ticket | null;
    name: string;
    front: Record<string, any>;
    sections: Section[];
    fields: Fields;
  }
  export interface Section {
    title: string;
    level: number;
    line: number;
    words: number;
    text: string;
  }
  export interface Word {
    word: string;
    about: string;
    url: string;
    from: string;
  }
  export interface Commit {
    id: string;
    subject: string;
    date: string;
    about: string;
    files: number;
  }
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
  export interface SiteBuilder {
    /** a sentence for the first page */
    lead(text: string): this;
    /** the text that explains how to work */
    guide(text: string): this;
    /** the folder of comments.db */
    data(text: string): this;
    /** a set of texts */
    collection(name: string, how?: How<CollectionBuilder>): this;
    /** how the tickets are shown */
    tickets(how: How<TicketsBuilder>): this;
    /** which code there is, and whose names are known */
    source(how: How<SourceBuilder>): this;
    /** who tells what the names in some files mean; .names() alone: nobody */
    names(files?: string, how?: How<NamesBuilder>): this;
    /** a kind of reader, for whom a part of a text can be */
    facet(id: string, label?: string): this;
    /** a second repository, only on this computer: its name and its path */
    earlier(name: string, path: string): this;
    /** a file with words that lead to a manual */
    glossary(text: string): this;
    /** the file that tells clang how to read C */
    compileCommands(path: string): this;
    /** the folder of a studio */
    studio(text: string): this;
    /** for the command marginalia check */
    check(how: How<CheckBuilder>): this;
    /** a page of your own, in the bar */
    page(name: string, how?: How<PageBuilder>): this;
    /** words in a text that lead somewhere */
    link(name: string, how?: How<LinkBuilder>): this;
    /** what appears when the pointer rests on a link: for symbol, word, file, text, ticket, commit, or for the name of a link or a view */
    card<K extends keyof Things | (string & {})>(kind: K, how: How<CardBuilder<K extends keyof Things ? Things[K] : any>>): this;
    /** how documents of one kind are shown */
    view(name: string, how?: How<ViewBuilder>): this;
    /** something that can be typed as name:value, and read as x.fields.name: for ticket, text, or the name of records. What belongs to a ticket or a text has its fields, too */
    field<K extends keyof Fielded | (string & {})>(name: string, of: K, value: (x: K extends keyof Fielded ? Fielded[K] : any) => unknown): this;
    /** things inside of texts, each with a title and an address: their name, patterns for the files, and a function that finds them in a document */
    records(name: string, files: string | string[], find: (document: Alone) => RecordLines | null | undefined): this;
    /** what Ctrl-K finds and what comes first: for page, ticket, text, symbol, file, commit, passage, or a kind of your own */
    search<K extends keyof Finds | (string & {})>(kind: K, how: How<SearchBuilder<K extends keyof Finds ? Finds[K] : any>>): this;
    /** how files are named in the list at the left */
    sidebar(how: How<SidebarBuilder>): this;
    /** a function that gets this builder, or a fragment, or a pack or parts of one */
    use(...parts: (((b: this) => unknown) | Fragment | Pack | PackPart)[]): this;
  }
  export interface CollectionBuilder<T = Text> {
    /** patterns, in the order that the texts have */
    files(...patterns: (string | string[])[]): this;
    /** what one of them is called: Lab gives "Lab 2" */
    one(text: string): this;
    /** a sentence; it also gives a page of its own */
    about(text: string): this;
    /** shown one by one on the first page */
    home(yes?: boolean): this;
    /** text 02 belongs to the tag of this and 02 */
    milestone(text: string): this;
    /** only for this kind of reader */
    facet(text: string): this;
    /** a style sheet for the drawings in HTML texts */
    style(text: string): this;
    /** one more level of folders: to which one, or to which ones, an entry belongs */
    folders(by: (entry: T, above: string[]) => Keys, how?: How<FolderBuilder<T>>): this;
    /** newest, oldest, name, or a function that compares two entries */
    order(order: 'newest' | 'oldest' | 'name' | Compare<T>): this;
    /** which entries are shown there */
    where(fits: (entry: T) => unknown): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface TicketsBuilder<T = Ticket> {
    /** one more level of folders: to which one, or to which ones, an entry belongs */
    folders(by: (entry: T, above: string[]) => Keys, how?: How<FolderBuilder<T>>): this;
    /** newest, oldest, name, or a function that compares two entries */
    order(order: 'newest' | 'oldest' | 'name' | Compare<T>): this;
    /** which entries are shown there */
    where(fits: (entry: T) => unknown): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface FolderBuilder<T> {
    /** what the page calls it, from its key */
    title(title: (key: string) => unknown): this;
    /** a sentence below its title, from its key and its entries */
    about(about: (key: string, entries: T[]) => unknown): this;
    /** name, newest, size, or a function that compares two keys */
    order(order: 'name' | 'newest' | 'size' | Compare<string>): this;
    /** only where there are more than so many entries */
    above(count: number): this;
    /** the name for entries that belong to no folder */
    rest(text: string): this;
    /** a level inside of this one */
    folders(by: (entry: T, above: string[]) => Keys, how?: How<FolderBuilder<T>>): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface SourceBuilder {
    /** folders that come first in the list of files */
    first(...texts: (string | string[])[]): this;
    /** folders that the texts are not about, such as tools */
    apart(...texts: (string | string[])[]): this;
    /** our own code: only its names are known */
    only(...texts: (string | string[])[]): this;
    /** other people's code; without words: none */
    without(...texts: (string | string[])[]): this;
    /** which symbol a word in a text means: a function that gives one of them */
    choose(choose: (word: string, all: SourceSymbol[], text: string) => SourceSymbol | null | undefined): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface NamesBuilder {
    /** clang, go, scip or lines */
    use(text: string): this;
    /** a program and its words, for scip and lines */
    command(...texts: (string | string[])[]): this;
  }
  export interface CheckBuilder {
    /** texts that tell what was true at their time */
    without(...texts: (string | string[])[]): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface PageBuilder<Given extends unknown[] = [c: Context]> {
    /** its address, such as /security */
    at(address: string): this;
    /** a sentence below its title */
    about(text: string): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** something that a reader can set */
    param(param: Param): this;
    /** Markdown, or a function that makes it */
    text(markdown: string | ((...given: Given) => unknown)): this;
    /** a line for each entry; a function can say what is in the line */
    list<E>(query: Query<E>, line?: (entry: E, c: Context) => Line | null | undefined): this;
    /** a row for each entry: the title of each column, and what is in it */
    table<E>(query: Query<E>, columns: Record<string, (entry: E, c: Context) => unknown>): this;
    /** the entries in folders, with as many levels as wanted */
    folders<E>(query: Query<E>, by: (entry: E, above: string[]) => Keys, how?: How<FolderBuilder<E>>): this;
    /** a part with a title and blocks of its own */
    section(title: string, how: How<SectionBuilder<Given>>): this;
    /** a name and a value in each line; without a value there is no line. A function can give all of them, such as x => x.fields */
    facts(facts: Record<string, string | ((...given: Given) => unknown)> | ((...given: Given) => Readonly<Record<string, unknown>>)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface SectionBuilder<Given extends unknown[]> {
    /** Markdown, or a function that makes it */
    text(markdown: string | ((...given: Given) => unknown)): this;
    /** a line for each entry; a function can say what is in the line */
    list<E>(query: Query<E>, line?: (entry: E, c: Context) => Line | null | undefined): this;
    /** a row for each entry: the title of each column, and what is in it */
    table<E>(query: Query<E>, columns: Record<string, (entry: E, c: Context) => unknown>): this;
    /** the entries in folders, with as many levels as wanted */
    folders<E>(query: Query<E>, by: (entry: E, above: string[]) => Keys, how?: How<FolderBuilder<E>>): this;
    /** a part with a title and blocks of its own */
    section(title: string, how: How<SectionBuilder<Given>>): this;
    /** a name and a value in each line; without a value there is no line. A function can give all of them, such as x => x.fields */
    facts(facts: Record<string, string | ((...given: Given) => unknown)> | ((...given: Given) => Readonly<Record<string, unknown>>)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface CardBuilder<T, Given extends unknown[] = [thing: T, c: Context]> {
    /** only for these; the first card that fits is used */
    where(fits: (thing: T, c: Context) => unknown): this;
    /** what Marginalia shows by itself */
    own(): this;
    /** Markdown, or a function that makes it */
    text(markdown: string | ((...given: Given) => unknown)): this;
    /** a line for each entry; a function can say what is in the line */
    list<E>(query: Query<E>, line?: (entry: E, c: Context) => Line | null | undefined): this;
    /** a row for each entry: the title of each column, and what is in it */
    table<E>(query: Query<E>, columns: Record<string, (entry: E, c: Context) => unknown>): this;
    /** the entries in folders, with as many levels as wanted */
    folders<E>(query: Query<E>, by: (entry: E, above: string[]) => Keys, how?: How<FolderBuilder<E>>): this;
    /** a part with a title and blocks of its own */
    section(title: string, how: How<SectionBuilder<Given>>): this;
    /** a name and a value in each line; without a value there is no line. A function can give all of them, such as x => x.fields */
    facts(facts: Record<string, string | ((...given: Given) => unknown)> | ((...given: Given) => Readonly<Record<string, unknown>>)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface ViewBuilder {
    /** patterns for these documents */
    files(...texts: (string | string[])[]): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** what stands above the text */
    head(how: How<HeadBuilder>): this;
    /** what happens to the sections whose title fits a pattern */
    section(title: RegExp | string, how: How<PartBuilder>): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface HeadBuilder<Given extends unknown[] = [document: Document, c: Context]> {
    /** the usual line with ticket and date */
    own(): this;
    /** Markdown, or a function that makes it */
    text(markdown: string | ((...given: Given) => unknown)): this;
    /** a line for each entry; a function can say what is in the line */
    list<E>(query: Query<E>, line?: (entry: E, c: Context) => Line | null | undefined): this;
    /** a row for each entry: the title of each column, and what is in it */
    table<E>(query: Query<E>, columns: Record<string, (entry: E, c: Context) => unknown>): this;
    /** the entries in folders, with as many levels as wanted */
    folders<E>(query: Query<E>, by: (entry: E, above: string[]) => Keys, how?: How<FolderBuilder<E>>): this;
    /** a part with a title and blocks of its own */
    section(title: string, how: How<SectionBuilder<Given>>): this;
    /** a name and a value in each line; without a value there is no line. A function can give all of them, such as x => x.fields */
    facts(facts: Record<string, string | ((...given: Given) => unknown)> | ((...given: Given) => Readonly<Record<string, unknown>>)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface PartBuilder {
    /** newest, or a function that compares two; other sections stay */
    order(order?: 'newest' | Compare<Section>): this;
    /** closed at first: all of them, or those for which a function says so */
    fold(fold?: (section: Section, all: Section[]) => unknown): this;
    /** left out, and a line says so: all, or as a function says */
    hide(hide?: (section: Section, all: Section[]) => unknown): this;
    /** a sentence below the title */
    about(about: string | ((section: Section, all: Section[]) => unknown)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface SearchBuilder<T> {
    /** a line of your own: its title, and an address or what else there is to say */
    entry(title: string, line: string | SearchLine): this;
    /** the entries of a query; a function can say what is in the line */
    entries<E>(query: Query<E>, line?: (entry: E, c: Context) => SearchLine | null | undefined): this;
    /** asked for each typed letter: it gives a line, an entry, several or nothing; they come first */
    answer(answer: (typed: string, c: Context) => Found | Found[] | false | null | undefined): this;
    /** its lines are also there before anything is typed */
    start(): this;
    /** only these are found */
    where(fits: (entry: T, c: Context) => unknown): this;
    /** how much it counts: 1 is usual, and more comes first */
    rank(rank: (entry: T, c: Context) => number): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface LinkBuilder {
    /** which words: a pattern such as /RFC \d+/, or exactly this text */
    match(words: RegExp | string): this;
    /** where they lead: an address or an entry; nothing makes no link */
    to(to: string | ((match: RegExpExecArray, repo: Repo) => string | Entry | null | undefined)): this;
    /** what appears when the pointer rests on them */
    hint(hint: string | ((match: RegExpExecArray, found: any) => unknown)): this;
    /** marginalia check reports words that lead nowhere */
    must(): this;
    /** only in these files */
    within(...texts: (string | string[])[]): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface ParamBuilder {
    /** a number from … to …, in steps of … */
    range(from: number, to: number, step?: number): this;
    /** one of these texts */
    choice(...texts: (string | string[])[]): this;
    /** yes or no */
    toggle(): this;
    /** one of the values of a field, or at first none, which is an empty text */
    field(name: string): this;
    /** what stands beside it */
    label(text: string): this;
    /** explains it to the readers: a text, or an object with text, example and see */
    doc(doc: string | Doc | ((c: Context) => string | Doc)): this;
    /** its value until a reader sets another */
    start(value: number | string | boolean): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface SidebarBuilder {
    /** files that fit a pattern; the first rule that fits counts */
    file(pattern: string, how: How<FileBuilder>): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface PackBuilder {
    /** one of its parts: a name, a sentence about it, and a function that gets the site */
    part(name: string, about: string, describe: Part): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface FileBuilder {
    /** what stands there in place of its name */
    label(label: string | ((file: File) => unknown)): this;
    /** a short text in small letters at the right */
    side(side: string | ((file: File) => unknown)): this;
    /** a function that gets this builder, or a fragment */
    use(...parts: (((b: this) => unknown) | Fragment)[]): this;
  }
  export interface Query<T> {
    /** only these entries */
    where(fits: (entry: T, c: Context) => unknown): Query<T>;
    /** newest, oldest, name, or a function that compares two entries */
    order(order: 'newest' | 'oldest' | 'name' | Compare<T>): Query<T>;
    /** the newest first */
    newest(): Query<T>;
    /** only the first ones: how many, or a function that says it */
    take(count: number | ((c: Context) => number)): Query<T>;
  }
  export interface FragmentWords {
    site?: Record<string, (b: SiteBuilder, ...args: any[]) => unknown>;
    collection?: Record<string, (b: CollectionBuilder, ...args: any[]) => unknown>;
    tickets?: Record<string, (b: TicketsBuilder, ...args: any[]) => unknown>;
    folder?: Record<string, (b: FolderBuilder<any>, ...args: any[]) => unknown>;
    source?: Record<string, (b: SourceBuilder, ...args: any[]) => unknown>;
    names?: Record<string, (b: NamesBuilder, ...args: any[]) => unknown>;
    check?: Record<string, (b: CheckBuilder, ...args: any[]) => unknown>;
    page?: Record<string, (b: PageBuilder, ...args: any[]) => unknown>;
    section?: Record<string, (b: SectionBuilder<any>, ...args: any[]) => unknown>;
    card?: Record<string, (b: CardBuilder<any>, ...args: any[]) => unknown>;
    view?: Record<string, (b: ViewBuilder, ...args: any[]) => unknown>;
    head?: Record<string, (b: HeadBuilder, ...args: any[]) => unknown>;
    part?: Record<string, (b: PartBuilder, ...args: any[]) => unknown>;
    search?: Record<string, (b: SearchBuilder<any>, ...args: any[]) => unknown>;
    link?: Record<string, (b: LinkBuilder, ...args: any[]) => unknown>;
    param?: Record<string, (b: ParamBuilder, ...args: any[]) => unknown>;
    sidebar?: Record<string, (b: SidebarBuilder, ...args: any[]) => unknown>;
    pack?: Record<string, (b: PackBuilder, ...args: any[]) => unknown>;
    file?: Record<string, (b: FileBuilder, ...args: any[]) => unknown>;
  }
}

/** Folders, cards and more for the tickets of docmgr: s => s.use(docmgr()) */
declare module 'marginalia/docmgr' {
  import { Pack } from 'marginalia';
  const docmgr: Pack<'tickets' | 'links' | 'cards' | 'diary' | 'files' | 'now' | 'records'>;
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
  export type State = 'waiting' | 'answered' | 'among people' | 'resolved';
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
