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
  FILE = guard('a file');

let world = { tickets: [], texts: {} };
const ticketAt = new Map(); // the path of its index.md -> the ticket
// something that lies in the folder of a ticket, which comes as a path
const inTicket = (x, how) => {
  x.ticket = ticketAt.get(x.ticket) ?? null;
  return new Proxy(x, how);
};

// ---- orders. b.date < a.date: the newest first
const compare = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
// 9 comes before 10
const natural = s => s.toLowerCase().replace(/\d+/g, d => d.padStart(15, '0'));
const byName = (a, b) => compare(natural(a), natural(b)) || compare(a, b);
const ENTRIES = {
  newest: (a, b) => compare(b.date, a.date),
  oldest: (a, b) => compare(a.date, b.date),
  name: (a, b) => byName(a.title, b.title),
};
const sorted = (some, order) =>
  [...some].sort(isName(order) ? f(order) : ENTRIES[order]);
const newest = some => some.reduce((d, x) => (x.date > d ? x.date : d), '');
const FOLDERS = {
  name: (a, b) => byName(a.key, b.key),
  newest: (a, b) => compare(newest(b.some), newest(a.some)) || byName(b.key, a.key),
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
function split(some, levels, address, outer) {
  const [level, ...deeper] = levels;
  if (!level) return { list: some.map(x => x.path) };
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
  const folder = (key, title, to, some) => ({
    title,
    to,
    n: some.length,
    ...split(some, deeper, to, [...outer, key]),
  });
  const folders = groups.map(({ key, some }) => ({
    ...(level.about && { about: plain(f(level.about)(key, some)) }),
    ...folder(
      key,
      plain(level.title && f(level.title)(key)) ?? key,
      address + '/' + part(key),
      some,
    ),
  }));
  if (rest.length)
    folders.push(folder(null, level.rest ?? 'Other', address + '/-', rest));
  return { folders };
}

// ---- mistakes. One in a rule is an answer: what the other rules say is still right
const place = e => {
  const at = /([^\s(]+\.js):(\d+):\d+/.exec(
    (e.stack ?? '').replace(/marginalia\/\w+\.js:\S+/g, ''),
  );
  return at ? `\n  at ${at[1]}:${at[2]}` : '';
};
const mistake = e => {
  const at = place(e),
    said = String(e?.message ?? e);
  return said.includes(at) ? said : said + at;
};

const answers = {
  give({ tickets, texts }) {
    ticketAt.clear();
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
