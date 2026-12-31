// The answers to what Go asks. Go gives a snapshot of the repository once for each
// change; each question below returns JSON. Functions of the script are called only here.
"use strict";
let world = { tickets: [], texts: {}, today: "" };
const ir = () => exports._ir(), f = id => exports._functions[+id.slice(3)];
const isFn = x => typeof x === "string" && x.startsWith("fn ");
// An entry says so when a script asks for a field that it does not have, or writes one.
// Nothing is walked through beforehand: that took most of the time.
const guard = what => ({
  get(o, k) {
    if (typeof k === "symbol" || k === "toJSON" || Object.hasOwn(o, k)) { const v = o[k]; return v && typeof v === "object" ? Object.freeze(v) : v; }
    throw new exports._Misuse(exports._unknown(what, k, Object.keys(o)), "");
  },
  set(_, k) { throw new exports._Misuse(`${what} is only for reading: "${String(k)}" cannot be set`, ""); },
});
const entries = (list, what) => { const g = guard(what); return Object.freeze(list.map(x => new Proxy(x, g))); };
exports._give = json => {
  const w = JSON.parse(json);
  world = { today: w.today, symbols: Object.fromEntries(Object.entries(w.symbols ?? {}).map(([k, l]) => [k, entries(l, "a symbol")])), tickets: entries(w.tickets, "a ticket"), texts: Object.fromEntries(Object.entries(w.texts).map(([k, l]) => [k, entries(l, "a text")])) };
};
// a mistake in one part is shown there, and leaves the others as they are
const safely = (what, g) => {
  try { return g(); } catch (e) {
    const at = /([^\s(]+\.js):(\d+):\d+/.exec((e.stack ?? "").replace(/marginalia\/\w+\.js:\S+/g, ""));
    return { error: `${what}: ${e.message ?? e}${at ? `\n  at ${at[1]}:${at[2]}` : ""}` };
  }
};
const enc = encodeURIComponent;
// A key as a part of an address. A browser removes "." and "..", and "-" is the folder for the rest.
const seg = key => (/^(\.\.?|-|~.*)$/s.test(key) ? "~" : "") + enc(key);
const url = x => x == null ? null : typeof x === "string" ? x : "kind" in x ? "/name/" + enc(x.id) : "id" in x ? "/ticket/" + enc(x.id) : "/doc/" + x.path.split("/").map(enc).join("/");

// ---- folders
const ORDERS = { newest: (a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0), oldest: (a, b) => -ORDERS.newest(a, b), name: (a, b) => (a.title < b.title ? -1 : 1) };
const KEYS = { name: (a, b) => (a.key < b.key ? -1 : 1), newest: (a, b) => (a.key < b.key ? 1 : -1), size: (a, b) => b.n - a.n };
function split(list, levels, address, above = []) {
  const [l, ...deeper] = levels;
  if (!l) return { list: list.map(url) };
  if (list.length <= (l.above ?? 0)) return split(list, deeper, address, above);
  const at = new Map();
  for (const x of list) {
    const k = f(l.by)(x, above), keys = new Set((Array.isArray(k) ? k : [k]).filter(s => s != null && s !== "").map(String));
    for (const s of keys.size ? keys : [null]) at.has(s) ? at.get(s).push(x) : at.set(s, [x]);
  }
  const out = [...at].filter(([k]) => k !== null).map(([key, some]) => {
    const to = address + "/" + seg(key);
    return { key, title: l.title ? String(f(l.title)(key)) : key, ...(l.about && { about: f(l.about)(key, some) }), to, n: some.length, ...split(some, deeper, to, [...above, key]) };
  });
  out.sort(isFn(l.order) ? (a, b) => f(l.order)(a.key, b.key) : KEYS[l.order ?? "name"]);
  if (at.has(null)) out.push({ key: null, title: l.rest ?? "Other", to: address + "/-", n: at.get(null).length, ...split(at.get(null), deeper, address + "/-", [...above, null]) });
  return { folders: out };
}
const listed = (n, list) => {
  for (const w of n.where ?? []) list = list.filter(x => f(w)(x));
  return n.order ? [...list].sort(isFn(n.order) ? f(n.order) : ORDERS[n.order]) : list;
};
exports._folders = () => JSON.stringify(safely("tickets", () => split(listed(ir().tickets ?? {}, world.tickets), ir().tickets?.folders ?? [], "/tickets")));

// ---- pages
exports._page = (name, given) => {
  const p = ir().pages.find(x => x.name === name), set = JSON.parse(given || "{}"), params = {};
  for (const x of p.params ?? []) params[x.name] = Object.hasOwn(set, x.name) ? set[x.name] : x.start;
  const c = context(params);
  return JSON.stringify({ title: p.name, about: p.about, params: (p.params ?? []).map(x => ({ ...x, value: params[x.name] })), blocks: draw(p.blocks, `page "${name}"`, c) });
};
function context(params, more) {
  const memo = {};
  const ask = id => { // each query once for an answer, however many parts use it
    if (memo[id]) return memo[id];
    const q = ir().queries[+id.slice(2)];
    let out = q.from === "tickets" ? world.tickets : q.from.startsWith("symbols ") ? world.symbols[q.from.slice(8)] ?? [] : q.from.startsWith("texts ") ? world.texts[q.from.slice(6)] ?? [] : ask(q.from);
    for (const s of q.steps ?? []) {
      if (s.where) out = out.filter(x => f(s.where)(x, c));
      if (s.order) out = [...out].sort(isFn(s.order) ? f(s.order) : ORDERS[s.order]);
      if (s.take !== undefined) out = out.slice(0, isFn(s.take) ? f(s.take)(c) : s.take);
    }
    return (memo[id] = Object.freeze(out));
  };
  const c = Object.freeze({ params, today: world.today, get: q => ask(exports._query(q)), _ask: ask, ...more });
  return c;
}
// Blocks of a page, a card or a head. The last two are about one thing: it comes first.
function draw(blocks, what, c, ...thing) {
  return (blocks ?? []).map(b => safely(what, () =>
    b.own ? b
    : b.section ? { section: b.section, blocks: draw(b.blocks, what, c, ...thing) }
    : b.facts ? { facts: b.facts.map(x => [x.name, f(x.value)(...thing, c)]).filter(x => x[1] != null).map(([k, v]) => [k, String(v)]) }
    : b.list ? { rows: c._ask(b.list).map(x => ({ to: url(x), title: x.title, side: "id" in x ? x.id : x.date, ...(b.row && f(b.row)(x, c)) })) }
    : b.of ? split(c._ask(b.of), b.folders, "#")
    : b.table ? { head: b.columns.map(x => x.title), body: c._ask(b.table).map(x => b.columns.map(k => String(f(k.value)(x, c) ?? ""))) }
    : { text: isFn(b.text) ? String(f(b.text)(...thing, c)) : b.text }));
}

// ---- cards, and how a kind of document is shown
exports._card = given => {
  const { kind, id, from, thing } = JSON.parse(given), c = context({}, { from });
  // a document that a link leads to: any text, also outside of the collections, with its ticket
  const text = thing && new Proxy({ ...thing, ticket: look.ticket(thing.ticket) ?? null }, guard("a text"));
  const x = kind === "ticket" ? look.ticket(id) : kind === "text" ? text : Object.values(world.symbols).flat().find(s => s.id === id);
  const k = x && (ir().cards ?? []).find(k => k.name === kind && (k.where ?? []).every(w => f(w)(x, c)));
  return JSON.stringify(k ? { blocks: draw(k.blocks, `card "${kind}"`, c, x) } : { blocks: [{ own: true }] });
};
exports._view = given => {
  const { name, ...d } = JSON.parse(given), v = ir().views.find(v => v.name === name), c = context({});
  const doc = new Proxy({ ...d, sections: entries(d.sections, "a section") }, guard("a document")), out = {};
  const order = doc.sections.map(s => s.line);
  for (const r of v.sections ?? []) {
    const p = new RegExp(r.match.source, r.match.flags), all = doc.sections.filter(s => p.test(s.title));
    if (r.order === "newest") { // they change places among themselves
      const lines = all.map(s => s.line), places = lines.map(l => order.indexOf(l));
      places.forEach((at, i) => { order[at] = lines.at(-1 - i); });
    }
    for (const s of all) {
      const say = k => r[k] === true || (r[k] && f(r[k])(s, all));
      out[s.line] = { ...out[s.line], ...safely(`view "${name}"`, () => ({
        ...(say("fold") && { fold: true }), ...(say("hide") && { hide: true }), ...(r.about && { about: f(r.about)(s, all) }) })) };
    }
  }
  const tops = new Set(doc.sections.filter(s => s.level <= 2).map(s => s.line));
  return JSON.stringify({ head: draw(v.head?.blocks ?? [{ own: true }], `view "${name}"`, c, doc), order: order.filter(l => tops.has(l)), sections: out });
};

// ---- names in the list of files. Nothing, or an empty text, leaves the name of the file.
exports._labels = given => {
  const g = guard("a file"), rules = ir().sidebar.files, tickets = new Map(world.tickets.map(t => [t.id, t]));
  return JSON.stringify(JSON.parse(given).map(({ rule, ...file }) => safely(`sidebar, "${rules[rule].pattern}"`, () => {
    const x = new Proxy({ ...file, ticket: tickets.get(file.ticket) ?? null }, g), r = rules[rule];
    const say = k => { const v = isFn(r[k]) ? f(r[k])(x) : r[k]; return v == null || v === "" ? undefined : String(v); };
    return { path: file.path, label: say("label"), side: say("side") };
  })));
};

// ---- links
const look = Object.freeze({
  ticket: id => world.tickets.find(t => t.id === id),
  text: path => Object.values(world.texts).flat().find(t => t.path === path),
});
// Go has searched, with its own patterns: they cannot run for ever. Here come the matches.
exports._links = given => JSON.stringify(JSON.parse(given).map(({ name, matches }) => safely(`link "${name}"`, () => {
  const l = ir().links.find(x => x.name === name), found = {};
  for (const m of matches) {
    const x = f(l.to)(m, look), to = url(x);
    found[m[0]] = to && { to, ...(l.hint && { hint: f(l.hint)(m, x) }) };
  }
  return { name, found };
})));
