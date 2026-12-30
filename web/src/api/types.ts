// What the server sends. pkg/server has the same in Go.

import type { Block } from '../text/markdown.ts';

export interface Collection {
  name: string;
  one: string; // "Lab": the tab of its second text says "Lab 2"
  files: string;
  about: string;
  facet: string;
  milestone: string; // "lab-": its second text belongs to the tag lab-02
  home: boolean;
  address: string;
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
  about: string;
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
export interface Work {
  collections: TextList[];
  tickets: Ticket[];
  log: LogEntry[];
  ahead: string[];
  dirty: number;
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

export interface Brief {
  id: string;
  name: string;
  kind: string;
  path: string;
  line: number;
}
export type Meaning = Record<string, Brief>;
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
  quote: string[] | null;
  resolved: boolean;
  waiting: boolean;
  ts: number;
  messages: Message[];
  meaning: Meaning;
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
export interface FileAnswer {
  path: string;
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
