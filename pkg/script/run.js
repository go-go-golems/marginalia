// The answers to what Go asks. Each question comes as JSON, and so does its answer.
// The functions of the script are called only here. host is what grammar.js gives.
'use strict';

const isName = x => typeof x === 'string' && x.startsWith('fn ');
const f = name => host.functions[+name.slice(3)];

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
  TEXT = guard('a text');
const entry = x => {
  if (!('ticket' in x)) return new Proxy(x, TICKET);
  if (x.ticket) x.ticket = new Proxy(x.ticket, TICKET);
  return new Proxy(x, TEXT);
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
    ...(level.about && { about: String(f(level.about)(key, some) ?? '') }),
    ...folder(
      key,
      String((level.title && f(level.title)(key)) ?? key),
      address + '/' + part(key),
      some,
    ),
  }));
  if (rest.length)
    folders.push(folder(null, level.rest ?? 'Other', address + '/-', rest));
  return { folders };
}

// a mistake in a rule is an answer: the other lists are still right
const place = e => {
  const at = /([^\s(]+\.js):(\d+):\d+/.exec(
    (e.stack ?? '').replace(/marginalia\/\w+\.js:\S+/g, ''),
  );
  return at ? `\n  at ${at[1]}:${at[2]}` : '';
};
return {
  // n: which of the lists that the script describes
  folders(json) {
    const { n, address, entries } = JSON.parse(json),
      l = host.lists[n];
    try {
      let some = entries.map(entry);
      for (const w of l.where ?? []) some = some.filter(x => f(w)(x));
      if (l.order)
        some.sort(isName(l.order) ? f(l.order) : ENTRIES[l.order]);
      return JSON.stringify(split(some, l.folders ?? [], address, []));
    } catch (e) {
      const at = place(e),
        said = String(e?.message ?? e);
      return JSON.stringify({ error: said.includes(at) ? said : said + at });
    }
  },
};
