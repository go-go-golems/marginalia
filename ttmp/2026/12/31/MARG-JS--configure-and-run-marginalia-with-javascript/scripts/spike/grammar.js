// A sketch of the grammar for the guide of MARG-JS. It only describes: the result is
// plain data, and beside it a list of functions, which the data calls "fn 0", "fn 1".
// It leaves out much. Its purpose is that the guide's examples and messages are real.
"use strict";

// ---- misuse: what is wrong, what would be right, and in which line
const HERE = /\(?([^\s(]+):\d+:\d+/.exec(new Error().stack.split("\n")[1])[1];
function where() {
  for (const l of new Error().stack.split("\n").slice(1)) {
    const m = /\(?([^\s(]+):(\d+):\d+\(\d+\)\)?$/.exec(l.trim());
    if (m && m[1] !== HERE) return `${m[1]}:${m[2]}`;
  }
  return "";
}
class Misuse extends Error {
  constructor(text, at = where()) {
    super(at ? `${text}\n  at ${at}` : text);
    this.name = "Misuse";
  }
}
const fail = (text, at) => { throw new Misuse(text, at); };
function distance(a, b) {
  const d = Array.from({ length: a.length + 1 }, (_, i) => [i]);
  for (let j = 1; j <= b.length; j++) d[0][j] = j;
  for (let i = 1; i <= a.length; i++)
    for (let j = 1; j <= b.length; j++)
      d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + (a[i - 1] !== b[j - 1]));
  return d[a.length][b.length];
}
function unknown(what, word, known) {
  const near = known.map(k => [distance(word.toLowerCase(), k.toLowerCase()), k]).sort((x, y) => x[0] - y[0])[0];
  const hint = near && near[0] <= Math.max(2, word.length / 3) ? ` Did you mean "${near[1]}"?` : "";
  return `${what} has no "${word}".${hint}\n  It has: ${known.join(", ")}`;
}

// ---- what is described
const functions = [], added = new WeakMap(), nodes = new WeakMap();
const keep = (f, what) => typeof f === "function" ? `fn ${functions.push(f) - 1}` : fail(`${what} needs a function`);
const value = (f, what) => typeof f === "function" ? keep(f, what) : f;
const placed = n => Object.defineProperty(n, "at", { value: where() });
const pattern = r => r instanceof RegExp ? { source: r.source, flags: r.flags } : fail(".match() needs a regular expression: /\\bRFC ?(\\d+)/");
const push = (n, k, x) => (n[k] ??= []).push(x);
let part = ""; // the file of .marginalia.d that speaks now
const said = new WeakMap(); // site -> word -> where it was said, and in which part
const once = (word, f) => (n, ...args) => { // in one file only: otherwise the order of the files would decide
  const all = said.get(n) ?? said.set(n, {}).get(n), was = all[word];
  if (was && was.part !== part) fail(`.${word}(…) stands in two files. The other place is ${was.at}`);
  all[word] ??= { part, at: where() };
  f(n, ...args);
};
const inside = (kind, list) => (n, name, how) => {
  if (typeof name !== "string") fail(`a ${kind} needs a name`);
  const same = (n[list] ?? []).find(x => x.name === name);
  if (same) fail(`there is already a ${kind} "${name}", at ${same.at}`);
  const x = placed({ name });
  push(n, list, x);
  configure(kind, x, how, n);
};

const DOC = ["what it is: a text, an object, or a function that is asked each time", (n, d) => {
  if (typeof d === "function") (n.doc ??= {}).live = keep(d, "doc");
  else n.doc = { ...n.doc, ...(typeof d === "string" ? { text: d } : d) };
}];
// A level of folders. All levels stand in one list, also one that is written inside another.
const level = (n, list, by, how) => {
  const f = Object.defineProperty(placed({ by: keep(by, "folders") }), "levels", { value: list });
  list.push(f);
  configure("folder", f, how, n);
};
const LIST = { // of a collection and of the tickets
  folders: ["one more level of folders: which one, or which ones, an entry belongs to", (n, by, how) => level(n, (n.folders ??= []), by, how)],
  order: ["newest, oldest, name, or a function that compares two", (n, o) => (n.order = value(o, "order"))],
  where: ["which entries are shown at all", (n, f) => push(n, "where", keep(f, "where"))],
};
const OWN = { own: ["what Marginalia shows without this", n => push(n, "blocks", { own: true })] };
const BLOCKS = { // of a page, a card and the head of a document
  text: ["Markdown, or a function that makes it", (n, t) => push(n, "blocks", { text: value(t, "text") })],
  list: ["one line for each entry", (n, q, row) => push(n, "blocks", { list: query(q), ...(row && { row: keep(row, "list") }) })],
  table: ["one row for each entry", (n, q, cols) => push(n, "blocks", { table: query(q), columns: Object.entries(cols).map(([title, f]) => ({ title, value: keep(f, "a column") })) })],
  folders: ["the entries under headings, as many levels as wanted", (n, q, by, how) => {
    const b = { of: query(q), folders: [] };
    push(n, "blocks", b);
    level(n, b.folders, by, how);
  }],
  section: ["a part with a title", (n, title, how) => { const s = placed({ section: title }); push(n, "blocks", s); configure("blocks", s, how, n); }],
  facts: ["a name and a value in each line", (n, all) => push(n, "blocks", { facts: Object.entries(all).map(([name, f]) => ({ name, value: keep(f, "a fact") })) })],
};
const KINDS = {
  site: {
    doc: DOC,
    lead: ["a sentence for the first page", once("lead", (n, s) => (n.lead = s))],
    guide: ["the text that explains how to work with it", once("guide", (n, s) => (n.guide = s))],
    collection: ["a set of texts", inside("collection", "collections")],
    tickets: ["how the tickets are shown", once("tickets", (n, how) => configure("tickets", (n.tickets ??= placed({})), how, n))],
    page: ["a page of your own", inside("page", "pages")],
    link: ["which words lead where", inside("link", "links")],
    card: ["what a link to a ticket, text, symbol, … shows", inside("card", "cards")],
    view: ["how a kind of document is shown", inside("view", "views")],
    sidebar: ["how files are named in the list at the left", once("sidebar", (n, how) => configure("sidebar", (n.sidebar ??= placed({})), how, n))],
    source: ["which code has names", once("source", (n, how) => configure("source", (n.source ??= placed({})), how, n))],
    names: ["who tells what a name means", (n, files, how) => { const x = placed({ files }); push(n, "names", x); configure("names", x, how, n); }],
    facet: ["a kind of reader", (n, id, label = id) => push(n, "facets", { id, label })],
  },
  collection: {
    doc: DOC, ...LIST,
    files: ["patterns, in the order of the texts", (n, ...p) => (n.files = [...(n.files ?? []), ...p.flat()])],
    one: ["what one of them is called", (n, s) => (n.one = s)],
    about: ["gives it a page of its own", (n, s) => (n.about = s)],
    home: ["shown one by one on the first page", n => (n.home = true)],
    milestone: ["text 02 belongs to this tag and 02", (n, s) => (n.milestone = s)],
    facet: ["for one kind of reader", (n, s) => (n.facet = s)],
  },
  tickets: { doc: DOC, ...LIST },
  folder: {
    doc: DOC,
    folders: ["a level inside this one", (n, by, how) => level(n, n.levels, by, how)],
    title: ["what the page calls it", (n, f) => (n.title = keep(f, "title"))],
    about: ["a sentence below its title", (n, f) => (n.about = keep(f, "about"))],
    order: ["newest, name, size, or a function that compares two keys", (n, o) => (n.order = value(o, "order"))],
    above: ["only where there are more than so many entries", (n, k) => (n.above = k)],
    rest: ["the name for entries without a folder", (n, s) => (n.rest = s)],
  },
  page: {
    doc: DOC,
    at: ["its address", (n, s) => (n.address = s)],
    about: ["a sentence below its title", (n, s) => (n.about = s)],
    param: ["something that the reader can set", (n, p) => push(n, "params", nodes.get(p) ?? fail(".param() needs a param(…)"))],
    ...BLOCKS,
  },
  card: { // what appears when the pointer rests on a link
    doc: DOC,
    where: ["only for these", (n, f) => push(n, "where", keep(f, "where"))],
    ...OWN, ...BLOCKS,
  },
  view: { // how a kind of document is shown; its text stays as it is
    doc: DOC,
    files: ["patterns for the documents", (n, ...p) => (n.files = [...(n.files ?? []), ...p.flat()])],
    head: ["what stands above the text", (n, how) => configure("head", (n.head ??= placed({})), how, n)],
    section: ["what happens to sections whose title fits", (n, r, how) => {
      const s = placed({ match: pattern(r) });
      push(n, "sections", s);
      configure("part", s, how, n);
    }],
  },
  sidebar: {
    file: ["files that fit a pattern; the first one that fits counts", (n, p, how) => {
      const r = placed({ pattern: p });
      push(n, "files", r);
      configure("file", r, how, n);
    }],
  },
  file: {
    label: ["what stands in the list instead of its name", (n, f) => (n.label = value(f, "label"))],
    side: ["a word in small letters at the right", (n, f) => (n.side = value(f, "side"))],
  },
  head: { ...OWN, ...BLOCKS },
  blocks: BLOCKS,
  part: {
    order: ["newest: the last of them comes first; other sections keep their places", (n, o) => (n.order = o)],
    fold: ["closed at first: always, or where the function says so", (n, f) => (n.fold = f ? keep(f, "fold") : true)],
    hide: ["left out, with a line that says so", (n, f) => (n.hide = f ? keep(f, "hide") : true)],
    about: ["a sentence below the title", (n, f) => (n.about = keep(f, "about"))],
  },
  link: {
    doc: DOC,
    match: ["which words", (n, r) => (n.match = pattern(r))],
    to: ["where they lead: an address, or null for no link", (n, f) => (n.to = keep(f, "to"))],
    hint: ["what the card says", (n, f) => (n.hint = keep(f, "hint"))],
    must: ["marginalia check reports a word that leads nowhere", n => (n.must = true)],
    within: ["only in these files", (n, ...p) => (n.within = p.flat())],
  },
  source: {
    first: ["folders that come first", (n, ...p) => (n.first = p.flat())],
    only: ["our own code", (n, ...p) => (n.only = p.flat())],
    without: ["code of others", (n, ...p) => (n.without = p.flat())],
    choose: ["which of several names of the same spelling a text means; null for none", (n, f) => (n.choose = keep(f, "choose"))],
  },
  param: {
    doc: DOC,
    label: ["what stands beside it", (n, s) => (n.label = s)],
    range: ["a slider from … to …, in steps", (n, min, max, step = 1) => (n.range = [min, max, step])],
    choice: ["one of these", (n, ...c) => (n.choice = c.flat())],
    toggle: ["yes or no", n => (n.toggle = true)],
    start: ["its value until somebody changes it", (n, v) => (n.start = v)],
  },
  names: {
    use: ["clang, go, scip or lines", (n, s) => (n.use = s)],
    command: ["a program and its words", (n, ...w) => (n.command = w.flat())],
  },
};

function builder(kind, node, parent) {
  const words = (parent && added.get(parent)) ?? {};
  added.set(node, words);
  const title = node.name ? `${kind} "${node.name}"` : `.${kind}()`;
  const names = () => [...Object.keys(KINDS[kind]), "use", ...Object.keys(words[kind] ?? {})];
  const b = new Proxy({}, {
    get(_, word) {
      if (typeof word === "symbol" || word === "then" || word === "toJSON") return undefined;
      const mine = KINDS[kind][word], theirs = words[kind]?.[word];
      if (!mine && !theirs && word !== "use") fail(unknown(title, word, names()));
      return (...args) => {
        if (word === "use") use(b, args, words);
        else if (mine) mine[1](node, ...args);
        else theirs(b, ...args);
        return b;
      };
    },
    set: (_, word) => fail(`write .${String(word)}(…), not .${String(word)} = …`),
  });
  nodes.set(b, node);
  return b;
}
function configure(kind, node, how, parent) {
  const b = builder(kind, node, parent);
  if (typeof how === "function") how(b);
  else if (how) for (const [w, x] of Object.entries(how)) b[w](x);
}
function use(b, parts, words) {
  for (const p of parts)
    if (typeof p === "function") p(b);
    else if (p?.fragment) for (const [k, more] of Object.entries(p.kinds)) {
      if (!KINDS[k]) fail(unknown("the grammar", k, Object.keys(KINDS)));
      Object.assign((words[k] ??= {}), more);
    }
    else fail(".use() needs a function or a fragment");
}

// ---- a query does not change: each word gives a new one, so one can be used twice
const queries = [];
const query = q => nodes.get(q)?.query ?? fail("this needs a query, such as tickets()");
function made(from, steps) {
  const id = `q ${queries.length}`;
  const node = { from, ...(steps && { steps }) };
  queries.push(node);
  const next = step => made(id, [step]);
  const words = {
    where: f => next({ where: keep(f, "where") }),
    newest: () => next({ order: "newest" }),
    order: o => next({ order: value(o, "order") }),
    take: k => next({ take: typeof k === "number" ? k : keep(k, "take") }),
  };
  const b = new Proxy({}, { get(_, w) {
    if (typeof w === "symbol" || w === "then" || w === "toJSON") return undefined;
    return words[w] ?? fail(unknown("a query", w, Object.keys(words)));
  } });
  nodes.set(b, { query: id });
  return b;
}
const by = {
  year: x => x.date.slice(0, 4),
  month: x => x.date.slice(5, 7),
  day: x => x.date.slice(8, 10),
  status: x => x.status,
  topic: x => x.topics,
  prefix: x => /^[A-Za-z]+/.exec(x.id)?.[0],
};
const param = (name, how) => {
  const n = placed({ name });
  configure("param", n, how);
  n.start ??= n.toggle ? false : n.choice?.[0] ?? n.range?.[0];
  const b = Object.freeze({ name });
  nodes.set(b, n);
  return b;
};
exports.site = title => builder("site", placed({ title }));
exports.tickets = () => made("tickets");
exports.texts = name => made(`texts ${name}`);
exports.symbols = files => made(`symbols ${files}`);
exports.by = by;
exports.param = param;
exports.fragment = (name, kinds) => ({ fragment: name, kinds });
exports.words = () => Object.fromEntries(Object.entries(KINDS).map(([k, w]) => [k, Object.fromEntries(Object.entries(w).map(([n, [t]]) => [n, t]))]));
// for the program that hosts it
exports._done = site => {
  const n = nodes.get(site) ?? fail(".marginalia.js has to give a site: module.exports = site(…)", "");
  const wrong = [];
  for (const c of n.collections ?? []) if (!c.files) wrong.push(`collection "${c.name}" has no files(…)\n  at ${c.at}`);
  for (const l of n.links ?? []) for (const w of ["match", "to"]) if (!l[w]) wrong.push(`link "${l.name}" has no ${w}(…)\n  at ${l.at}`);
  const at = {};
  for (const p of n.pages ?? []) {
    if (at[p.address]) wrong.push(`the pages "${at[p.address].name}" and "${p.name}" have one address, ${p.address}\n  at ${at[p.address].at}\n  at ${p.at}`);
    at[p.address] = p;
  }
  if (wrong.length) fail(wrong.join("\n"), "");
  ir = { ...n, queries };
  return JSON.stringify(ir, null, 1);
};
let ir;
// The files of .marginalia.d, in the order of their names. One may give the site, the others get it.
exports._part = name => { part = name; };
exports._join = (parts, title) => {
  const whole = parts.filter(([, x]) => nodes.get(x)?.title !== undefined);
  if (whole.length > 1) fail(`two files give a site: ${whole[0][0]} and ${whole[1][0]}. The others export a function that gets it: s => s.tickets(…)`, "");
  const s = whole[0]?.[1] ?? exports.site(title);
  for (const [name, x] of parts) {
    if (x === s) continue;
    if (typeof x !== "function") fail(`${name} gives no part of the site. It has to export a function that gets it: s => s.tickets(…)\n  A file that only helps others belongs into a folder below, such as .marginalia.d/lib`, "");
    part = name;
    x(s);
  }
  return exports._done(s);
};
// what one file gives to another: a name that is not there is a mistake, and not undefined
exports._given = (x, file) => {
  if (!x || typeof x !== "object" || nodes.has(x) || Object.getPrototypeOf(x) !== Object.prototype) return x;
  return new Proxy(x, { get(o, k) {
    if (typeof k === "symbol" || Object.hasOwn(o, k) || ["__esModule", "default", "then", "toJSON"].includes(k)) return o[k];
    return fail(unknown(file, k, Object.keys(o)));
  } });
};
exports._fail = text => fail(text);
exports._default = x => !nodes.has(x) && x?.__esModule ? x.default : x;
exports._ir = () => ir;
exports._unknown = unknown;
exports._Misuse = Misuse;
exports._query = query;
exports._functions = functions;
