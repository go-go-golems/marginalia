// Source as HTML, line by line: one pass over a file, by its language.
import type { Brief, Link } from '../api/types.ts';
import { esc } from './html.ts';
import { meant, open, refs, toManual } from './links.ts';
import { type Context, instruction, srcURL, word } from './world.ts';

const words = (s: string) => new Set(s.split(' '));
const NONE = new Set<string>();
const NUM =
    /\b0[xX][0-9a-fA-F]+[uUlL]*\b|\b\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?[uUlLfF]*\b/y,
  ID = /[A-Za-z_$][\w$]*/y,
  STR = /"(?:\\[\s\S]|[^"\\\n])*"|'(?:\\[\s\S]|[^'\\\n])*'/y,
  COMMENT = /\/\*[\s\S]*?(?:\*\/|$)|\/\/[^\n]*/y;
// c: comment, s: string, p: preprocessor and the like, n: number, k: keyword, t: type
interface Language {
  rules: [string, RegExp][];
  kw: Set<string>;
  ty: Set<string>;
}
const JS =
  'break case catch class const continue default delete do else export extends finally for function if import in instanceof let new of return switch this throw try typeof var void while async await null true false undefined';
const js: Language = {
  rules: [
    ['c', COMMENT],
    ['s', /`(?:\\[\s\S]|[^`\\])*`/y],
    ['s', STR],
    ['n', NUM],
  ],
  kw: words(JS),
  ty: NONE,
};
const LANG: Record<string, Language> = {
  c: {
    rules: [
      ['c', COMMENT],
      ['s', STR],
      ['p', /^[ \t]*#[ \t]*\w+(?:[ \t]*<[^>\n]*>)?/my],
      ['n', NUM],
    ],
    kw: words(
      'break case continue default do else enum extern for goto if inline return sizeof static struct switch typedef union volatile while const register asm __asm__ __attribute__',
    ),
    ty: words(
      'void char short int long signed unsigned float double u8 u16 u32 u64 s8 s16 s32 s64 i8 i16 i32 i64 size_t wide va_list',
    ),
  },
  asm: {
    rules: [
      [
        'c',
        /\/\*[\s\S]*?(?:\*\/|$)|\/\/[^\n]*|#(?!\s*(?:define|include|if|ifdef|ifndef|else|endif|undef)\b)[^\n]*/y,
      ],
      ['s', STR],
      ['p', /^[ \t]*#[ \t]*\w+/my],
      ['p', /\.[a-z]\w*/y],
      ['k', /%[a-z]\w*/y],
      ['n', /\$?(?:0x[0-9a-fA-F]+|\b\d+)\b/y],
    ],
    kw: NONE,
    ty: NONE,
  },
  go: {
    rules: [
      ['c', COMMENT],
      ['s', /`[^`]*`/y],
      ['s', STR],
      ['n', NUM],
    ],
    kw: words(
      'break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false iota',
    ),
    ty: words(
      'any bool byte rune string error int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr float32 float64 complex64 complex128',
    ),
  },
  py: {
    rules: [
      ['s', /[rbfRBF]{0,2}(?:"""[\s\S]*?(?:"""|$)|'''[\s\S]*?(?:'''|$))/y],
      ['c', /#[^\n]*/y],
      [
        's',
        /[rbfRBF]{0,2}"(?:\\[\s\S]|[^"\\\n])*"|[rbfRBF]{0,2}'(?:\\[\s\S]|[^'\\\n])*'/y,
      ],
      ['p', /^[ \t]*@[\w.]+/my],
      ['n', NUM],
    ],
    kw: words(
      'and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield None True False',
    ),
    ty: NONE,
  },
  sh: {
    rules: [
      ['c', /(?<![\w$"'{\\])#[^\n]*/y],
      ['s', /"(?:\\[\s\S]|[^"\\])*"|'[^']*'/y],
      ['p', /\$(?:\{[^}\n]*\}|\w+|[@#?*$!-])/y],
      ['n', /(?<![\w.\/-])\d+\b/y],
    ],
    kw: words(
      'if then else elif fi for in do done while until case esac function return exit set export local shift trap eval exec cd echo printf',
    ),
    ty: NONE,
  },
  js,
  ts: {
    ...js,
    kw: words(
      JS +
        ' interface type enum implements namespace declare readonly public private protected abstract as satisfies keyof infer is',
    ),
    ty: words('string number boolean unknown any never object bigint symbol'),
  },
  css: {
    rules: [
      ['c', /\/\*[\s\S]*?(?:\*\/|$)/y],
      ['s', STR],
    ],
    kw: NONE,
    ty: NONE,
  },
  yaml: {
    rules: [
      ['c', /(?<![^\s])#[^\n]*/y],
      ['k', /^[ \t]*(?:- )?[\w.\/-]+(?=:(?:\s|$))/my],
      ['s', STR],
    ],
    kw: NONE,
    ty: NONE,
  },
  text: { rules: [], kw: NONE, ty: NONE },
};
const ENDINGS: Record<string, string> = {
  c: 'c',
  h: 'c',
  ld: 'c',
  dts: 'c',
  S: 'asm',
  s: 'asm',
  py: 'py',
  sh: 'sh',
  js: 'js',
  mjs: 'js',
  jsx: 'js',
  ts: 'ts',
  tsx: 'ts',
  go: 'go',
  css: 'css',
  yaml: 'yaml',
  yml: 'yaml',
};
export const langOf = (path: string, text = '') =>
  ENDINGS[path.slice(path.lastIndexOf('.') + 1)] ??
  (/^#!.*\bsh\b/.test(text) ? 'sh' : 'text');
// what is written behind ``` in a document
export const langNamed = (s: string) =>
  Object.hasOwn(LANG, s) ? s : langOf('x.' + s);

// The lines of a source text. known.links has the place of every name, as the
// server found it. A piece of code in a document has none: there a word is
// looked up in ctx.meaning.
export function highlight(
  text: string,
  lang: string,
  ctx: Context,
  known: { links?: Link[]; names?: Brief[] } = {},
): string[] {
  const L = LANG[lang]!,
    world = ctx.world,
    machine = lang === 'asm' || lang === 'c',
    lines = [''],
    spots = new Map((known.links ?? []).map(x => [x[0] + ':' + x[1], x]));
  let i = 0,
    from = 0, // where the current line begins in the text
    plain = '';
  const put = (open: string, s: string, close: string) =>
    s.split('\n').forEach((x, k) => {
      if (k) lines.push('');
      if (x) lines[lines.length - 1] += open + esc(x) + close;
    });
  const flush = () => {
    if (plain) put('', plain, '');
    plain = '';
  };
  const step = (s: string) => {
    i += s.length;
    const n = s.lastIndexOf('\n');
    if (n >= 0) from = i - s.length + n + 1;
  };
  const comment = (s: string, before: string, close: string) => {
    let at = 0;
    for (const r of refs(s, ctx, false, false)) {
      put(before, s.slice(at, r.from), close);
      put(before + open(r, ctx), s.slice(r.from, r.to), '</a>' + close);
      at = r.to;
    }
    put(before, s.slice(at), close);
  };
  // the file that #include "names" stands for
  const included = (s: string) => {
    const line = text.slice(text.lastIndexOf('\n', i) + 1, i),
      up = (ctx.path ?? '').split('/').slice(0, -1);
    if (!/^\s*#\s*include\s*$/.test(line)) return '';
    for (const x of s.slice(1, -1).split('/'))
      if (x === '..') up.pop();
      else if (x !== '.') up.push(x);
    const p = up.join('/');
    return world.files.has(p) || world.old.has(p) ? p : '';
  };
  const name = (w: string) => {
    const s = spots.get(lines.length + ':' + (i - from + 1));
    if (s) {
      const n = known.names![s[2]]!,
        url = srcURL(world, n.path, n.line, 0, ctx.at);
      return put(
        `<a class="nm ${esc(n.kind)}${s[3] ? ' def' : ''}"` +
          ` data-id="${esc(n.id)}" href="${esc(url)}">`,
        w,
        '</a>',
      );
    }
    if (L.kw.has(w)) return put('<span class="k">', w, '</span>');
    if (L.ty.has(w)) return put('<span class="t">', w, '</span>');
    const n = !known.links && meant(w, ctx),
      call = /^\s*\(/.test(text.slice(i + w.length, i + w.length + 3));
    if (n && (call || ['type', 'macro', 'constant'].includes(n.kind))) {
      const url = srcURL(world, n.path, n.line, 0, ctx.at);
      return put(
        open({ from: 0, to: 0, url, name: n }, ctx, ' class="nm"'),
        w,
        '</a>',
      );
    }
    const first = () => /(^|[:;])\s*$/.test(text.slice(from, i)),
      r =
        (machine && word(world, w)) ||
        (lang === 'asm' && first() && instruction(world, w));
    put(r ? toManual(ctx, r) : '', w, r ? '</a>' : '');
  };
  // the instructions in the strings of __asm__
  const inAsm = (s: string, o: string) => {
    let at = 0;
    const NAMES =
      /(?<=%%)\w+|\b[a-z]\w*_el\d\b|(?<=^"|; ?|\\[nt])[a-z]+\d?(?![\w(])/g;
    for (const m of s.matchAll(NAMES)) {
      const r =
        word(world, m[0]) ||
        word(world, m[0].toUpperCase()) ||
        instruction(world, m[0]);
      if (!r) continue;
      put(o, s.slice(at, m.index), '</span>');
      put(o + toManual(ctx, r), m[0], '</a></span>');
      at = m.index + m[0].length;
    }
    put(o, s.slice(at), '</span>');
  };
  const token = (cls: string, s: string) => {
    const o = `<span class="${cls}">`,
      file = cls === 's' && lang === 'c' && included(s),
      r =
        lang === 'asm' && cls === 'k' && word(world, s.slice(1).toUpperCase());
    if (cls === 'c') comment(s, o, '</span>');
    else if (file) {
      const url = esc(srcURL(world, file, 0, 0, ctx.at));
      put(`${o}<a data-in href="${url}">`, s, '</a></span>');
    } else if (r) put(o + toManual(ctx, r), s, '</a></span>');
    else if (
      cls === 's' &&
      lang === 'c' &&
      text.lastIndexOf('__asm__', i) > text.lastIndexOf(');', i)
    )
      inAsm(s, o);
    else put(o, s, '</span>');
  };

  if (lang === 'text' && !spots.size) {
    comment(text, '', '');
    return lines;
  }
  outer: while (i < text.length) {
    for (const [cls, re] of L.rules) {
      re.lastIndex = i;
      const m = re.exec(text);
      if (!m?.[0]) continue;
      flush();
      token(cls, m[0]);
      step(m[0]);
      continue outer;
    }
    ID.lastIndex = i;
    const w = ID.exec(text);
    if (w) {
      flush();
      name(w[0]);
      i += w[0].length;
      continue;
    }
    plain += text[i];
    step(text[i]!);
  }
  flush();
  return lines;
}
