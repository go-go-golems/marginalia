// The words of .marginalia.js. They only describe: the result is plain data, and
// beside it a list of functions, which the data calls "fn 0", "fn 1". run.js calls
// these later. What belongs to the settings has the names of .marginalia.yaml.
'use strict';

// ---- misuse: what is wrong, what would be right, and in which line
const OURS = /^marginalia\/(grammar|run|live)\.js$/;
function where() {
  for (const l of new Error().stack.split('\n').slice(1)) {
    const m = /\(?([^\s(]+):(\d+):\d+\(\d+\)\)?$/.exec(l.trim());
    // a file of a pack has an absolute path
    if (m && !OURS.test(m[1])) return `${m[1].replace(/^\//, '')}:${m[2]}`;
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

// ---- the words: each has a sentence about it, its arguments as TypeScript writes them
// (marginalia types prints both), and what it does. types.d.ts explains the names in there
const one = (word, about) => [
  about,
  '(text: string)',
  (n, s) => (n[word] = text(s, word)),
];
const many = (word, about) => [
  about,
  '(...texts: (string | string[])[])',
  (n, ...all) => (n[word] = texts(all, word)),
];
let part = ''; // the file of .marginalia.d that speaks now
const said = new WeakMap(); // site -> word -> where it was said, and in which part
// in one file only: otherwise the order of the files would decide
const once = (word, [about, takes, f]) => [
  about,
  takes,
  (n, ...args) => {
    const all = said.get(n) ?? said.set(n, {}).get(n),
      was = all[word];
    if (was && was.part !== part)
      fail(`.${word}(…) stands in two files. The other place is ${was.at}`);
    all[word] ??= { part, at: where() };
    f(n, ...args);
  },
];
const typeOf = kind => kind[0].toUpperCase() + kind.slice(1) + 'Builder';
// something of which there are several, each with a name of its own
const several = (
  kind,
  list,
  about,
  takes = `(name: string, how?: How<${typeOf(kind)}>)`,
) => [
  about,
  takes,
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
// for the readers of the page: what it is, and how to use it
const DOC = {
  doc: [
    'explains it to the readers: a text, or an object with text, example and see',
    '(doc: string | Doc | ((c: Context) => string | Doc))',
    (n, x) => {
      if (!isFunction(x)) documented(x);
      n.doc = isFunction(x) ? keep(x, 'doc') : keep(() => x, 'doc');
    },
  ],
};
function documented(x) {
  if (typeof x === 'string') return { text: x };
  const known = ['text', 'example', 'see'];
  if (!x || typeof x !== 'object') fail('.doc() needs a text or an object');
  for (const [k, v] of Object.entries(x)) {
    if (!known.includes(k)) fail(unknown('a doc', k, known));
    if (v != null) text(v, 'doc');
  }
  return x;
}
const LIST = {
  // of a collection and of the tickets
  folders: [
    'one more level of folders: to which one, or to which ones, an entry belongs',
    '(by: (entry: T, above: string[]) => Keys, how?: How<FolderBuilder<T>>)',
    (n, by, how) => level(n, ((n.list ??= {}).folders ??= []), by, how),
  ],
  order: [
    'newest, oldest, name, or a function that compares two entries',
    "(order: 'newest' | 'oldest' | 'name' | Compare<T>)",
    (n, o) =>
      ((n.list ??= {}).order = ordered(o, ['newest', 'oldest', 'name'])),
  ],
  where: [
    'which entries are shown there',
    '(fits: (entry: T) => unknown)',
    (n, f) => push((n.list ??= {}), 'where', keep(f, 'where')),
  ],
};
// What a page consists of. Each word adds a block, and they appear in this order.
const block = (n, kind, more) => push(n, 'blocks', { kind, ...more });
const BLOCKS = {
  text: [
    'Markdown, or a function that makes it',
    '(markdown: string | ((...given: Given) => unknown))',
    (n, x) => block(n, 'text', { text: told(x, 'text') }),
  ],
  list: [
    'a line for each entry; a function can say what is in the line',
    '<E>(query: Query<E>, line?: (entry: E, c: Context) => Line | null | undefined)',
    (n, q, row) =>
      block(n, 'list', { of: query(q), row: row && keep(row, 'list') }),
  ],
  table: [
    'a row for each entry: the title of each column, and what is in it',
    '<E>(query: Query<E>, columns: Record<string, (entry: E, c: Context) => unknown>)',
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
    '<E>(query: Query<E>, by: (entry: E, above: string[]) => Keys, how?: How<FolderBuilder<E>>)',
    (n, q, by, how) => {
      const levels = [];
      block(n, 'folders', { of: query(q), levels });
      level(n, levels, by, how);
    },
  ],
  section: [
    'a part with a title and blocks of its own',
    '(title: string, how: How<SectionBuilder<Given>>)',
    (n, title, how) => {
      const s = { kind: 'section', title: text(title, 'section') };
      push(n, 'blocks', s);
      configure('section', s, how, n);
    },
  ],
  facts: [
    'a name and a value in each line; without a value there is no line. A function can give all of them, such as x => x.fields',
    '(facts: Record<string, string | ((...given: Given) => unknown)> | ((...given: Given) => Readonly<Record<string, unknown>>))',
    (n, all) =>
      block(
        n,
        'facts',
        isFunction(all)
          ? { of: keep(all, 'facts') }
          : {
              facts: Object.entries(all ?? {}).map(([name, x]) => [
                name,
                told(x, 'facts'),
              ]),
            },
      ),
  ],
};
const pattern = (x, word, such) =>
  typeof x === 'string' && x
    ? { text: x }
    : x instanceof RegExp
      ? { source: x.source, flags: x.flags }
      : fail(`.${word}() needs a pattern, such as ${such}, or a text`);
// ---- a line in the window for searching
const LINE = ['to', 'title', 'side', 'about', 'copy', 'beside', 'words'];
const address = s =>
  /^(\/([^/\\]|$)|https?:\/\/)/.test(s)
    ? s
    : fail(`"${s}" is no address: it has to begin with /, http:// or https://`);
// what a function gives for one text or several; cond && "text" can give false
const some = x =>
  [x]
    .flat()
    .filter(s => s != null && s !== false && s !== '')
    .map(String);
// x is what the script has written, or nothing
function lineOf(x) {
  const l = x ?? {};
  if (typeof l !== 'object' || Array.isArray(l))
    fail(`a line needs an object, such as { title: …, to: … }, and not ${l}`);
  for (const k of Object.keys(l))
    if (!LINE.includes(k)) fail(unknown('a line', k, LINE));
  if (l.copy != null && (l.to != null || l.beside != null))
    fail('a line copies a text or leads somewhere: it has "copy", or "to"');
  return l;
}
// what Marginalia finds by itself
const FOUND = ['page', 'ticket', 'text', 'symbol', 'file', 'commit', 'passage'];

// what can have a field, beside the records of a script
const FIELDED = ['ticket', 'text'];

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
      '(how: How<TicketsBuilder>)',
      (n, how) => configure('tickets', (n.tickets ??= {}), how, n),
    ]),
    source: once('source', [
      'which code there is, and whose names are known',
      '(how: How<SourceBuilder>)',
      (n, how) => configure('source', (n.source ??= {}), how, n),
    ]),
    names: [
      'who tells what the names in some files mean; .names() alone: nobody',
      '(files?: string, how?: How<NamesBuilder>)',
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
      '(id: string, label?: string)',
      (n, id, label = id) =>
        push(n, 'facets', {
          id: text(id, 'facet'),
          label: text(label, 'facet'),
        }),
    ],
    earlier: once('earlier', [
      'a second repository, only on this computer: its name and its path',
      '(name: string, path: string)',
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
      '(path: string)',
      (n, s) => (n.compile_commands = text(s, 'compileCommands')),
    ]),
    studio: once('studio', one('studio', 'the folder of a studio')),
    check: once('check', [
      'for the command marginalia check',
      '(how: How<CheckBuilder>)',
      (n, how) => configure('check', (n.check ??= {}), how, n),
    ]),
    page: several('page', 'pages', 'a page of your own, in the bar'),
    link: several('link', 'links', 'words in a text that lead somewhere'),
    card: [
      `what appears when the pointer rests on a link: for ${THINGS.join(', ')}, or for the name of a link or a view`,
      '<K extends keyof Things | (string & {})>(kind: K, how: How<CardBuilder<K extends keyof Things ? Things[K] : any>>)',
      (n, name, how) => {
        const x = placed({ name: text(name, 'card') });
        push(n, 'cards', x);
        configure('card', x, how, n);
      },
    ],
    view: several('view', 'views', 'how documents of one kind are shown'),
    field: [
      `something that can be typed as name:value, and read as x.fields.name: for ${FIELDED.join(', ')}, or the name of records. What belongs to a ticket or a text has its fields, too`,
      '<K extends keyof Fielded | (string & {})>(name: string, of: K, value: (x: K extends keyof Fielded ? Fielded[K] : any) => unknown)',
      (n, name, of, f) => {
        if (!/^[\p{Ll}\p{Lo}\d][\p{Ll}\p{Lo}\d-]*$/u.test(name))
          fail(
            `a field needs a name of small letters, digits and "-", and not "${name}"`,
          );
        const x = placed({
            name,
            of: text(of, 'field'),
            value: keep(f, 'field'),
          }),
          same = n.fields?.find(y => sameField(x, y));
        if (same)
          fail(`there is already a field "${name}" of ${of}, at ${same.at}`);
        push(n, 'fields', x);
      },
    ],
    records: [
      'things inside of texts, each with a title and an address: their name, patterns for the files, and a function that finds them in a document',
      '(name: string, files: string | string[], find: (document: Alone) => RecordLines | null | undefined)',
      (n, name, files, f) => {
        if (typeof name !== 'string' || !name) fail('records need a name');
        const same = n.records?.find(x => x.name === name);
        if (same) fail(`there are already records "${name}", at ${same.at}`);
        const x = placed({ name, files: texts([files], 'records') });
        if (!x.files.length) fail(`records "${name}" need patterns for files`);
        x.find = keep(f, 'records');
        push(n, 'records', x);
      },
    ],
    search: several(
      'search',
      'searches',
      `what Ctrl-K finds and what comes first: for ${FOUND.join(', ')}, or a kind of your own`,
      '<K extends keyof Finds | (string & {})>(kind: K, how: How<SearchBuilder<K extends keyof Finds ? Finds[K] : any>>)',
    ),
    sidebar: once('sidebar', [
      'how files are named in the list at the left',
      '(how: How<SidebarBuilder>)',
      (n, how) => configure('sidebar', (n.sidebar ??= {}), how, n),
    ]),
  },
  collection: {
    files: [
      'patterns, in the order that the texts have',
      '(...patterns: (string | string[])[])',
      (n, ...all) => push(n, 'files', ...texts(all, 'files')),
    ],
    one: one('one', 'what one of them is called: Lab gives "Lab 2"'),
    about: one('about', 'a sentence; it also gives a page of its own'),
    home: [
      'shown one by one on the first page',
      '(yes?: boolean)',
      (n, yes = true) => (n.home = !!yes),
    ],
    milestone: one('milestone', 'text 02 belongs to the tag of this and 02'),
    facet: one('facet', 'only for this kind of reader'),
    style: one('style', 'a style sheet for the drawings in HTML texts'),
    ...LIST,
    ...DOC,
  },
  tickets: { ...LIST, ...DOC },
  folder: {
    title: [
      'what the page calls it, from its key',
      '(title: (key: string) => unknown)',
      (n, f) => (n.title = keep(f, 'title')),
    ],
    about: [
      'a sentence below its title, from its key and its entries',
      '(about: (key: string, entries: T[]) => unknown)',
      (n, f) => (n.about = keep(f, 'about')),
    ],
    order: [
      'name, newest, size, or a function that compares two keys',
      "(order: 'name' | 'newest' | 'size' | Compare<string>)",
      (n, o) => (n.order = ordered(o, ['name', 'newest', 'size'])),
    ],
    above: [
      'only where there are more than so many entries',
      '(count: number)',
      (n, k) =>
        (n.above = Number.isInteger(k)
          ? k
          : fail('.above() needs a whole number')),
    ],
    rest: one('rest', 'the name for entries that belong to no folder'),
    folders: [
      'a level inside of this one',
      '(by: (entry: T, above: string[]) => Keys, how?: How<FolderBuilder<T>>)',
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
      '(choose: (word: string, all: SourceSymbol[], text: string) => SourceSymbol | null | undefined)',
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
      '(address: string)',
      (n, s) => (n.address = text(s, 'at')),
    ],
    about: one('about', 'a sentence below its title'),
    ...DOC,
    param: [
      'something that a reader can set',
      '(param: Param)',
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
      '(fits: (thing: T, c: Context) => unknown)',
      (n, f) => push(n, 'where', keep(f, 'where')),
    ],
    own: ['what Marginalia shows by itself', '()', n => block(n, 'own')],
    ...BLOCKS,
  },
  view: {
    files: many('files', 'patterns for these documents'),
    ...DOC,
    head: [
      'what stands above the text',
      '(how: How<HeadBuilder>)',
      (n, how) => configure('head', (n.head ??= { blocks: [] }), how, n),
    ],
    section: [
      'what happens to the sections whose title fits a pattern',
      '(title: RegExp | string, how: How<PartBuilder>)',
      (n, x, how) => {
        const s = placed({ match: pattern(x, 'section', '/^Step \\d+/') });
        push(n, 'sections', s);
        configure('part', s, how, n);
      },
    ],
  },
  head: {
    own: ['the usual line with ticket and date', '()', n => block(n, 'own')],
    ...BLOCKS,
  },
  part: {
    order: [
      'newest, or a function that compares two; other sections stay',
      "(order?: 'newest' | Compare<Section>)",
      (n, x = 'newest') => (n.order = ordered(x, ['newest'])),
    ],
    fold: [
      'closed at first: all of them, or those for which a function says so',
      '(fold?: (section: Section, all: Section[]) => unknown)',
      (n, how) => (n.fold = how === undefined || keep(how, 'fold')),
    ],
    hide: [
      'left out, and a line says so: all, or as a function says',
      '(hide?: (section: Section, all: Section[]) => unknown)',
      (n, how) => (n.hide = how === undefined || keep(how, 'hide')),
    ],
    about: [
      'a sentence below the title',
      '(about: string | ((section: Section, all: Section[]) => unknown))',
      (n, x) => (n.about = told(x, 'about')),
    ],
  },
  search: {
    entry: [
      'a line of your own: its title, and an address or what else there is to say',
      '(title: string, line: string | SearchLine)',
      (n, title, x) => {
        const l = lineOf(typeof x === 'string' ? { to: x } : x);
        if (l.to == null && l.copy == null)
          fail('.entry() needs a title, and an address or { copy: "a text" }');
        for (const to of [l.to, l.beside])
          if (to != null) address(text(to, 'entry'));
        const line = {
          ...l,
          title: text(title, 'entry'),
          words: some(l.words),
        };
        push(n, 'entries', { line });
      },
    ],
    entries: [
      'the entries of a query; a function can say what is in the line',
      '<E>(query: Query<E>, line?: (entry: E, c: Context) => SearchLine | null | undefined)',
      (n, q, row) =>
        push(n, 'entries', { of: query(q), row: row && keep(row, 'entries') }),
    ],
    answer: [
      'asked for each typed letter: it gives a line, an entry, several or nothing; they come first',
      '(answer: (typed: string, c: Context) => Found | Found[] | false | null | undefined)',
      (n, how) => (n.answer = keep(how, 'answer')),
    ],
    start: [
      'its lines are also there before anything is typed',
      '()',
      n => (n.start = true),
    ],
    where: [
      'only these are found',
      '(fits: (entry: T, c: Context) => unknown)',
      (n, fits) => push(n, 'where', keep(fits, 'where')),
    ],
    rank: [
      'how much it counts: 1 is usual, and more comes first',
      '(rank: (entry: T, c: Context) => number)',
      (n, how) => (n.rank = keep(how, 'rank')),
    ],
  },
  link: {
    match: [
      'which words: a pattern such as /RFC \\d+/, or exactly this text',
      '(words: RegExp | string)',
      (n, x) => (n.match = pattern(x, 'match', '/RFC \\d+/')),
    ],
    to: [
      'where they lead: an address or an entry; nothing makes no link',
      '(to: string | ((match: RegExpExecArray, repo: Repo) => string | Entry | null | undefined))',
      (n, x) => (n.to = told(x, 'to')),
    ],
    hint: [
      'what appears when the pointer rests on them',
      '(hint: string | ((match: RegExpExecArray, found: any) => unknown))',
      (n, x) => (n.hint = told(x, 'hint')),
    ],
    must: [
      'marginalia check reports words that lead nowhere',
      '()',
      n => (n.must = true),
    ],
    within: many('within', 'only in these files'),
    ...DOC,
  },
  param: {
    range: [
      'a number from … to …, in steps of …',
      '(from: number, to: number, step?: number)',
      (n, min, max, step = 1) => {
        if (![min, max, step].every(Number.isFinite) || min >= max || step <= 0)
          fail('.range() needs numbers: from, to, and perhaps a step');
        n.range = [min, max, step];
      },
    ],
    choice: [
      'one of these texts',
      '(...texts: (string | string[])[])',
      (n, ...all) => (n.choice = texts(all, 'choice')),
    ],
    toggle: ['yes or no', '()', n => (n.toggle = true)],
    field: [
      'one of the values of a field, or at first none, which is an empty text',
      '(name: string)',
      (n, name) => (n.field = text(name, 'field')),
    ],
    label: one('label', 'what stands beside it'),
    ...DOC,
    start: [
      'its value until a reader sets another',
      '(value: number | string | boolean)',
      (n, x) => (n.start = x),
    ],
  },
  sidebar: {
    file: [
      'files that fit a pattern; the first rule that fits counts',
      '(pattern: string, how: How<FileBuilder>)',
      (n, pattern, how) => {
        const r = placed({ files: text(pattern, 'file') });
        push(n, 'rules', r);
        configure('file', r, how, n);
      },
    ],
  },
  pack: {
    part: [
      'one of its parts: a name, a sentence about it, and a function that gets the site',
      '(name: string, about: string, describe: Part)',
      (n, name, about, f) => {
        text(name, 'part');
        if (n.parts.some(x => x.name === name))
          fail(`the pack "${n.name}" has two parts "${name}"`);
        if (!isFunction(f))
          fail('.part() needs a name, a sentence and a function');
        n.parts.push({ name, about: text(about, 'part'), describe: f });
      },
    ],
  },
  file: {
    label: [
      'what stands there in place of its name',
      '(label: string | ((file: File) => unknown))',
      (n, x) => (n.label = told(x, 'label')),
    ],
    side: [
      'a short text in small letters at the right',
      '(side: string | ((file: File) => unknown))',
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
          if (own) own[2](node, ...args);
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
    if (packs.has(p)) below(b, packs.get(p));
    else if (isFunction(p)) p(b);
    else if (p?.fragment)
      for (const [kind, words] of Object.entries(p.kinds)) {
        if (!Object.hasOwn(KINDS, kind))
          fail(unknown('the grammar', kind, Object.keys(KINDS)));
        Object.assign((more[kind] ??= {}), words);
      }
    else fail('.use() needs a function, a fragment or a pack');
}

// ---- packs. What one says is kept below what the repository says: in a node of its own,
// from which whole(…) takes what the repository does not say
const packs = new WeakMap(), // what .use(…) gets -> the pack, and which of its parts
  sites = new WeakSet(), // nodes of a site, and of what a pack says about it
  lower = new WeakMap(); // site -> pack -> { node, used }
function pack(name, how) {
  const n = placed({ name: text(name, 'pack'), parts: [] });
  configure('pack', n, how);
  if (!n.parts.length) fail(`the pack "${name}" has no part(…)`);
  const all = () => all,
    own = Object.fromEntries(n.parts.map(x => [x.name, { pack: name }]));
  for (const x of n.parts) packs.set(own[x.name], { pack: n, parts: [x] });
  const names = n.parts.map(x => x.name),
    given = new Proxy(all, {
      apply: () => given,
      get: (_, k) =>
        quiet(k) || k === '__esModule'
          ? undefined
          : (own[k] ?? fail(unknown(`the pack "${name}"`, k, names))),
    });
  packs.set(given, { pack: n, parts: n.parts });
  return given;
}
function below(b, { pack, parts }) {
  const site = nodes.get(b);
  if (!sites.has(site)) fail('a pack is for the site: s => s.use(…)');
  const all = lower.get(site) ?? lower.set(site, new Map()).get(site);
  if (!all.has(pack)) {
    const node = placed({});
    sites.add(node);
    all.set(pack, { node, used: new Set() });
  }
  const { node, used } = all.get(pack),
    before = part;
  part = `the pack "${pack.name}"`;
  for (const x of parts) {
    if (used.has(x)) continue;
    used.add(x);
    x.describe(builder('site', node));
  }
  part = before;
}
const sameField = (a, b) => a.name === b.name && a.of === b.of;
const NAMED = {
  records: 'records',
  fields: 'field',
  collections: 'collection',
  pages: 'page',
  links: 'link',
  views: 'view',
  searches: 'search',
};
// The repository's own words, and below them those of the packs. A pack that uses others has
// them below its own words. What is said above takes the place of what is said below with the
// same word, as a whole. taken: whether an address belongs to the settings already.
function whole(site, wrong, taken = () => false) {
  const out = { ...site },
    owner = new Map(), // what counts -> the names of the pack and of those around it
    report = [];
  const recordsOf = node => [
    ...(node.records ?? []),
    ...[...(lower.get(node)?.values() ?? [])].flatMap(x => recordsOf(x.node)),
  ];
  // above: the nodes of what uses this pack, the site first; gone: names of records
  const take = (node, above, names, replaced, gone = []) => {
    // where others have taken the place of records, rules that read them make no sense
    for (const x of recordsOf(node))
      if (above.at(-1).records?.some(y => y.name === x.name))
        gone = [...gone, x.name];
    // was: what counts already; x: what this pack says
    const clash = (word, was, x) => {
      // the two that the same one uses
      const a = owner.get(was),
        i = Math.max(
          0,
          a.findIndex((name, i) => name !== names[i]),
        );
      wrong.push(
        `the packs "${a[i]}" and "${names[i] ?? names.at(-1)}" both have ${word}. ` +
          'Say it yourself, or use only some parts of a pack' +
          (x.at ? `\n  at ${x.at}` : ''),
      );
    };
    for (const [k, x] of Object.entries(node)) {
      if (k === 'cards') out.cards = [...(out.cards ?? []), ...x];
      else if (k === 'sidebar')
        out.sidebar = {
          rules: [...(out.sidebar?.rules ?? []), ...(x.rules ?? [])],
        };
      else if (NAMED[k]) {
        const same = (a, b) =>
            k === 'fields'
              ? sameField(a, b)
              : a.name === b.name || (k === 'pages' && a.address === b.address),
          say = y => `.${NAMED[k]}("${y.name}", …)`;
        for (const y of x) {
          if (gone.includes({ fields: y.of, searches: y.name }[k])) continue;
          const instead = above.flatMap(n => n[k] ?? []).find(z => same(z, y)),
            was = out[k]?.find(z => same(z, y));
          if (instead) {
            if (site[k]?.includes(instead))
              replaced.push(`${say(instead)} at ${instead.at}`);
          } else if (k === 'pages' && taken(y.address))
            replaced.push(`the address ${y.address} in the settings`);
          else if (was) clash(say(was), was, y);
          else {
            out[k] = [...(out[k] ?? []), y];
            owner.set(y, names);
          }
        }
      } else {
        const word = k === 'compile_commands' ? 'compileCommands' : k;
        if (site[k] !== undefined)
          replaced.push(
            `.${word}(…) at ${said.get(site)?.[word]?.at ?? site[k][0]?.at}`,
          );
        else if (above.some(n => n[k] !== undefined)) continue;
        else if (out[k] !== undefined) clash(`.${word}(…)`, k, x);
        else {
          out[k] = x;
          owner.set(k, names);
        }
      }
    }
    for (const [{ name }, { node: n }] of lower.get(node) ?? [])
      take(n, [...above, node], [...names, name], replaced, gone);
  };
  for (const [{ name }, { node, used }] of lower.get(site) ?? []) {
    const replaced = [];
    take(node, [site], [name], replaced);
    report.push({ name, parts: [...used].map(x => x.name), replaced });
  }
  return { site: out, packs: report };
}

// ---- queries: each describes a list. A word gives a new one and leaves the old one as
// it was, so that one can be the beginning of several.
const queries = [];
const query = q =>
  nodes.get(q)?.query ?? fail('this needs a query, such as tickets()');
const steps = {
  where: [
    'only these entries',
    '(fits: (entry: T, c: Context) => unknown)',
    f => ({ where: keep(f, 'where') }),
  ],
  order: [
    'newest, oldest, name, or a function that compares two entries',
    "(order: 'newest' | 'oldest' | 'name' | Compare<T>)",
    o => ({ order: ordered(o, ['newest', 'oldest', 'name']) }),
  ],
  newest: ['the newest first', '()', () => ({ order: 'newest' })],
  take: [
    'only the first ones: how many, or a function that says it',
    '(count: number | ((c: Context) => number))',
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
            made({ from: n.query, ...steps[word][2](...args) });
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
  const kinds = ['range', 'choice', 'toggle', 'field'].filter(k => n[k]);
  if (kinds.length !== 1)
    fail(
      `param "${name}" needs one of range(…), choice(…), toggle() and field(…)`,
    );
  n.start ??= n.toggle ? false : n.field ? '' : (n.choice?.[0] ?? n.range[0]);
  if (!fits(n, n.start)) fail(`${n.start} is no value of param "${name}"`);
  const b = Object.freeze({ name });
  nodes.set(b, n);
  return b;
}
const fits = ({ range, choice, field }, x) =>
  range
    ? typeof x === 'number' && x >= range[0] && x <= range[1]
    : choice
      ? choice.includes(x)
      : typeof x === (field ? 'string' : 'boolean');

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
exports.site = title => {
  const n = { title: text(title, 'site') };
  sites.add(n);
  return builder('site', n);
};
exports.tickets = () => made({ of: 'tickets' });
exports.texts = name =>
  made({ of: 'texts', name: name === undefined ? '' : text(name, 'texts') });
exports.records = name => made({ of: 'records', name: text(name, 'records') });
exports.symbols = files =>
  made({ of: 'symbols', files: text(files, 'symbols') });
exports.param = param;
exports.fragment = (name, kinds) => ({ fragment: name, kinds });
exports.pack = pack;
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
  grammar: () =>
    JSON.stringify(
      Object.entries({ ...KINDS, query: steps }).map(([name, words]) => ({
        name,
        words: Object.entries(words).map(([w, [about, takes]]) => [
          w,
          about,
          takes,
        ]),
      })),
    ),
  THINGS,
  FOUND,
  noRecords,
  address,
  lineOf,
  some,
  functions,
  queries,
  query,
  fits,
  module: known(exports, '"marginalia"'),
  unknown,
  Misuse,
  known,
  fail: s => fail(s),
  documented,
  // of a pack, for marginalia pack list
  parts: x =>
    JSON.stringify(
      packs.get(x).parts.map(({ name, about }) => ({ name, about })),
    ),
  speaks: name => {
    part = name;
  },
  // what one file gives to another: a name that is not there is a mistake
  given: (x, file) => {
    if (!x || typeof x !== 'object' || nodes.has(x)) return x;
    if (Object.getPrototypeOf(x) !== Object.prototype) return x;
    return known(x, file);
  },
  // for a repository without a script
  packed: (all, collections, title, taken) => {
    const s = exports.site(title);
    s.use(...all);
    return described(nodes.get(s), collections, taken);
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
function noRecords(name, all) {
  return all.length
    ? unknown('this repository', name, all).replace('has no', 'has no records')
    : `this repository has no records "${name}". .records("${name}", …) makes them`;
}
// The settings, with the names of the YAML file, and beside them what only a script can
// say. Each part has the line where it stands, for the messages.
// collections: those of the settings, if they are not in the script; taken: as in whole(…)
function described(node, collections, taken) {
  const wrong = [],
    { site, packs: report } = whole(node, wrong, taken),
    {
      tickets,
      pages,
      links,
      cards,
      views,
      searches,
      sidebar,
      fields = [],
      records = [],
      ...settings
    } = site,
    { choose, ...source } = settings.source ?? {},
    lists = [{ of: 'tickets', ...tickets?.list }];
  for (const c of settings.collections ?? []) {
    if (!c.files?.length)
      wrong.push(`collection "${c.name}" has no files(…)\n  at ${c.at}`);
    if (c.list) lists.push({ of: 'collection', name: c.name, ...c.list });
  }
  // without a collection, the settings make one
  const names = collections ??
    settings.collections?.map(c => c.name) ?? ['Documents'];
  const kept = records.map(r => r.name),
    fielded = [...FIELDED, ...kept];
  for (const q of queries)
    if (q.of === 'records' && !kept.includes(q.name))
      wrong.push(noRecords(q.name, kept) + `\n  at ${q.at}`);
    else if (q.of === 'texts' && q.name && !names.includes(q.name))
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
  for (const x of fields)
    if (!fielded.includes(x.of))
      wrong.push(
        `field "${x.name}" is of nothing. It can be of: ${fielded.join(', ')}\n  at ${x.at}`,
      );
  for (const x of records)
    if (FOUND.includes(x.name) || FIELDED.includes(x.name))
      wrong.push(
        `records cannot be called "${x.name}", as what Marginalia has\n  at ${x.at}`,
      );
  for (const p of pages ?? [])
    for (const x of p.params ?? [])
      if (x.field && !fields.some(f => f.name === x.field))
        wrong.push(
          unknown('this repository', x.field, [
            ...new Set(fields.map(f => f.name)),
          ]).replace('has no', 'has no field') + `\n  at ${x.at}`,
        );
  for (const x of searches ?? []) {
    const is = `search "${x.name}"`,
      own = ['entries', 'answer'].filter(k => x[k]);
    if (kept.includes(x.name) && (own.length || x.start))
      wrong.push(
        `${is} is for the records of this name, and cannot have entry(…), ` +
          `entries(…), answer(…) or start(). Give yours another name\n  at ${x.at}`,
      );
    if (![...FOUND, ...kept].includes(x.name) && !own.length)
      wrong.push(
        `${is} finds nothing: it needs entry(…), entries(…) or answer(…). ` +
          unknown('Marginalia', x.name, [...FOUND, ...kept]).replace(
            'has no',
            'has no kind',
          ) +
          `\n  at ${x.at}`,
      );
    if (FOUND.includes(x.name) && (own.length || x.start))
      wrong.push(
        `${is} is a kind of Marginalia, and cannot have entry(…), entries(…), ` +
          `answer(…) or start(). Give yours another name\n  at ${x.at}`,
      );
  }
  for (const l of links ?? [])
    for (const word of ['match', 'to'])
      if (!l[word])
        wrong.push(`link "${l.name}" has no ${word}(…)\n  at ${l.at}`);
  if (wrong.length) fail(wrong.join('\n'), '');
  settings.source = Object.keys(source).length ? source : undefined;
  // each has a name of its own, which the page knows, too
  const docs = [];
  const explained = (of, x) => x?.doc && docs.push({ of, doc: x.doc });
  explained('tickets', tickets);
  for (const c of settings.collections ?? [])
    explained(`collection ${c.name}`, c);
  for (const p of pages ?? []) {
    explained(`page ${p.name}`, p);
    for (const x of p.params ?? []) explained(`param ${p.name}/${x.name}`, x);
  }
  for (const l of links ?? []) explained(`link ${l.name}`, l);
  for (const v of views ?? []) explained(`view ${v.name}`, v);
  settings.collections = settings.collections?.map(({ list, doc, ...c }) => c);
  const withLines = (all = []) => all.map(x => ({ ...x, at: x.at }));
  host.site = {
    collections: names,
    lists: lists.filter(l => l.folders || l.order || l.where),
    pages: withLines(pages),
    links: withLines(links),
    cards: withLines(cards),
    views: withLines(views),
    searches: withLines(searches),
    fields: withLines(fields),
    records: withLines(records),
    sidebar: withLines(sidebar?.rules),
    choose,
    docs,
    packs: report,
  };
  return JSON.stringify({
    settings,
    ...host.site,
    chooses: !!choose,
    symbols: withLines(queries.filter(q => q.files)),
  });
}
return host;
