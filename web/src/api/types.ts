// What the server sends. pkg/server has the same in Go.

import type { Block } from '../text/markdown.ts';
import type { Nth } from '../text/places.ts';

export interface Collection {
  name: string;
  one: string; // "Lab": the tab of its second text says "Lab 2"
  files: string;
  about: string;
  facet: string;
  milestone: string; // "lab-": its second text belongs to the tag lab-02
  home: boolean;
  address: string;
  below: string; // the beginning of the addresses of its folders
}
export interface Entry {
  url: string;
  about: string;
  from: string;
  also?: string[];
  instruction?: boolean;
}
export interface Config {
  title: string;
  lead: string;
  guide: string;
  collections: Collection[];
  source: { first: string[] | null; apart: string[] | null };
  facets: { id: string; label: string }[] | null;
  earlier: { name: string } | null;
  milestone: string;
  glossary: Record<string, Entry>;
  studio: boolean; // there are pages of an art direction studio
  pages: { title: string; address: string }[]; // that a script describes
  cards: string[]; // for which the script has cards
  docs: string[]; // what it explains: "page Security"
  // why changes of the script do not count
  problems: { about: string; text?: string }[];
}

export interface Person {
  id: string;
  name: string;
  colour: number;
}
// what a thread is on: a file, a page of ours, or nothing special
export interface Whereabouts {
  path: string | null;
  url: string | null;
  title: string | null;
}
export interface State {
  tree: string; // changes with the files, "comments" with the comments
  names: number; // changes when the server knows more about names
  comments: string;
  studio: string; // changes when somebody works in the studio
  app: string; // changes with the page itself
  watching: boolean;
  doing: string[];
  files: string[];
  old: number;
  tags: string[];
  head: string;
  changed: Record<string, [number | string, number | string]>;
  threads: Record<string, [open: number, waiting: number]>;
  answers: (Whereabouts & { id: string; thread: string })[];
  queue: (Whereabouts & { id: string; text: string })[];
  waiting: number;
  me: Person | null;
}

export interface Text {
  slug: string;
  n: number | null;
  path: string;
  title: string;
  about: string;
  date: string;
  tag: string;
  words: number;
}
export interface Doc {
  path: string;
  title: string;
  kind: string;
  about: string;
  words: number;
}
export interface Step {
  n: number;
  title: string;
  path: string;
  line: number;
  about: string;
}
export interface Ticket {
  id: string;
  title: string;
  status: string;
  date: string;
  topics: string[];
  about: string;
  index: string; // the path of its index.md
  docs: Doc[];
  scripts: { path: string; about: string }[];
  sources: Doc[];
  related: Record<string, string>;
  steps: Step[];
  tasks: { done: boolean; text: string }[];
}
export interface LogEntry {
  id: string;
  subject: string;
  ts: string;
}
export type TextList = Collection & { texts: Text[] };
// Entries are paths: of a text, or of the index.md of a ticket.
export interface Folders {
  error?: string; // then the list has all of them
  folders?: Folder[];
  list?: string[];
}
export interface Folder extends Folders {
  title: string;
  about?: string;
  to: string; // its address
  n: number;
}
// ---- what a script describes: pkg/script/blocks.go has the same
export interface Line {
  to?: string;
  title: string;
  side?: string;
  about?: string;
}
export interface Shelf {
  rows?: Line[];
  folders?: Group[];
}
export interface Group extends Shelf {
  title: string;
  about?: string;
  n: number;
}
export interface PageBlock extends Shelf {
  kind:
    | 'text'
    | 'list'
    | 'table'
    | 'folders'
    | 'section'
    | 'facts'
    | 'mistake'
    | 'own' // on a card, what the page itself knows
    | 'part'; // and there, a place in an HTML text
  text?: string; // Markdown, or the message of a mistake
  title?: string; // of a section
  blocks?: PageBlock[];
  facts?: [name: string, value: string][];
  head?: string[]; // of a table
  body?: string[][];
  parts?: Block[];
}
// Something that a reader can set: with a range, with a choice, or yes or no.
export interface Param {
  name: string;
  label: string;
  range?: [min: number, max: number, step: number];
  choice?: string[];
  start: string | number | boolean;
  value: string | number | boolean;
}
export interface OwnPage {
  title: string;
  about: string;
  params: Param[];
  blocks: PageBlock[];
  meaning: Meaning;
  own: OwnLinks;
}
// how a script calls a file in the list at the left
export interface FileLabel {
  label?: string;
  side?: string;
}
export interface Work {
  collections: TextList[];
  tickets: Ticket[];
  log: LogEntry[];
  ahead: string[];
  dirty: number;
  folders: Record<string, Folders>; // by the address of the list
  labels: { names: Record<string, FileLabel>; problems: string[] }; // names: by path
}
export type Count = number | string; // of lines, or "-" for a picture
export interface Commit {
  id: string;
  when: string;
  subject: string;
  body: string;
  files: [path: string, added: Count, removed: Count, here: boolean][];
  cut: boolean;
  diff: string;
}

// one thing that the search has found: it has an address, or a text to copy
export interface Hit {
  kind: string;
  to?: string;
  title: string;
  side?: string;
  about?: string;
  copy?: string;
  beside?: string; // a second address
  fill?: string; // what is to stand in the field after this line was chosen
}
export interface Found {
  kinds: { name: string; title: string; n: number }[]; // n: of all, also those not in hits
  hits: Hit[]; // the best first
  words: string[]; // that stand in them, in small letters
  reading?: boolean; // not all texts were looked at yet
  problems: string[];
}

export interface Brief {
  id: string;
  name: string;
  kind: string;
  path: string;
  line: number;
}
export type Meaning = Record<string, Brief>;
// where words of a text lead, as the script of the repository says
export type OwnLinks = Record<
  string,
  { to: string; hint?: string; rule: string }
>;
export type Mention = [path: string, title: string, lines: number[]];
export interface Detail extends Brief {
  how: string;
  of: string;
  code: string;
  comments: [text: string, path: string, line: number][];
  also: [path: string, line: number][];
  callers: [Brief, number[]][];
  calls: Brief[];
  uses: [path: string, line: number, text: string, how: string, by: string][];
  at: string;
  mentions: Mention[];
}

export interface Message {
  id: number;
  author: string;
  text: string;
  ts: number;
  person: string | null;
  ask: boolean;
  name: string | null;
  colour: number | null;
  mine: boolean;
}
// a frame in a picture, as fractions of its width and height
export type Area = [x: number, y: number, w: number, h: number];
export interface Thread extends Whereabouts {
  id: string;
  kind: 'comment' | 'note';
  line: number | null;
  end: number | null;
  area: Area | null;
  cutout: boolean; // the server has kept what the area was like
  sel: string | null;
  nth: Nth | null; // which of several places with these words
  quote: string[] | null;
  resolved: boolean;
  waiting: boolean;
  ts: number;
  messages: Message[];
  meaning: Meaning;
  own: OwnLinks;
  // in a file: where its lines are now, and whether they or the picture are the same
  at?: number | null;
  to?: number | null;
  exact?: boolean;
}
export interface Hunk {
  at: number;
  n: number;
  old: string[];
}
export type Link = [line: number, column: number, name: number, here: number];
export type Change = [path: string, added: Count, removed: Count];
// How a script shows a document. Its sections are named by their first line.
export interface DocView {
  name: string;
  head: PageBlock[] | null; // above the text; null: as usual
  order?: number[]; // all sections, if some have changed places
  sections: Record<string, { fold?: boolean; hide?: boolean; about?: string }>;
}
export interface FileAnswer {
  path: string;
  full?: string; // where it lies, only for somebody at this computer
  at: string;
  stamp: string; // changes with the file
  text: string;
  threads: Thread[];
  hunks: Hunk[];
  mentions: Mention[];
  // a source file
  links?: Link[];
  names?: Brief[];
  outline?: Brief[];
  // a document
  tag?: string;
  blocks?: Block[]; // of an HTML text; Markdown is read here
  meaning?: Meaning;
  own?: OwnLinks;
  mistakes?: string[]; // in the rules for them, or in the view
  view?: DocView; // of the script
  old?: Meaning;
  files?: Change[]; // only a text that can have a milestone
  beside?: Change[];
}

export type Spot = [line: number, characters: number];
export interface Place {
  id: string;
  name: string;
  colour: number;
  window: string;
  path: string;
  at: string;
  point: Spot | null;
  from: Spot | null;
  to: Spot | null;
}

// ---- the studio. Its times are in milliseconds

export type WorkState = 'director' | 'works' | 'waits' | 'taken' | 'aside';
export interface Head {
  id: string;
  title: string;
  who: string; // the artist, in words
  persona: string;
  model: string;
  thinking: string;
  chapter: string;
  why: string;
  seconds: number;
  steps: number;
  started: number;
  ended: number;
  state: WorkState;
  sign: number; // when the last round or picture came
}
export interface Picture {
  file: string; // in the gallery
  name: string;
  view: string; // what it shows, also in other rounds; empty for a sheet
  sheet: boolean;
  w: number;
  h: number;
  at: number;
  text?: string;
}
export interface Round {
  key: string;
  n: number | null;
  at: number;
  note: string; // of the artist: what has changed
  next: string; // and what comes then
  said: string; // of the art director, for the owner
  verdict: string;
  follows: string;
  about: string;
  pictures: Picture[];
  sounds: { file: string; label: string }[];
}
export interface WorkCard extends Head {
  n: number;
  pictures: number;
  last: Picture | null;
  words: string;
  verdict: string;
  open: number;
}
export interface Task {
  id: number;
  project: string;
  title: string;
  text: string;
  why: string;
  state: string;
  persona: string;
  work: string;
  changed: number;
}
export interface Persona {
  id: string;
  name: string;
  profession: string;
  text: string;
  looks: string;
  hates: string;
  model: string;
  state: string;
}
export interface Chapter {
  id: string;
  name: string;
  sentence: string;
  state: string;
}
export interface Studio {
  there: boolean;
  changed: number; // when somebody has done something
  works: WorkCard[];
  latest: (Round & { work: string; title: string; more: number })[];
  projects: { id: string; title: string; why: string; state: string }[];
  tasks: Task[];
  personas: Persona[];
  chapters: Chapter[];
  events: {
    at: number;
    task: number;
    what: string;
    text: string;
    by: string;
  }[];
}
export interface StudioWork extends Head {
  rounds: Round[]; // in the order of time
  papers: { id: string; kind: string; title: string; at: number }[];
  decisions: { at: number; what: 'taken' | 'aside'; text: string }[];
  place: Chapter | null;
  tasks: Task[];
  threads: Thread[];
}
export interface Paper extends FileAnswer {
  url: string;
  title: string;
  work: string;
  of: string; // the title of the work
  pictures: Picture[];
}

export interface CardAnswer {
  path?: string; // relative links lead from here
  blocks: PageBlock[];
  meaning: Meaning;
  own: OwnLinks;
}
