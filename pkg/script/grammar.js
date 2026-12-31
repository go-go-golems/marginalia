// The words of .marginalia.js. They only describe: the result is plain data, and
// beside it a list of functions, which the data calls "fn 0", "fn 1". run.js calls
// these later. What belongs to the settings has the names of .marginalia.yaml.
'use strict';

// ---- misuse: what is wrong, what would be right, and in which line
const HERE = /\(?([^\s(]+):\d+:\d+/.exec(new Error().stack.split('\n')[1])[1];
function where() {
  for (const l of new Error().stack.split('\n').slice(1)) {
    const m = /\(?([^\s(]+):(\d+):\d+\(\d+\)\)?$/.exec(l.trim());
    if (m && m[1] !== HERE) return `${m[1]}:${m[2]}`;
  }
  return '';
}
class Misuse extends Error {
  constructor(text, at = where()) {
    super(at ? `${text}\n  at ${at}` : text);
    this.name = 'Misuse';
  }
}
const fail = (text, at) => {
  throw new Misuse(text, at);
};
// how many letters have to change to make b of a
function distance(a, b) {
  let row = Array.from({ length: b.length + 1 }, (_, j) => j);
  for (let i = 1; i <= a.length; i++) {
    const next = [i];
    for (let j = 1; j <= b.length; j++)
      next[j] = Math.min(
        row[j] + 1,
        next[j - 1] + 1,
        row[j - 1] + (a[i - 1] !== b[j - 1]),
      );
    row = next;
  }
  return row[b.length];
}
function unknown(what, word, known) {
  const [far, near] = known
      .map(k => [distance(word.toLowerCase(), k.toLowerCase()), k])
      .sort((x, y) => x[0] - y[0])[0] ?? [Infinity],
    hint =
      far <= Math.max(2, word.length / 3) ? ` Did you mean "${near}"?` : '';
  return `${what} has no "${word}".${hint}\n  It has: ${known.join(', ')}`;
}

// ---- values
const functions = [];
const isFunction = f => typeof f === 'function';
const keep = (f, what) =>
  isFunction(f)
    ? `fn ${functions.push(f) - 1}`
    : fail(`.${what}() needs a function`);
const text = (s, what) =>
  typeof s === 'string' ? s : fail(`.${what}() needs a text`);
const texts = (all, what) => all.flat().map(s => text(s, what));
// a text, or a function that makes it
const told = (x, what) =>
  isFunction(x)
    ? keep(x, what)
    : keep(
        (
          s => () =>
            s
        )(text(x, what)),
        what,
      );
const placed = n => Object.defineProperty(n, 'at', { value: where() });
const push = (n, k, ...x) => (n[k] ??= []).push(...x);
// one of the known orders, or a function that compares two
const ordered = (o, known) =>
  isFunction(o)
    ? keep(o, 'order')
    : known.includes(o)
      ? o
      : fail(`.order() needs a function or one of: ${known.join(', ')}`);

// ---- the words, each with a sentence about it
const one = (word, about) => [about, (n, s) => (n[word] = text(s, word))];
const many = (word, about) => [
  about,
  (n, ...all) => (n[word] = texts(all, word)),
];
let part = ''; // the file of .marginalia.d that speaks now
const said = new WeakMap(); // site -> word -> where it was said, and in which part
// in one file only: otherwise the order of the files would decide
const once = (word, [about, f]) => [
  about,
  (n, ...args) => {
    const all = said.get(n) ?? said.set(n, {}).get(n),
      was = all[word];
    if (was && was.part !== part)
      fail(`.${word}(…) stands in two files. The other place is ${was.at}`);
    all[word] ??= { part, at: where() };
    f(n, ...args);
  },
];
// something of which there are several, each with a name of its own
const several = (kind, list, about) => [
  about,
  (n, name, how) => {
    if (typeof name !== 'string' || !name) fail(`a ${kind} needs a name`);
    const same = n[list]?.find(x => x.name === name);
    if (same) fail(`there is already a ${kind} "${name}", at ${same.at}`);
    const x = placed({ name });
    push(n, list, x);
    configure(kind, x, how, n);
  },
];
const level = (n, list, by, how) => {
  // all levels stand in one list, also one that is written inside another
  const f = placed({ by: keep(by, 'folders') });
  Object.defineProperty(f, 'levels', { value: list });
  list.push(f);
  configure('folder', f, how, n);
};
const LIST = {
  // of a collection and of the tickets
  folders: [
    'one more level of folders: to which one, or to which ones, an entry belongs',
    (n, by, how) => level(n, ((n.list ??= {}).folders ??= []), by, how),
  ],
  order: [
    'newest, oldest, name, or a function that compares two entries',
    (n, o) =>
      ((n.list ??= {}).order = ordered(o, ['newest', 'oldest', 'name'])),
  ],
  where: [
    'which entries are shown there',
    (n, f) => push((n.list ??= {}), 'where', keep(f, 'where')),
  ],
};
// What a page consists of. Each word adds a block, and they appear in this order.
const block = (n, kind, more) => push(n, 'blocks', { kind, ...more });
const BLOCKS = {
  text: [
    'Markdown, or a function that makes it',
    (n, x) => block(n, 'text', { text: told(x, 'text') }),
  ],
  list: [
    'a line for each entry; a function can say what is in the line',
    (n, q, row) =>
      block(n, 'list', { of: query(q), row: row && keep(row, 'list') }),
  ],
  table: [
    'a row for each entry: the title of each column, and what is in it',
    (n, q, columns) => {
      const all = Object.entries(columns ?? {});
      if (!all.length) fail('.table() needs columns: { Title: x => x.title }');
      block(n, 'table', {
        of: query(q),
        head: all.map(([title]) => title),
        columns: all.map(([, f]) => keep(f, 'table')),
      });
    },
  ],
  folders: [
    'the entries in folders, with as many levels as wanted',
    (n, q, by, how) => {
      const levels = [];
      block(n, 'folders', { of: query(q), levels });
      level(n, levels, by, how);
    },
  ],
  section: [
    'a part with a title and blocks of its own',
    (n, title, how) => {
      const s = { kind: 'section', title: text(title, 'section') };
      push(n, 'blocks', s);
      configure('section', s, how, n);
    },
  ],
  facts: [
    'a name and a value in each line; without a value there is no line',
    (n, all) =>
      block(n, 'facts', {
        facts: Object.entries(all ?? {}).map(([name, x]) => [
          name,
          told(x, 'facts'),
        ]),
      }),
  ],
};
const pattern = (x, word, such) =>
  typeof x === 'string' && x
    ? { text: x }
    : x instanceof RegExp
      ? { source: x.source, flags: x.flags }
      : fail(`.${word}() needs a pattern, such as ${such}, or a text`);
// what a link can lead to, and what a card can be for
const THINGS = ['symbol', 'word', 'file', 'text', 'ticket', 'commit'];
const KINDS = {
  site: {
    lead: once('lead', one('lead', 'a sentence for the first page')),
    guide: once('guide', one('guide', 'the text that explains how to work')),
    data: once('data', one('data', 'the folder of comments.db')),
    collection: several('collection', 'collections', 'a set of texts'),
    tickets: once('tickets', [
      'how the tickets are shown',
      (n, how) => configure('tickets', (n.tickets ??= {}), how, n),
    ]),
    source: once('source', [
      'which code there is, and whose names are known',
      (n, how) => configure('source', (n.source ??= {}), how, n),
    ]),
    names: [
      'who tells what the names in some files mean; .names() alone: nobody',
      (n, files, how) => {
        n.names ??= [];
        if (files === undefined) return;
        const s = placed({ files: text(files, 'names') });
        n.names.push(s);
        configure('names', s, how, n);
      },
    ],
    facet: [
      'a kind of reader, for whom a part of a text can be',
      (n, id, label = id) =>
        push(n, 'facets', {
          id: text(id, 'facet'),
          label: text(label, 'facet'),
        }),
    ],
    earlier: once('earlier', [
      'a second repository, only on this computer: its name and its path',
      (n, name, path) =>
        (n.earlier = {
          name: text(name, 'earlier'),
          path: text(path, 'earlier'),
        }),
    ]),
    glossary: once(
      'glossary',
      one('glossary', 'a file with words that lead to a manual'),
    ),
    compileCommands: once('compileCommands', [
      'the file that tells clang how to read C',
      (n, s) => (n.compile_commands = text(s, 'compileCommands')),
    ]),
    studio: once('studio', one('studio', 'the folder of a studio')),
    check: once('check', [
      'for the command marginalia check',
      (n, how) => configure('check', (n.check ??= {}), how, n),
    ]),
    page: several('page', 'pages', 'a page of your own, in the bar'),
    link: several('link', 'links', 'words in a text that lead somewhere'),
    card: [
      `what appears when the pointer rests on a link: for ${THINGS.join(', ')}, or for the name of a link or a view`,
      (n, name, how) => {
        const x = placed({ name: text(name, 'card') });
        push(n, 'cards', x);
        configure('card', x, how, n);
      },
    ],
    view: several('view', 'views', 'how documents of one kind are shown'),
    sidebar: once('sidebar', [
      'how files are named in the list at the left',
      (n, how) => configure('sidebar', (n.sidebar ??= {}), how, n),
    ]),
  },
  collection: {
    files: [
      'patterns, in the order that the texts have',
      (n, ...all) => push(n, 'files', ...texts(all, 'files')),
    ],
    one: one('one', 'what one of them is called: Lab gives "Lab 2"'),
    about: one('about', 'a sentence; it also gives a page of its own'),
    home: [
      'shown one by one on the first page',
      (n, yes = true) => (n.home = !!yes),
    ],
    milestone: one('milestone', 'text 02 belongs to the tag of this and 02'),
    facet: one('facet', 'only for this kind of reader'),
    style: one('style', 'a style sheet for the drawings in HTML texts'),
    ...LIST,
  },
  tickets: LIST,
  folder: {
    title: [
      'what the page calls it, from its key',
      (n, f) => (n.title = keep(f, 'title')),
    ],
    about: [
      'a sentence below its title, from its key and its entries',
      (n, f) => (n.about = keep(f, 'about')),
    ],
    order: [
      'name, newest, size, or a function that compares two keys',
      (n, o) => (n.order = ordered(o, ['name', 'newest', 'size'])),
    ],
    above: [
      'only where there are more than so many entries',
      (n, k) =>
        (n.above = Number.isInteger(k)
          ? k
          : fail('.above() needs a whole number')),
    ],
    rest: one('rest', 'the name for entries that belong to no folder'),
    folders: [
      'a level inside of this one',
      (n, by, how) => level(n, n.levels, by, how),
    ],
  },
  source: {
    first: many('first', 'folders that come first in the list of files'),
    apart: many('apart', 'folders that the texts are not about, such as tools'),
    only: many('only', 'our own code: only its names are known'),
    without: many('without', "other people's code; without words: none"),
    choose: [
      'which symbol a word in a text means: a function that gives one of them',
      (n, how) => (n.choose = keep(how, 'choose')),
    ],
  },
  names: {
    use: one('use', 'clang, go, scip or lines'),
    command: many('command', 'a program and its words, for scip and lines'),
  },
  check: {
    without: many('without', 'texts that tell what was true at their time'),
  },
  page: {
    at: [
      'its address, such as /security',
      (n, s) => (n.address = text(s, 'at')),
    ],
    about: one('about', 'a sentence below its title'),
    param: [
      'something that a reader can set',
      (n, p) => {
        const x = nodes.get(p);
        if (!x?.param) fail('.param() needs a param("…", …)');
        push(n, 'params', x);
      },
    ],
    ...BLOCKS,
  },
  section: BLOCKS,
  card: {
    where: [
      'only for these; the first card that fits is used',
      (n, f) => push(n, 'where', keep(f, 'where')),
    ],
    own: ['what Marginalia shows by itself', n => block(n, 'own')],
    ...BLOCKS,
  },
  view: {
    files: many('files', 'patterns for these documents'),
    head: [
      'what stands above the text',
      (n, how) => configure('head', (n.head ??= { blocks: [] }), how, n),
    ],
    section: [
      'what happens to the sections whose title fits a pattern',
      (n, x, how) => {
        const s = placed({ match: pattern(x, 'section', '/^Step \\d+/') });
        push(n, 'sections', s);
        configure('part', s, how, n);
      },
    ],
  },
  head: {
    own: ['the usual line with ticket and date', n => block(n, 'own')],
    ...BLOCKS,
  },
  part: {
    order: [
      'newest, or a function that compares two; other sections stay',
      (n, x = 'newest') => (n.order = ordered(x, ['newest'])),
    ],
    fold: [
      'closed at first: all of them, or those for which a function says so',
      (n, how) => (n.fold = how === undefined || keep(how, 'fold')),
    ],
    hide: [
      'left out, and a line says so: all, or as a function says',
      (n, how) => (n.hide = how === undefined || keep(how, 'hide')),
    ],
    about: [
      'a sentence below the title',
      (n, x) => (n.about = told(x, 'about')),
    ],
  },
  link: {
    match: [
      'which words: a pattern such as /RFC \\d+/, or exactly this text',
      (n, x) => (n.match = pattern(x, 'match', '/RFC \\d+/')),
    ],
    to: [
      'where they lead: an address or an entry; nothing makes no link',
      (n, x) => (n.to = told(x, 'to')),
    ],
    hint: [
      'what appears when the pointer rests on them',
      (n, x) => (n.hint = told(x, 'hint')),
    ],
    must: [
      'marginalia check reports words that lead nowhere',
      n => (n.must = true),
    ],
    within: many('within', 'only in these files'),
  },
  param: {
    range: [
      'a number from … to …, in steps of …',
      (n, min, max, step = 1) => {
        if (![min, max, step].every(Number.isFinite) || min >= max || step <= 0)
          fail('.range() needs numbers: from, to, and perhaps a step');
        n.range = [min, max, step];
      },
    ],
    choice: [
      'one of these texts',
      (n, ...all) => (n.choice = texts(all, 'choice')),
    ],
    toggle: ['yes or no', n => (n.toggle = true)],
    label: one('label', 'what stands beside it'),
    start: ['its value until a reader sets another', (n, x) => (n.start = x)],
  },
  sidebar: {
    file: [
      'files that fit a pattern; the first rule that fits counts',
      (n, pattern, how) => {
        const r = placed({ files: text(pattern, 'file') });
        push(n, 'rules', r);
        configure('file', r, how, n);
      },
    ],
  },
  file: {
    label: [
      'what stands there in place of its name',
      (n, x) => (n.label = told(x, 'label')),
    ],
    side: [
      'a short text in small letters at the right',
      (n, x) => (n.side = told(x, 'side')),
    ],
  },
};

// ---- the builders. A Proxy knows each word that is not there.
const added = new WeakMap(), // node -> the words of fragments
  nodes = new WeakMap(); // builder -> what it describes
const quiet = w => typeof w === 'symbol' || w === 'then' || w === 'toJSON';
function builder(kind, node, parent) {
  const more = (parent && added.get(parent)) ?? {},
    title = node.name ? `${kind} "${node.name}"` : `.${kind}()`;
  added.set(node, more);
  const b = new Proxy(
    {},
    {
      get(_, word) {
        if (quiet(word)) return undefined;
        const own = Object.hasOwn(KINDS[kind], word) && KINDS[kind][word],
          theirs = more[kind]?.[word];
        if (!own && !theirs && word !== 'use')
          fail(
            unknown(title, word, [
              ...Object.keys(KINDS[kind]),
              'use',
              ...Object.keys(more[kind] ?? {}),
            ]),
          );
        return (...args) => {
          if (own) own[1](node, ...args);
          else if (theirs) theirs(b, ...args);
          else use(b, args, more);
          return b;
        };
      },
      set: (_, word) =>
        fail(`write .${String(word)}(…), not .${String(word)} = …`),
    },
  );
  nodes.set(b, node);
  return b;
}
// how: a function that gets the builder, or an object with a value for each word
function configure(kind, node, how, parent) {
  const b = builder(kind, node, parent);
  if (isFunction(how)) how(b);
  else if (how && typeof how === 'object' && !nodes.has(how))
    for (const [word, x] of Object.entries(how)) b[word](x);
  else if (how !== undefined)
    fail(`.${kind}() needs a function or an object with its words`);
}
function use(b, parts, more) {
  for (const p of parts)
    if (isFunction(p)) p(b);
    else if (p?.fragment)
      for (const [kind, words] of Object.entries(p.kinds)) {
        if (!Object.hasOwn(KINDS, kind))
          fail(unknown('the grammar', kind, Object.keys(KINDS)));
        Object.assign((more[kind] ??= {}), words);
      }
    else fail('.use() needs a function or a fragment');
}

// ---- queries: each describes a list. A word gives a new one and leaves the old one as
// it was, so that one can be the beginning of several.
const queries = [];
const query = q =>
  nodes.get(q)?.query ?? fail('this needs a query, such as tickets()');
const steps = {
  where: ['only these entries', f => ({ where: keep(f, 'where') })],
  order: [
    'newest, oldest, name, or a function that compares two entries',
    o => ({ order: ordered(o, ['newest', 'oldest', 'name']) }),
  ],
  newest: ['the newest first', () => ({ order: 'newest' })],
  take: [
    'only the first ones: how many, or a function that says it',
    k => ({
      take: Number.isInteger(k)
        ? k
        : isFunction(k)
          ? keep(k, 'take')
          : fail('.take() needs a whole number or a function'),
    }),
  ],
};
function made(q) {
  const n = { query: `q ${queries.push(placed(q)) - 1}` },
    b = new Proxy(
      {},
      {
        get(_, word) {
          if (quiet(word)) return undefined;
          if (!Object.hasOwn(steps, word))
            fail(unknown('a query', word, Object.keys(steps)));
          return (...args) =>
            made({ from: n.query, ...steps[word][1](...args) });
        },
      },
    );
  nodes.set(b, n);
  return b;
}
function param(name, how) {
  if (!/^\w+$/.test(name))
    fail(
      'a param needs a name of letters and digits: it stands in the address',
    );
  const n = placed({ name, param: true });
  configure('param', n, how);
  const kinds = ['range', 'choice', 'toggle'].filter(k => n[k]);
  if (kinds.length !== 1)
    fail(`param "${name}" needs one of range(…), choice(…) and toggle()`);
  n.start ??= n.toggle ? false : (n.choice?.[0] ?? n.range[0]);
  if (!fits(n, n.start)) fail(`${n.start} is no value of param "${name}"`);
  const b = Object.freeze({ name });
  nodes.set(b, n);
  return b;
}
const fits = ({ range, choice }, x) =>
  range
    ? typeof x === 'number' && x >= range[0] && x <= range[1]
    : choice
      ? choice.includes(x)
      : typeof x === 'boolean';

// ---- what a script gets from require("marginalia")
// an object that says so when it is asked for a name that it does not have
const known = (o, what) =>
  new Proxy(o, {
    get(_, k) {
      if (quiet(k) || Object.hasOwn(o, k)) return o[k];
      if (k === '__esModule' || k === 'default') return o[k];
      return fail(unknown(what, k, Object.keys(o)));
    },
  });
exports.site = title => builder('site', { title: text(title, 'site') });
exports.tickets = () => made({ of: 'tickets' });
exports.texts = name =>
  made({ of: 'texts', name: name === undefined ? '' : text(name, 'texts') });
exports.symbols = files =>
  made({ of: 'symbols', files: text(files, 'symbols') });
exports.param = param;
exports.fragment = (name, kinds) => ({ fragment: name, kinds });
const by = {
  year: x => x.date.slice(0, 4),
  month: x => x.date.slice(5, 7),
  day: x => x.date.slice(8, 10),
  status: x => x.status,
  topic: x => x.topics,
  prefix: x => /^[A-Za-z]+/.exec(x.id)?.[0],
};
exports.by = known(by, 'by');
exports.words = () =>
  Object.fromEntries(
    Object.entries({ ...KINDS, query: steps }).map(([kind, words]) => [
      kind,
      Object.fromEntries(
        Object.entries(words).map(([w, [about]]) => [w, about]),
      ),
    ]),
  );

// ---- for the program that runs it
const host = {
  THINGS,
  functions,
  queries,
  query,
  fits,
  module: known(exports, '"marginalia"'),
  unknown,
  Misuse,
  fail: s => fail(s),
  speaks: name => {
    part = name;
  },
  // what one file gives to another: a name that is not there is a mistake
  given: (x, file) => {
    if (!x || typeof x !== 'object' || nodes.has(x)) return x;
    if (Object.getPrototypeOf(x) !== Object.prototype) return x;
    return known(x, file);
  },
  // parts: [file, what it exports]. One may give the site, the others get it
  done: (parts, folder, title) => {
    const is = x => nodes.get(x)?.title !== undefined;
    parts = parts.map(([file, x]) => [
      file,
      !nodes.has(x) && x?.__esModule ? x.default : x,
    ]);
    const whole = parts.filter(([, x]) => is(x));
    if (whole.length > 1)
      fail(
        `two files give a site: ${whole[0][0]} and ${whole[1][0]}. ` +
          'The others export a function that gets it: s => s.tickets(…)',
        '',
      );
    const s = whole[0]?.[1] ?? exports.site(title);
    for (const [file, x] of parts) {
      if (x === s) continue;
      if (!folder)
        fail(`${file} has to give a site: module.exports = site(…)`, '');
      if (!isFunction(x))
        fail(
          `${file} gives no part of the site. It has to export a function ` +
            'that gets it: s => s.tickets(…)\n  A file that only helps others ' +
            'belongs into a folder below, such as .marginalia.d/lib',
          '',
        );
      part = file;
      x(s);
    }
    return described(nodes.get(s));
  },
};
// The settings, with the names of the YAML file, and beside them what only a script can
// say. Each part has the line where it stands, for the messages.
function described(site) {
  const { tickets, pages, links, cards, views, sidebar, ...settings } = site,
    { choose, ...source } = settings.source ?? {},
    lists = [{ of: 'tickets', ...tickets?.list }],
    wrong = [];
  for (const c of settings.collections ?? []) {
    if (!c.files?.length)
      wrong.push(`collection "${c.name}" has no files(…)\n  at ${c.at}`);
    if (c.list) lists.push({ of: 'collection', name: c.name, ...c.list });
  }
  // without a collection, the settings make one
  const names = settings.collections?.map(c => c.name) ?? ['Documents'];
  for (const q of queries)
    if (q.name && !names.includes(q.name))
      wrong.push(
        unknown('this repository', q.name, names).replace(
          'has no',
          'has no collection',
        ) + `\n  at ${q.at}`,
      );
  const at = new Map();
  for (const p of pages ?? []) {
    const other = at.get(p.address);
    if (!p.address) wrong.push(`page "${p.name}" has no at(…)\n  at ${p.at}`);
    else if (other)
      wrong.push(
        `the pages "${other.name}" and "${p.name}" have one address, ` +
          `${p.address}\n  at ${other.at}\n  at ${p.at}`,
      );
    at.set(p.address, p);
  }
  const things = [
    ...THINGS,
    ...[...(links ?? []), ...(views ?? [])].map(x => x.name),
  ];
  for (const v of views ?? [])
    if (!v.files?.length)
      wrong.push(`view "${v.name}" has no files(…)\n  at ${v.at}`);
  for (const c of cards ?? [])
    if (!things.includes(c.name))
      wrong.push(
        `card "${c.name}" is for nothing. It can be for: ` +
          `${[...new Set(things)].join(', ')}\n  at ${c.at}`,
      );
  for (const l of links ?? [])
    for (const word of ['match', 'to'])
      if (!l[word])
        wrong.push(`link "${l.name}" has no ${word}(…)\n  at ${l.at}`);
  if (wrong.length) fail(wrong.join('\n'), '');
  settings.source = Object.keys(source).length ? source : undefined;
  settings.collections = settings.collections?.map(({ list, ...c }) => c);
  const withLines = (all = []) => all.map(x => ({ ...x, at: x.at }));
  host.site = {
    collections: names,
    lists: lists.filter(l => l.folders || l.order || l.where),
    pages: withLines(pages),
    links: withLines(links),
    cards: withLines(cards),
    views: withLines(views),
    sidebar: withLines(sidebar?.rules),
    choose,
  };
  return JSON.stringify({
    settings,
    ...host.site,
    chooses: !!choose,
    symbols: withLines(queries.filter(q => q.files)),
  });
}
return host;
