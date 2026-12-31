// The page's addresses: what each one shows, and what its tab says.
import {
  folderAt,
  isOld,
  listURL,
  milestoneName,
  srcURL,
  type World,
} from '../text/world.ts';

const PLAIN = {
  '/tickets': 'Tickets',
  '/diary': 'Diary',
  '/commits': 'Commits',
  '/comments': 'Comments',
  '/notes': 'My notes',
} as const;
export type PlainURL = keyof typeof PLAIN;
const STUDIO = { now: 'Studio', works: 'Works', plan: 'Plan' } as const;

interface Common {
  key: string; // the address without the place in it: one view for each
  hash: string;
}
export type Address = Common &
  (
    | { kind: 'home' }
    | { kind: 'plain'; page: PlainURL }
    | { kind: 'list'; name: string } // a collection
    | { kind: 'folder'; to: string } // of the tickets, or of a collection
    | { kind: 'own'; set: string } // of a script, and what is set on it
    | { kind: 'ticket' | 'commit'; id: string }
    | { kind: 'doc'; path: string }
    | { kind: 'file'; path: string; at: string }
    | { kind: 'name'; id: string; at: string }
    | { kind: 'studio'; page: keyof typeof STUDIO }
    | { kind: 'work'; id: string }
    | { kind: 'paper'; id: string; paper: string }
  );

// the whole address, as the browser shows it
export const urlOf = (a: Address) =>
  a.key + (a.kind === 'own' && a.set ? '?' + a.set : '') + a.hash;

const decode = (s: string) => {
  try {
    return decodeURIComponent(s);
  } catch {
    return s;
  }
};
// A picture and a round are places in the page of their work.
function inStudio(u: URL): Address | null {
  const [page = 'now', id = '', name = ''] = u.pathname
      .split('/')
      .slice(2)
      .map(decode),
    here = { key: u.pathname, hash: u.hash };
  switch (page) {
    case 'now':
    case 'works':
    case 'plan':
      return id ? null : { ...here, kind: 'studio', page };
    case 'work':
    case 'picture':
    case 'round':
      return id
        ? {
            key: '/studio/work/' + encodeURIComponent(id),
            hash: u.hash || (name && `#${page[0]}-${encodeURIComponent(name)}`),
            kind: 'work',
            id,
          }
        : null;
    case 'paper':
      return name ? { ...here, kind: 'paper', id, paper: name } : null;
  }
  return null;
}
export function parse(url: string, w: World): Address | null {
  const u = new URL(url, 'http://here'),
    p = decode(u.pathname),
    said = u.searchParams.get('at') ?? '',
    at =
      said.startsWith(w.config.milestone) && /^[\w.-]+$/.test(said) ? said : '',
    here = { key: u.pathname, hash: u.hash },
    versioned = { key: u.pathname + (at ? '?at=' + at : ''), hash: u.hash };
  if (u.origin !== 'http://here' && u.origin !== globalThis.location?.origin)
    return null;
  if (p === '/') return { ...here, kind: 'home' };
  if (Object.hasOwn(PLAIN, p))
    return { ...here, kind: 'plain', page: p as PlainURL };
  if (w.config.studio && /^\/studio(\/|$)/.test(p)) return inStudio(u);
  const list = w.config.collections.find(c => listURL(c) === u.pathname);
  if (list) return { ...here, kind: 'list', name: list.name };
  if (w.config.pages.some(x => x.address === u.pathname))
    return { ...here, kind: 'own', set: u.search.slice(1) };
  const text = w.paths.get(u.pathname);
  if (text) return { ...here, kind: 'doc', path: text };
  // however its letters are written, a folder has one address
  const to = u.pathname
    .split('/')
    .map(s => encodeURIComponent(decode(s)))
    .join('/');
  if (folderAt(w, to)) return { key: to, hash: u.hash, kind: 'folder', to };
  const [, first, rest = ''] = /^\/(\w+)\/(.+)$/.exec(p) ?? [];
  switch (first) {
    case 'ticket':
    case 'commit':
      return { ...here, kind: first, id: rest };
    case 'doc': {
      // a text of a collection has a shorter address
      const own = srcURL(w, rest);
      return own === u.pathname || !w.urls.has(rest)
        ? { ...here, kind: 'doc', path: rest }
        : { key: own, hash: u.hash, kind: 'doc', path: rest };
    }
    case 'src':
      return { ...versioned, kind: 'file', path: rest, at };
    case 'name':
      return { ...versioned, kind: 'name', id: rest, at };
  }
  return null;
}
export const pathOf = (a: Address | null) =>
  a && 'path' in a ? a.path : undefined;

export interface Label {
  label: string;
  small: string;
  hint: string;
}
export const lastPart = (p: string) => p.slice(p.lastIndexOf('/') + 1);
// others: the paths of the other open views, to tell two main.c apart
export function labelOf(a: Address, w: World, others: string[] = []): Label {
  const named = (label: string, small = '', about = label) => ({
    label,
    small,
    hint: `${about}\nDrag to move. Shift and an arrow key splits.`,
  });
  switch (a.kind) {
    case 'home':
      return named(w.config.collections.find(c => c.home)?.name ?? 'Start');
    case 'plain':
      return named(PLAIN[a.page]);
    case 'own':
      return named(w.config.pages.find(p => p.address === a.key)!.title);
    case 'list':
    case 'ticket':
    case 'commit':
      return named(a.kind === 'list' ? a.name : a.id);
    case 'folder': {
      const { list, way } = folderAt(w, a.to)!,
        here = way.at(-1);
      return here?.to === a.to
        ? named(here.title, way.at(-2)?.title ?? list.name, decode(a.to))
        : named(decode(lastPart(a.to)), list.name, decode(a.to));
    }
    case 'name':
      return named(
        lastPart(a.id).split(':')[0]!,
        a.at && milestoneName(w, a.at),
        a.id,
      );
    case 'studio':
      return named(STUDIO[a.page]);
    case 'work':
      return named(a.id);
    case 'paper': {
      const [, kind = a.paper, n] = /^(.+?)-(\d+)$/.exec(a.paper) ?? [];
      return named(
        kind[0]!.toUpperCase() +
          kind.slice(1) +
          (n && n !== '1' ? ' ' + n : ''),
        a.id,
      );
    }
  }
  const own = a.kind === 'doc' ? w.texts.get(a.path) : undefined;
  if (own?.of.one && own.text.n !== null)
    return named(`${own.of.one} ${own.text.n}`, '', a.path);
  const text = lastPart(a.path),
    ticket = /^ttmp\/[\d/]+\/([^/]+?)--/.exec(a.path)?.[1],
    small =
      (a.kind === 'file' && a.at && milestoneName(w, a.at)) ||
      (isOld(w, a.path) && w.config.earlier!.name) ||
      ticket ||
      (others.some(p => p !== a.path && p.endsWith('/' + text))
        ? a.path.split('/').at(-2)
        : '') ||
      '';
  return named(text, small, a.path);
}
