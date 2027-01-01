// Which files, lines and names a text mentions, and links to them.
import type { Brief, Meaning, OwnLinks } from '../api/types.ts';
import { esc } from './html.ts';
import {
  type Context,
  entry,
  instruction,
  isOld,
  srcURL,
  word,
} from './world.ts';

// boot/image.c, boot/image.c:90 and boot/image.c:90-94,120. Any word with a dot can be
// a file: whether there is one, pick() says. "written" in pkg/links is the same.
export const FILE =
  /((?:[\w.-]+\/)*[\w.-]*[\w-]\.[A-Za-z]\w*\b)(?::(\d+)(?:[-–](\d+))?((?:,\d+(?:[-–]\d+)?)*))?/g;

// Which file a text means by p: ours, if there is one; the earlier project's, if
// the text around it speaks of that, or if only that has it.
export function pick(p: string, ctx: Context, old: boolean): string {
  const w = ctx.world,
    ours = ctx.files ?? w.files;
  if (!ours.has(p)) {
    const i = p.indexOf('/' + w.prefix);
    if (i >= 0) p = p.slice(i + 1);
  }
  if (ours.has(p) || w.old.has(p)) return p;
  const from = ctx.path ?? '',
    end = '/' + p.replace(/^\.\//, ''),
    near = from.split('/').slice(0, -1).join('/') + end,
    mine = ours.ending(end),
    depth = (x: string) => x.split('/').length,
    theirs = w.old
      .ending(end)
      .filter(x => !x.startsWith(w.prefix + 'vendor/'))
      .sort((a, b) => depth(a) - depth(b));
  if (isOld(w, from)) return w.old.has(near) ? near : (theirs[0] ?? '');
  if (ours.has(near)) return near;
  if (old && theirs.length) return theirs[0]!;
  // two files of that name: no guess
  if (mine.length) return mine.length === 1 ? mine[0]! : '';
  return theirs.length === 1 ? theirs[0]! : '';
}

const has = (o: Meaning | undefined, w: string) =>
  o && Object.hasOwn(o, w) ? o[w]! : null;
export const meant = (w: string, ctx: Context, old = false) =>
  has(ctx.meaning, w) || (old && has(ctx.old, w)) || null;

// The server has found these words in the text, with patterns that only it knows. The
// longest one comes first, and GOJA-06 does not stand in GOJA-068. "Spelled" in
// pkg/links is the same.
const IN = '[\\p{L}\\p{Nd}_]',
  inWord = new RegExp(IN, 'u'),
  patterns = new WeakMap<OwnLinks, RegExp>();
export function spelled(own: OwnLinks): RegExp {
  let p = patterns.get(own);
  if (!p) {
    const one = (w: string) =>
        (inWord.test([...w][0]!) ? `(?<!${IN})` : '') +
        w.replace(/[\\^$.*+?()[\]{}|/]/g, '\\$&') +
        (inWord.test([...w].at(-1)!) ? `(?!${IN})` : ''),
      all = Object.keys(own).sort((a, b) => b.length - a.length);
    p = new RegExp(all.length ? all.map(one).join('|') : '(?!)', 'gu');
    patterns.set(own, p);
  }
  return p;
}

export interface Ref {
  from: number;
  to: number;
  url: string;
  name?: Brief;
  manual?: string; // an entry of the glossary instead
  hint?: string;
  rule?: string; // of the script, which has made this link
}
// The places in a text that can be links. "code" is for text between
// `backquotes`, where a name needs no () behind it.
export function refs(
  text: string,
  ctx: Context,
  code: boolean,
  old: boolean,
): Ref[] {
  const out: Ref[] = [],
    w = ctx.world,
    add = (from: number, to: number, url: string, more?: Partial<Ref>) =>
      out.push({ from, to, url, ...more });
  for (const m of text.matchAll(FILE)) {
    const p = pick(m[1]!, ctx, old);
    if (!p) continue;
    const more = m[4] || '';
    let at = m.index + m[0].length - more.length;
    add(m.index, at, srcURL(w, p, m[2], m[3], ctx.at));
    for (const x of more.split(',').slice(1)) {
      const [a, b] = x.split(/[-–]/);
      add(at + 1, at + 1 + x.length, srcURL(w, p, a, b, ctx.at));
      at += 1 + x.length;
    }
  }
  // tools/ask-qemu has no ending that could tell what it is
  const plain = code && /^[\w-]+\/[\w./-]+/.exec(text)?.[0];
  if (plain && !out.length && w.files.has(plain))
    add(0, plain.length, srcURL(w, plain, 0, 0, ctx.at));
  const NAMES = /\b(struct|union|enum) (\w+)|\b([A-Za-z_]\w*)\(|^(\w+)$/g;
  for (const m of text.matchAll(NAMES)) {
    const s = (m[2] || m[3] || m[4])!,
      n = meant(s, ctx, old);
    if (!n || (m[2] && n.kind !== 'type')) continue;
    if (m[3] && !code && text[m.index + s.length + 1] !== ')') continue;
    if (m[4] && (!code || (n.kind === 'variable' && !s.includes('_'))))
      continue;
    add(
      m.index,
      m.index + m[0].length - (m[3] ? 1 : 0),
      srcURL(w, n.path, n.line, 0, isOld(w, n.path) ? '' : ctx.at),
      { name: n },
    );
  }
  // (interp-Lvar e), or interp-Lvar alone: in Racket, a name can have most signs in it
  if (code)
    for (const m of text.matchAll(/(^|\()([^\s()[\]{}"',`;|]+)/g)) {
      const s = m[2]!,
        n = meant(s, ctx, old),
        from = m.index + m[1]!.length;
      if (!n?.path.endsWith('.rkt')) continue;
      if (!m[1] && (s !== text || (n.kind === 'variable' && !/[-_]/.test(s))))
        continue;
      add(from, from + s.length, srcURL(w, n.path, n.line, 0, ctx.at), {
        name: n,
      });
    }
  if (w.words.size) {
    for (const m of text.matchAll(/[A-Za-z_]\w*/g)) {
      const k = word(w, m[0]);
      if (k) add(m.index, m.index + m[0].length, '', { manual: k });
    }
    // instructions only at the beginning of a piece of code: "pause" is a word
    if (code)
      for (const m of text.matchAll(/(?<=^|; ?)[a-z]+\d?(?![\w(.\/-])/g))
        if (instruction(w, m[0]))
          add(m.index, m.index + m[0].length, '', { manual: m[0] });
  }
  // what the script says counts before what else begins there
  const own = [...(ctx.own ? text.matchAll(spelled(ctx.own)) : [])].map(m => {
    const { to: url, ...more } = ctx.own![m[0]]!;
    return { from: m.index, to: m.index + m[0].length, url, ...more };
  });
  out.unshift(...own);
  out.sort((x, y) => x.from - y.from);
  // each begins behind the last one that stays: a long one can cover several
  let end = 0;
  return out.filter(x => x.from >= end && ((end = x.to), true));
}

// a register or an instruction: to the manual, in a window of its own
export const toManual = (ctx: Context, k: string) =>
  `<a class="reg" data-reg="${esc(k)}" href="${esc(entry(ctx.world, k)!.url)}"` +
  ' target="_blank" rel="noopener noreferrer">';
// of a rule in the script: the card asks for it, and begins with the hint
const byRule = (r: Ref) =>
  (r.rule ? ` data-rule="${esc(r.rule)}"` : '') +
  (r.hint ? ` data-hint="${esc(r.hint)}"` : '');
export const open = (r: Ref, ctx: Context, cls = '') =>
  r.manual
    ? toManual(ctx, r.manual)
    : !r.url.startsWith('/')
      ? `<a href="${esc(r.url)}"${byRule(r)} target="_blank" rel="noopener noreferrer">`
      : `<a data-in${cls} href="${esc(r.url)}"${byRule(r)}${
          r.name
            ? ` data-id="${esc(r.name.id)}" data-at="${esc(ctx.at || '')}"`
            : ''
        }>`;
export function linked(
  text: string,
  ctx: Context,
  code: boolean,
  old: boolean,
) {
  let h = '',
    at = 0;
  for (const r of refs(text, ctx, code, old)) {
    h += esc(text.slice(at, r.from)) + open(r, ctx);
    h += esc(text.slice(r.from, r.to)) + '</a>';
    at = r.to;
  }
  return h + esc(text.slice(at));
}
