// The module marginalia/live. It gives comments, texts and names as objects that say so
// when they are asked for something that they do not have. go has a function for each thing
// that it can do: it takes JSON and gives JSON, so that no value of Go gets into a script.
'use strict';

const ask = (name, x = {}) => {
  const { is, error } = JSON.parse(go[name](JSON.stringify(x)));
  if (error !== undefined) throw new host.Misuse(error, '');
  return is;
};
// what stands in { … } after the last argument
const options = (x, words, what) => {
  if (x === undefined) return {};
  if (!x || typeof x !== 'object')
    host.fail(`.${what}() needs an object, such as { ${words[0]}: … }`);
  for (const k of Object.keys(x))
    if (!words.includes(k)) host.fail(host.unknown(`.${what}()`, k, words));
  return x;
};
const text = (x, what) =>
  typeof x === 'string' && x.trim() ? x : host.fail(`.${what}() needs a text`);

const comment = c =>
  host.known(
    Object.freeze({
      ...c,
      reply: s => comment(ask('reply', { id: c.id, text: text(s, 'reply') })),
      resolve: () => comment(ask('resolve', { id: c.id })),
    }),
    'a comment',
  );

let opened = false;
function open(folder, site) {
  if (opened) host.fail('a script can open one repository');
  if (folder !== undefined) text(folder, 'open');
  const about = JSON.parse(go.open(JSON.stringify({ folder }), site));
  if (about.error !== undefined) throw new host.Misuse(about.error, '');
  opened = true;
  const { title, root, collections } = about.is;
  host.site ??= { collections };
  const comments = {
    waiting: () => ask('waiting').map(comment),
    wait: x =>
      ask('wait', options(x, ['seconds', 'within'], 'wait')).map(comment),
    get: id => comment(ask('comment', { id: text(id, 'get') })),
    all: x => ask('all', options(x, ['state', 'path'], 'all')).map(comment),
  };
  const m = {
    title,
    root,
    comments: host.known(comments, 'comments'),
    ask(path, lines, s) {
      const [first, last = first] = [lines].flat();
      if (!Number.isInteger(first) || !Number.isInteger(last))
        host.fail('.ask() needs a path, a line or [first, last], and a text');
      return comment(ask('ask', { path, first, last, text: text(s, 'ask') }));
    },
    doing: (...tasks) => ask('doing', { tasks: tasks.flat().map(String) }),
    get(query) {
      const today = go.give();
      return host.entries(query, today);
    },
    symbols: host.known(
      {
        find: s =>
          ask('find', { text: text(s, 'find') }).map(
            x => new Proxy(x, host.guard('a symbol')),
          ),
      },
      'symbols',
    ),
    search: (s, x) =>
      ask('search', {
        text: text(s, 'search'),
        ...options(x, ['kind'], 'search'),
      }).map(h => host.known(Object.freeze(h), 'a hit')),
    check: x => ask('check', options(x, ['paths', 'tickets'], 'check')),
    read: (path, at = '') => ask('read', { path: text(path, 'read'), at }),
    on(what, f) {
      if (what !== 'comment')
        host.fail(host.unknown('.on()', String(what), ['comment']));
      if (typeof f !== 'function') host.fail('.on() needs a function');
      go.on(c => f(comment(JSON.parse(c))));
      return m;
    },
    serve(x) {
      ask('serve', options(x, ['port', 'network'], 'serve'));
      return m;
    },
  };
  return host.known(Object.freeze(m), 'an open repository');
}

// ---- console.log
const shown = x =>
  typeof x === 'string'
    ? x
    : x instanceof Error
      ? String(x)
      : (JSON.stringify(x, null, 2) ?? String(x));
const line = (...all) => all.map(shown).join(' ');
return {
  module: host.known(
    { open, args: Object.freeze(ask('args')) },
    '"marginalia/live"',
  ),
  globals: {
    console: host.known(
      {
        log: (...all) => go.print(line(...all), false),
        error: (...all) => go.print(line(...all), true),
      },
      'console',
    ),
  },
};
