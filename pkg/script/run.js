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
// something that lies in the folder of a ticket, which comes as a path
const inTicket = (x, how) => {
  x.ticket = ticketAt.get(x.ticket) ?? null;
  return new Proxy(x, how);
};

// a text with its metadata and its sections
const documentOf = doc => {
  const sections = doc.sections.map(s => Object.freeze(new Proxy(s, SECTION)));
  return inTicket({ ...doc, sections: Object.freeze(sections) }, DOCUMENT);
};

// ---- orders. b.date < a.date: the newest first
const compare = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
// 9 comes before 10
const natural = s => s.toLowerCase().replace(/\d+/g, d => d.padStart(15, '0'));
const byName = (a, b) => compare(natural(a), natural(b)) || compare(a, b);
const called = x => ('line' in x ? x.name : x.title); // a symbol has a line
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
  if ('line' in x) return `/src/${path(x.path)}#L${x.line}`;
  return 'topics' in x
    ? '/ticket/' + encodeURIComponent(x.id)
    : '/doc/' + path(x.path);
};
// a line to press; more: what a rule says about it
const row = (x, more) => {
  const symbol = 'line' in x,
    { to = x, title = called(x), side, about } = more ?? {};
  return {
    to: url(to),
    title: plain(title),
    side: plain(side ?? (symbol ? x.kind : 'topics' in x ? x.id : x.date)),
    about: plain(about),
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
      if (q.name && !collections.includes(q.name))
        host.fail(host.unknown('texts()', q.name, collections));
      let some = q.from
        ? ask(q.from)
        : q.of === 'tickets'
          ? world.tickets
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
            facts: b.facts
              .map(([name, value]) => [name, plain(f(value)(...thing, c))])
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

  give({ tickets, texts }) {
    ticketAt.clear();
    symbols.clear();
    world = {
      tickets: Object.freeze(tickets.map(x => new Proxy(x, TICKET))),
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
        ({ name, label, range, choice, start, ...x }) => ({
          name,
          label: label ?? name,
          range,
          choice,
          start,
          value: valueOf({ name, range, choice, start, ...x }, set),
        }),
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
