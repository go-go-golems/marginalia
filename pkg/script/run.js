// The answers to what Go asks. Each question comes as JSON, and so does its answer.
// The functions of the script are called only here. host is what grammar.js gives.
'use strict';

const isName = x => typeof x === 'string' && x.startsWith('fn ');
const f = name => host.functions[+name.slice(3)];
// what a function gives for a place that shows a text; nothing leaves it empty
const plain = x => (x == null || x === '' ? undefined : String(x));

// ---- entries. Go gives them once after each change.

// An entry says so when a script asks for a field that it does not have, or
// writes one. Nothing is walked through beforehand: that took most of the time.
const guard = what => ({
  get(o, k) {
    if (typeof k === 'symbol' || k === 'toJSON' || Object.hasOwn(o, k)) {
      const v = o[k];
      return Array.isArray(v) ? Object.freeze(v) : v;
    }
    throw new host.Misuse(host.unknown(what, k, Object.keys(o)), '');
  },
  set(_, k) {
    throw new host.Misuse(
      `${what} is only for reading: "${String(k)}" cannot be set`,
      '',
    );
  },
});
const TICKET = guard('a ticket'),
  TEXT = guard('a text'),
  FILE = guard('a file'),
  DOCUMENT = guard('a document'),
  SECTION = guard('a section'),
  CONTEXT = guard('the context'),
  PARAMS = guard('c.params');

host.guard = guard;
let world = { tickets: [], texts: {} };
const SYMBOL = guard('a symbol'),
  symbols = new Map(); // what was asked for -> its answer, until something changes
// Go looks them up when a rule needs them: there can be many thousands
const lookUp = (what, x) => {
  const key = what + ' ' + x;
  if (!symbols.has(key))
    symbols.set(
      key,
      Object.freeze(
        JSON.parse(host.symbols(what, x)).map(s => new Proxy(s, SYMBOL)),
      ),
    );
  return symbols.get(key);
};
// for rules that look for one entry, by its name or with a function
const which = (x, field) => (typeof x === 'function' ? x : y => y[field] === x);
const REPO = new Proxy(
  {
    // two tickets can have one name: then it is the newest
    ticket: id =>
      sorted(world.tickets.filter(which(id, 'id')), 'newest')[0] ?? null,
    text: path =>
      Object.values(world.texts).flat().find(which(path, 'path')) ?? null,
    symbol: name => lookUp('named', String(name))[0] ?? null,
  },
  guard('repo'),
);
const ticketAt = new Map(); // the path of its index.md -> the ticket
// something that is computed when it is read for the first time
const lazy = (o, k, make) =>
  Object.defineProperty(o, k, {
    enumerable: true,
    configurable: true,
    get() {
      const value = make();
      Object.defineProperty(o, k, { enumerable: true, value });
      return value;
    },
  });
// something that lies in the folder of a ticket, which comes as a path
const inTicket = (x, how) => {
  const ticket = (x.ticket = ticketAt.get(x.ticket) ?? null);
  lazy(x, 'fields', () => fieldsOf([inText(x.path), ofTicket(ticket)]));
  return new Proxy(x, how);
};

// Where a section or a record leads. They are no entries with an address of their own.
const addresses = new WeakMap();
const sectionsOf = (file, all) =>
  Object.freeze(
    all.map(s => {
      const x = Object.freeze(new Proxy(s, SECTION));
      addresses.set(x, `/doc/${path(file)}#L${s.line}`);
      return x;
    }),
  );
// a text with its metadata and its sections
const documentOf = doc =>
  inTicket({ ...doc, sections: sectionsOf(doc.path, doc.sections) }, DOCUMENT);

// ---- records, and fields
// What is computed from one document alone is kept until its file changes: a large
// repository has hundreds of diaries, and to cut all of them into steps takes a second.
const kept = new Map(), // path -> { stamp, results: key -> { value } or { mistake } }
  // these only until something changes:
  collected = new Map(), // name of records -> { items, mistakes }
  values = new Map(), // rule for a field -> entry -> its values
  choices = new Map(), // name of a field -> all its values
  given = new Map(); // what a program gets from the rules of its repository
const ownOf = new WeakMap(); // a record of these -> the values of its own fields
let documents = null; // path -> a text with the stamp of its file
const allTexts = () =>
  (documents ??= new Map(JSON.parse(host.documents()).map(t => [t.path, t])));
const ALONE = {
  ...DOCUMENT,
  get(o, k) {
    if (k === 'ticket' || k === 'fields')
      throw new host.Misuse(
        `a rule for records, or for a field of texts, cannot read ".${k}": it gets ` +
          'the document alone, and is asked again only when its file changes. Other ' +
          `rules can ask the record: r.${k}`,
        '',
      );
    return DOCUMENT.get(o, k);
  },
};
function alone({ stamp, ...t }, key, compute) {
  let k = kept.get(t.path);
  if (k?.stamp !== stamp) kept.set(t.path, (k = { stamp, results: new Map() }));
  if (!k.results.has(key)) {
    const r = {},
      late = host.apart(() => {
        const d = { ...t, name: t.path.split('/').at(-1) };
        delete d.ticket;
        lazy(d, 'front', () => JSON.parse(host.front(t.path)));
        lazy(d, 'text', () => host.text(t.path));
        lazy(d, 'sections', () =>
          sectionsOf(t.path, JSON.parse(host.sections(t.path))),
        );
        try {
          r.value = compute(new Proxy(d, ALONE));
        } catch (e) {
          r.mistake = mistake(e);
        }
      });
    if (late) r.mistake = late;
    k.results.set(key, r);
  }
  return k.results.get(key);
}

// what a rule for records gives for one document, as data: nothing of the document stays
const GIVEN = ['path', 'ticket', 'fields'];
const itemsOf = (r, d) => {
  const all = f(r.find)(d) ?? [];
  if (!Array.isArray(all))
    host.fail(`records "${r.name}" need a list, such as d.sections.map(…)`);
  return all
    .filter(x => x != null && x !== false && x !== '')
    .map(x => {
      if (typeof x !== 'object' || Array.isArray(x) || !plain(x.title))
        host.fail('a record needs an object with a title: { title: …, to: … }');
      for (const k of GIVEN)
        if (Object.hasOwn(x, k))
          host.fail(`a record gets "${k}" by itself: give yours another name`);
      const data = {
        ...x,
        title: String(x.title).replace(/\s+/g, ' ').trim(),
        to: host.address(
          Number.isInteger(x.to) && x.to > 0
            ? `${url(d)}#L${x.to}`
            : url(x.to ?? d),
        ),
      };
      return JSON.parse(JSON.stringify(data));
    });
};
// A program has no rules for this, but its repository can have some. They run elsewhere, and
// give what they find: these rules have a name, and no function.
let others = null;
const site = () =>
  host.site?.records ? host.site : (others ??= JSON.parse(host.others()));
const theirs = of => {
  if (!given.has(of)) given.set(of, JSON.parse(host.theirs(of)));
  return given.get(of);
};
const wrongOf = (of, rule) => {
  const said = theirs(of).mistakes?.find(x => x.startsWith(rule));
  if (said) throw new host.Misuse(said, '');
};

function recordsOf(name) {
  if (collected.has(name)) return collected.get(name);
  const all = site().records,
    r = all.find(r => r.name === name);
  if (!r)
    host.fail(
      host.noRecords(
        name,
        all.map(r => r.name),
      ),
    );
  const items = [],
    mistakes = [],
    keys = new Set(['side', 'about']), // what at least one of them can have
    what = `a record of "${name}"`,
    how = {
      ...guard(what),
      get(o, k) {
        if (Object.hasOwn(o, k) || keys.has(k)) return o[k];
        if (typeof k === 'symbol' || k === 'toJSON') return undefined;
        const all = new Set([...Object.keys(o), ...keys]);
        throw new host.Misuse(host.unknown(what, k, [...all]), '');
      },
    };
  const add = (path, ticket, data) => {
    const o = { ...data, path, ticket },
      x = new Proxy(o, how);
    for (const k of Object.keys(data)) keys.add(k);
    lazy(o, 'fields', () =>
      fieldsOf([{ of: name, x }, inText(path), ofTicket(ticket)]),
    );
    addresses.set(x, o.to);
    items.push(x);
    return x;
  };
  if (!r.find) {
    wrongOf(name, `records "${name}"`);
    for (const { path, ticket, fields, ...data } of theirs(name).items)
      ownOf.set(add(path, ticketAt.get(ticket) ?? null, data), fields);
  } else
    for (const p of JSON.parse(host.matching(JSON.stringify(r.files)))) {
      const t = allTexts().get(p),
        ticket = ticketAt.get(t.ticket) ?? null,
        { value, mistake } = alone(t, `records ${name}`, d => itemsOf(r, d));
      if (mistake) mistakes.push(`records "${name}", ${p}: ${mistake}`);
      for (const data of value ?? [])
        add(p, ticket, {
          ...data,
          date: data.date ?? (t.date || ticket?.date || ''),
        });
    }
  const out = { items: Object.freeze(items), mistakes };
  collected.set(name, out);
  return out;
}

const rulesOf = of => site().fields.filter(r => r.of === of);
const inText = path => ({ of: 'text', path }),
  ofTicket = x => ({ of: 'ticket', x });
// What one rule gives for a ticket, a record or a text.
function valuesOf(rule, { of, x, path }) {
  if (!rule.value) {
    wrongOf(of, `field "${rule.name}"`);
    const own = ownOf.get(x) ?? theirs(of).values?.[path ?? x?.path];
    return own?.[rule.name] ?? [];
  }
  if (of === 'text') {
    const t = allTexts().get(path);
    if (!t) return [];
    const { value, mistake } = alone(t, `field ${rule.name}`, d =>
      host.some(f(rule.value)(d)),
    );
    if (mistake)
      throw new host.Misuse(`field "${rule.name}", ${path}: ${mistake}`, '');
    return value;
  }
  if (!x) return [];
  const all = values.get(rule) ?? values.set(rule, new Map()).get(rule);
  if (!all.has(x)) {
    all.set(x, null);
    try {
      all.set(x, Object.freeze(host.some(f(rule.value)(x))));
    } catch (e) {
      all.delete(x);
      const said = mistake(e);
      throw new host.Misuse(
        said.startsWith('field "') ? said : `field "${rule.name}": ${said}`,
        '',
      );
    }
  }
  return (
    all.get(x) ?? host.fail(`the field "${rule.name}" asks for its own value`)
  );
}
// x.fields. The first of these has the say: a record, then its text, then its ticket.
const FIELDS = guard('.fields');
const fieldsOf = layers => {
  const o = {},
    own = layers.flatMap(l => rulesOf(l.of).map(rule => [rule, l]));
  for (const name of new Set(own.map(([rule]) => rule.name)))
    lazy(o, name, () => {
      for (const [rule, l] of own)
        if (rule.name === name) {
          const v = valuesOf(rule, l);
          if (v.length) return v;
        }
      return [];
    });
  return new Proxy(o, FIELDS);
};
// The values of all rules for these, by what key gives for one. A rule with a mistake has
// none, but for texts only the one with the mistake.
function ownFields(of, all, key) {
  const out = {},
    mistakes = [];
  for (const rule of rulesOf(of)) {
    const some = [];
    let wrong = '';
    for (const l of all)
      try {
        const v = valuesOf(rule, l);
        if (v.length) some.push([key(l), v]);
      } catch (e) {
        if (of === 'text') mistakes.push(mistake(e));
        else {
          wrong = mistake(e);
          break;
        }
      }
    if (wrong) {
      mistakes.push(wrong);
      continue;
    }
    for (const [k, v] of some) (out[k] ??= {})[rule.name] = v;
  }
  return { values: out, mistakes };
}
const fieldsIn = of =>
  ownFields(of, having(of), l => (of === 'text' ? l.path : l.x.path));
// what has this field by a rule of its own
const having = of =>
  of === 'ticket'
    ? world.tickets.map(ofTicket)
    : of === 'text'
      ? [...allTexts().keys()].map(inText)
      : recordsOf(of).items.map((x, i) => ({ of, x, i }));
// all values of a field, those of the most things first
function choicesOf(name) {
  if (!choices.has(name)) {
    const n = new Map();
    for (const rule of host.site.fields.filter(r => r.name === name))
      for (const l of having(rule.of))
        for (const v of new Set(valuesOf(rule, l)))
          n.set(v, (n.get(v) ?? 0) + 1);
    choices.set(
      name,
      [...n.keys()].sort((a, b) => n.get(b) - n.get(a) || byName(a, b)),
    );
  }
  return choices.get(name);
}

// ---- orders. b.date < a.date: the newest first
const compare = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
// 9 comes before 10
const natural = s => s.toLowerCase().replace(/\d+/g, d => d.padStart(15, '0'));
const byName = (a, b) => compare(natural(a), natural(b)) || compare(a, b);
// a symbol has a line. A record can have what its author likes
const isSymbol = x => !addresses.has(x) && 'line' in x;
const called = x => (isSymbol(x) ? x.name : x.title);
const ENTRIES = {
  newest: (a, b) => compare(b.date, a.date),
  oldest: (a, b) => compare(a.date, b.date),
  name: (a, b) => byName(called(a), called(b)),
};
const sorted = (some, order) =>
  [...some].sort(isName(order) ? f(order) : ENTRIES[order]);
const newest = some => some.reduce((d, x) => (x.date > d ? x.date : d), '');
const FOLDERS = {
  name: (a, b) => byName(a.key, b.key),
  newest: (a, b) =>
    compare(newest(b.some), newest(a.some)) || byName(b.key, a.key),
  size: (a, b) => b.some.length - a.some.length || byName(a.key, b.key),
};

// ---- folders
// A key as a part of an address. A browser removes "." and "..", and "-" is the
// folder for the rest.
const part = key =>
  (/^(\.\.?|-|~.*)$/s.test(key) ? '~' : '') + encodeURIComponent(key);
// the folders of an entry; one that is named twice counts once
const keysOf = (by, x, outer) => {
  const k = by(x, outer),
    all = Array.isArray(k) ? k : [k];
  return new Set(all.filter(s => s != null && s !== '').map(String));
};
// address: of the list, or null for folders on a page, which have none. There, the
// entries are lines to press, and in a list they are paths
function split(some, levels, address, outer) {
  const [level, ...deeper] = levels;
  if (!level)
    return address === null
      ? { rows: some.map(x => row(x)) }
      : { list: some.map(x => x.path) };
  if (some.length <= (level.above ?? 0))
    return split(some, deeper, address, outer);
  const at = new Map(),
    rest = [];
  for (const x of some) {
    const keys = keysOf(f(level.by), x, outer);
    if (!keys.size) rest.push(x);
    for (const k of keys)
      if (at.has(k)) at.get(k).push(x);
      else at.set(k, [x]);
  }
  const groups = [...at].map(([key, some]) => ({ key, some }));
  groups.sort(
    isName(level.order)
      ? (a, b) => f(level.order)(a.key, b.key)
      : FOLDERS[level.order ?? 'name'],
  );
  const folder = (key, title, end, some) => {
    const to = address === null ? null : address + '/' + end;
    return {
      title,
      ...(to && { to }),
      n: some.length,
      ...split(some, deeper, to, [...outer, key]),
    };
  };
  const folders = groups.map(({ key, some }) => ({
    ...(level.about && { about: plain(f(level.about)(key, some)) }),
    ...folder(
      key,
      plain(level.title && f(level.title)(key)) ?? key,
      part(key),
      some,
    ),
  }));
  if (rest.length) folders.push(folder(null, level.rest ?? 'Other', '-', rest));
  return { folders };
}

// ---- mistakes. One in a rule is an answer: what the other rules say is still right
const place = e => {
  const at = /([^\s(]+\.js):(\d+):\d+/.exec(
    (e.stack ?? '').replace(/marginalia\/\w+\.js:\S+/g, ''),
  );
  // a file of a pack has an absolute path
  return at ? `\n  at ${at[1].replace(/^\//, '')}:${at[2]}` : '';
};
const mistake = e => {
  const at = place(e),
    said = String(e?.message ?? e);
  return said.includes(at) ? said : said + at;
};

// ---- pages
const path = s => s.split('/').map(encodeURIComponent).join('/');
// where an entry leads, or an address that a rule gives. Go looks at them again
const url = x => {
  if (x == null || typeof x === 'string') return x || undefined;
  if (typeof x !== 'object')
    throw new host.Misuse(`${x} is neither an address nor an entry`, '');
  if (addresses.has(x)) return addresses.get(x);
  if ('line' in x) return `/src/${path(x.path)}#L${x.line}`;
  return 'topics' in x
    ? '/ticket/' + encodeURIComponent(x.id)
    : '/doc/' + path(x.path);
};
const own = (x, k) => (Object.hasOwn(x, k) ? x[k] : undefined);
// a line to press; more: what a rule says about it
const row = (x, more) => {
  const { to = x, title = called(x), side, about } = more ?? {},
    record = addresses.has(x) && x; // it has said itself what is in its line
  return {
    to: url(to),
    title: plain(title),
    side: plain(
      side ??
        (record
          ? (own(x, 'side') ?? x.ticket?.id ?? x.date)
          : isSymbol(x)
            ? x.kind
            : 'topics' in x
              ? x.id
              : x.date),
    ),
    about: plain(about ?? (record ? own(x, 'about') : undefined)),
  };
};

// What rules for a page get: the parameters, the day, and the entries of a query. Each
// query is computed once for an answer, however many blocks use it.
function context(more) {
  const memo = new Map(),
    ask = id => {
      if (memo.has(id)) return memo.get(id);
      const q = host.queries[+id.slice(2)],
        { collections } = host.site;
      // one that is made while the page is open: the others are looked at before
      if (q.of === 'texts' && q.name && !collections.includes(q.name))
        host.fail(host.unknown('texts()', q.name, collections));
      let some = q.from
        ? ask(q.from)
        : q.of === 'tickets'
          ? world.tickets
          : q.of === 'records'
            ? recordsOf(q.name).items
            : q.of === 'symbols'
              ? lookUp('in', q.files)
              : q.name
                ? (world.texts[q.name] ?? [])
                : collections.flatMap(k => world.texts[k] ?? []);
      if (q.where) some = some.filter(x => f(q.where)(x, c));
      if (q.order) some = sorted(some, q.order);
      if (q.take !== undefined)
        some = some.slice(0, isName(q.take) ? f(q.take)(c) : q.take);
      memo.set(id, Object.freeze(some));
      return some;
    },
    c = new Proxy({ ...more, get: q => ask(host.query(q)) }, CONTEXT);
  return { c, ask };
}
// for a program, which has no page
host.entries = (q, today) => context({ params: {}, today }).ask(host.query(q));
// A mistake in a block stands in its place. thing: what a card or a head is about; its
// functions get it before the context.
const draw = (blocks, what, { c, ask }, ...thing) =>
  (blocks ?? []).map(b => {
    const { kind } = b;
    try {
      switch (kind) {
        case 'text':
          return { kind, text: String(f(b.text)(...thing, c) ?? '') };
        case 'list':
          return {
            kind,
            rows: ask(b.of).map(x => row(x, b.row && f(b.row)(x, c))),
          };
        case 'table':
          return {
            kind,
            head: b.head,
            body: ask(b.of).map(x =>
              b.columns.map(name => plain(f(name)(x, c)) ?? ''),
            ),
          };
        case 'folders':
          return { kind, ...split(ask(b.of), b.levels, null, []) };
        case 'section':
          return {
            kind,
            title: b.title,
            blocks: draw(b.blocks, what, { c, ask }, ...thing),
          };
        case 'facts':
          return {
            kind,
            facts: (b.of
              ? Object.entries(f(b.of)(...thing, c) ?? {})
              : b.facts.map(([name, x]) => [name, f(x)(...thing, c)])
            )
              .map(([name, x]) => [
                name,
                plain(Array.isArray(x) ? x.join(', ') : x),
              ])
              .filter(([, value]) => value !== undefined),
          };
      }
      return b;
    } catch (e) {
      return { kind: 'mistake', text: `${what}: ${mistake(e)}` };
    }
  });
// what a reader has set, as it stands in the address. Everybody can write an address:
// what is no value of the parameter counts as not set
function valueOf(p, set) {
  const s = set[p.name],
    x = p.range
      ? s?.trim() && +s
      : p.choice
        ? s
        : s === undefined
          ? s
          : s === '1';
  return host.fits(p, x) ? x : p.start;
}

// ---- searching
const PAGE = guard('a page'),
  OWN = guard('a line');
// A mistake names the place in a function, or else that of .search(…)
const within = (r, answer) => {
  try {
    return answer();
  } catch (e) {
    const said = mistake(e);
    throw new host.Misuse(
      /\n  at /.test(said) ? said : `${said}\n  at ${r.at}`,
      '',
    );
  }
};
// the rank of one that is found: null if it is left out
const weighed = (r, x, c) => {
  if (!(r.where ?? []).every(w => f(w)(x, c))) return null;
  const rank = r.rank ? f(r.rank)(x, c) : 1;
  if (!(Number.isFinite(rank) && rank >= 0))
    host.fail(`.rank() has to give a number, such as 1.5, and not ${rank}`);
  return rank;
};
// x: the entry, if there is one; more: what a function says about it
const found = (x, more) => {
  const { copy, beside, words, ...l } = host.lineOf(more),
    { to, title, side, about } = x
      ? row(x, l)
      : { ...l, to: url(l.to), title: plain(l.title) };
  if (!title) host.fail('a line needs a title');
  if (!to && copy == null)
    host.fail(`the line "${title}" needs "to" or "copy"`);
  return {
    to: copy == null ? host.address(to) : '',
    title,
    side: plain(side) ?? '',
    about: plain(about) ?? '',
    copy: plain(copy) ?? '',
    beside: beside == null ? '' : host.address(url(beside)),
    words: host.some(words),
  };
};

const answers = {
  // what .search(…) says about things that Marginalia finds
  weigh({ n, things, today }) {
    const r = host.site.searches[n],
      { c } = context({ params: {}, today }),
      entry = {
        page: x => new Proxy(x, PAGE),
        ticket: path => ticketAt.get(path),
        text: x => inTicket(x, TEXT),
        passage: x => inTicket(x, TEXT),
        symbol: x => new Proxy(x, SYMBOL),
        file: x => inTicket(x, FILE),
        commit: x => new Proxy(x, guard('a commit')),
      }[r.name];
    return within(r, () => things.map(x => weighed(r, entry(x), c)));
  },
  // the lines of a kind of its own
  lines({ n, today }) {
    const r = host.site.searches[n],
      { c, ask } = context({ params: {}, today }),
      out = [],
      add = (x, line) => {
        const rank = weighed(r, x ?? new Proxy(line, OWN), c);
        if (rank !== null) out.push({ ...line, rank });
      };
    return within(r, () => {
      for (const { of, row, line } of r.entries ?? [])
        if (line) add(null, found(null, line));
        else for (const x of ask(of)) add(x, found(x, row && f(row)(x, c)));
      return out;
    });
  },
  // what it says to the typed text
  typed({ n, typed, today }) {
    const r = host.site.searches[n],
      { c } = context({ params: {}, today });
    return within(r, () => {
      const out = [];
      for (const x of [f(r.answer)(typed, c)].flat()) {
        if (x == null || x === false || x === '') continue;
        const entry = typeof x === 'object' && 'path' in x,
          line = entry ? found(x) : found(null, x);
        // they come first anyway, in this order. So a rank only says whether one counts
        if (weighed(r, entry ? x : new Proxy(line, OWN), c)) out.push(line);
      }
      return out;
    });
  },

  // Everything that all things of one kind have by rules of their own: by the path
  fields: ({ of }) => fieldsIn(of),
  // the records of one name, as lines
  records({ name, today }) {
    const { items, mistakes } = recordsOf(name),
      r = host.site.searches.find(x => x.name === name),
      { c } = context({ params: {}, today }),
      rank = x => (r ? within(r, () => weighed(r, x, c)) : 1),
      { values, mistakes: more } = ownFields(name, having(name), l => l.i);
    return {
      mistakes: [...mistakes, ...more],
      items: items
        .map((x, i) => ({
          ...row(x),
          date: x.date,
          path: x.path,
          rank: rank(x),
          fields: values[i] ?? {},
        }))
        .filter(x => x.rank !== null),
    };
  },

  // the same for a program: with everything that the rules have given
  whole({ of }) {
    if (of === 'ticket' || of === 'text') return fieldsIn(of);
    const { items, mistakes } = recordsOf(of),
      { values, mistakes: more } = ownFields(of, having(of), l => l.i);
    return {
      mistakes: [...mistakes, ...more],
      items: items.map((x, i) => {
        const out = { path: x.path, ticket: x.ticket?.path };
        for (const k of Object.keys(x)) if (!GIVEN.includes(k)) out[k] = x[k];
        return { ...out, fields: values[i] ?? {} };
      }),
    };
  },

  give({ tickets, texts }) {
    ticketAt.clear();
    symbols.clear();
    for (const m of [collected, values, choices, given]) m.clear();
    documents = others = null;
    world = {
      tickets: Object.freeze(
        tickets.map(x => {
          const t = new Proxy(x, TICKET);
          lazy(x, 'fields', () => fieldsOf([ofTicket(t)]));
          return t;
        }),
      ),
      texts: {},
    };
    for (const x of world.tickets) ticketAt.set(x.path, x);
    for (const [name, some] of Object.entries(texts))
      world.texts[name] = Object.freeze(some.map(x => inTicket(x, TEXT)));
  },

  // n: which of the lists that the script describes
  folders({ n, address }) {
    const l = host.site.lists[n];
    let some = l.of === 'tickets' ? world.tickets : (world.texts[l.name] ?? []);
    for (const w of l.where ?? []) some = some.filter(x => f(w)(x));
    if (l.order) some = sorted(some, l.order);
    return split(some, l.folders ?? [], address, []);
  },

  // Each of all is a spelling that Go has found: n is the number of its rule, m what the
  // pattern has matched.
  links(all) {
    return all.map(({ n, m, groups }) => {
      const l = host.site.links[n],
        match = m.map(x => x ?? undefined);
      match.groups = groups;
      try {
        const entry = f(l.to)(match, REPO),
          to = url(entry);
        if (!to) return {};
        host.address(to);
        return { to, hint: l.hint && plain(f(l.hint)(match, entry)) };
      } catch (e) {
        return { problem: `link "${l.name}": ${mistake(e)}` };
      }
    });
  },

  // What a link leads to is thing, or for a ticket the one at this path. A link by a rule
  // of the script has also the words in the text, and where they lead.
  card({ kind, path, view, thing, rule, word, to, from, today }) {
    const c = context({ params: {}, from, today }),
      x =
        kind === 'ticket'
          ? ticketAt.get(path)
          : kind === 'text'
            ? documentOf(thing)
            : kind === 'file'
              ? inTicket(thing, FILE)
              : thing && new Proxy(thing, guard(`a ${kind}`)),
      first = (name, x) => {
        const card =
          x &&
          host.site.cards.find(
            k => k.name === name && (k.where ?? []).every(w => f(w)(x, c.c)),
          );
        return card && draw(card.blocks, `card "${name}"`, c, x);
      };
    return (
      (!host.THINGS.includes(rule) &&
        first(rule, new Proxy({ word, to }, guard('a link')))) ||
      (view && first(view, x)) ||
      first(kind, x) ||
      null
    );
  },

  // set: what stands behind the ? in its address
  page({ n, set, today }) {
    const p = host.site.pages[n],
      params = (p.params ?? []).map(
        ({ name, label, range, choice, field, start, ...x }) => {
          if (field) choice = ['', ...choicesOf(field)];
          return {
            name,
            label: label ?? name,
            range,
            choice,
            start,
            value: valueOf({ name, range, choice, start, ...x }, set),
          };
        },
      ),
      values = new Proxy(
        Object.fromEntries(params.map(x => [x.name, x.value])),
        PARAMS,
      );
    return {
      title: p.name,
      about: p.about,
      params,
      blocks: draw(
        p.blocks,
        `page "${p.name}"`,
        context({ params: values, today }),
      ),
    };
  },

  // What the script says about one of its parts, as blocks
  doc({ of, today }) {
    const d = host.site.docs.find(d => d.of === of);
    if (!d) return null;
    const { c } = context({ params: {}, today }),
      { text, example, see } = host.documented(f(d.doc)(c));
    return [
      { kind: 'text', text: text ?? '' },
      {
        kind: 'facts',
        facts: [
          ['Example', example && `\`${example}\``],
          // the name of a file becomes a link by itself, wherever it stands
          [
            'See',
            see &&
              (/^(\/|https?:)/.test(see) ? `[${see}](${see})` : `\`${see}\``),
          ],
        ].filter(([, x]) => x),
      },
    ].filter(b => b.text || b.facts?.length);
  },

  // Which of the symbols a word means: words gives all of them for each word, and the
  // answer has the place of one.
  choose({ words, text }) {
    const out = {},
      choose = f(host.site.choose);
    for (const [word, all] of Object.entries(words)) {
      const some = Object.freeze(all.map(s => new Proxy(s, SYMBOL))),
        x = choose(word, some, text);
      if (x == null) continue;
      const n = some.indexOf(x);
      if (n < 0)
        throw new host.Misuse(
          `choose has to give one of the symbols for "${word}", or null`,
          '',
        );
      out[word] = n;
    }
    return out;
  },

  // How a document is shown. Its sections are named by their first line.
  view({ n, doc, today }) {
    const v = host.site.views[n],
      d = documentOf(doc),
      sections = d.sections,
      top = { level: 0, inside: [] },
      way = [top],
      out = { sections: {}, problems: [] };
    for (const s of sections) {
      while (way.at(-1).level >= s.level) way.pop();
      const x = { s, level: s.level, inside: [] };
      way.at(-1).inside.push(x);
      way.push(x);
    }
    // those that fit change places among themselves, and take along what is in them
    const turn = (x, fit, order) => {
      const some = x.inside.filter(y => fit.includes(y.s));
      if (isName(order)) some.sort((a, b) => f(order)(a.s, b.s));
      else some.reverse();
      x.inside = x.inside.map(y => (fit.includes(y.s) ? some.shift() : y));
      for (const y of x.inside) turn(y, fit, order);
    };
    for (const r of v.sections ?? []) {
      const { text, source, flags } = r.match,
        p = text ?? new RegExp(source, flags.replace(/[gy]/g, '')),
        fit = Object.freeze(
          sections.filter(s => (text ? s.title === text : p.test(s.title))),
        ),
        said = (x, s) => x === true || (!!x && !!f(x)(s, fit));
      try {
        for (const s of fit) {
          const own = (out.sections[s.line] ??= {});
          if (said(r.fold, s)) own.fold = true;
          if (said(r.hide, s)) own.hide = true;
          if (r.about) own.about = plain(f(r.about)(s, fit));
        }
        if (r.order) turn(top, fit, r.order);
      } catch (e) {
        out.problems.push(`view "${v.name}": ${mistake(e)}`);
      }
    }
    const lines = x => x.inside.flatMap(y => [y.s.line, ...lines(y)]);
    if (v.sections?.some(r => r.order)) out.order = lines(top);
    if (v.head)
      out.head = draw(
        v.head.blocks,
        `view "${v.name}"`,
        context({ params: {}, today }),
        d,
      );
    return out;
  },

  // each file comes with the number of the rule that fits it
  labels(files) {
    const names = {},
      problems = new Map();
    for (const { rule, ...x } of files) {
      const r = host.site.sidebar[rule];
      try {
        const file = inTicket(x, FILE),
          said = k => plain(r[k] && f(r[k])(file)),
          own = { label: said('label'), side: said('side') };
        if (own.label || own.side) names[x.path] = own;
      } catch (e) {
        if (!problems.has(rule))
          problems.set(rule, `sidebar, "${r.files}": ${mistake(e)}`);
      }
    }
    return { names, problems: [...problems.values()] };
  },
};
return Object.fromEntries(
  Object.entries(answers).map(([name, answer]) => [
    name,
    json => {
      try {
        return JSON.stringify(answer(JSON.parse(json)) ?? null);
      } catch (e) {
        return JSON.stringify({ error: mistake(e) });
      }
    },
  ]),
);
