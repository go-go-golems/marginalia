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
  templates?: boolean; // `text ${code} text`
  id?: RegExp; // a name, if it can have other signs in it
  lisp?: boolean; // a call is (f x) and not f(x)
  kw: Set<string>;
  ty: Set<string>;
}
const JS =
  'break case catch class const continue default delete do else export extends finally for function if import in instanceof let new of return switch this throw try typeof var void while async await null true false undefined';
// A regular expression. After a name, a number or a bracket that closes, / divides
// instead. So one of these has to stand before it.
const PATTERN =
  /(?=\/)(?<=(?:^|[=(,:;!&|?{[*%~^]|(?<!\+)\+|(?<!-)-|=>|\b(?:return|typeof|case|in|of|delete|void|throw|else|do|await|yield))\s*)\/(?![*/])(?:\\.|\[(?:\\.|[^\]\\\n])*\]|[^/\\\n[])+\/[a-z]*/y;
// The text of a template, to its end or to the next ${, where code begins
const TEMPLATE = /(?:\\(?:[\s\S]|$)|\$(?!\{)|[^`\\$])*(`|\$\{|$)/y;
const js: Language = {
  rules: [
    ['c', COMMENT],
    ['s', PATTERN],
    ['s', STR],
    ['n', NUM],
  ],
  templates: true,
  kw: words(JS),
  ty: NONE,
};
const C =
    'break case continue default do else enum extern for goto if inline return sizeof static struct switch typedef union volatile while const register asm __asm__ __attribute__',
  CTYPES =
    'void char short int long signed unsigned float double u8 u16 u32 u64 s8 s16 s32 s64 i8 i16 i32 i64 size_t wide va_list',
  HASH = /^[ \t]*#[ \t]*\w+(?:[ \t]*<[^>\n]*>)?/my;
const LANG: Record<string, Language> = {
  c: {
    rules: [
      ['c', COMMENT],
      ['s', STR],
      ['p', HASH],
      ['n', NUM],
    ],
    kw: words(C),
    ty: words(CTYPES),
  },
  cpp: {
    rules: [
      ['c', COMMENT],
      ['s', /R"([^()\\\s]{0,16})\([\s\S]*?(?:\)\1"|$)/y],
      ['s', STR],
      ['p', HASH],
      // 1'000'000
      [
        'n',
        /\b0[xX][\da-fA-F']+[uUlLzZ]*\b|\b\d(?:'?\d)*(?:\.\d+)?(?:[eE][+-]?\d+)?[uUlLfFzZ]*\b/y,
      ],
    ],
    kw: words(
      C +
        ' alignas alignof catch class co_await co_return co_yield concept consteval constexpr constinit const_cast decltype delete dynamic_cast explicit export final friend mutable namespace new noexcept nullptr operator override private protected public reinterpret_cast requires static_assert static_cast template this thread_local throw try typeid typename using virtual true false',
    ),
    ty: words(
      CTYPES +
        ' auto bool char8_t char16_t char32_t wchar_t int8_t int16_t int32_t int64_t uint8_t uint16_t uint32_t uint64_t uintptr_t intptr_t ptrdiff_t',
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
  racket: {
    rules: [
      // #| one can be #| within |# another |#
      ['c', /;[^\n]*|#\|(?:#\|[\s\S]*?\|#|[\s\S])*?(?:\|#|$)/y],
      ['p', /#lang[^\n]*|#![^\n]*|#;/y],
      ['s', /#?(?:[rp]x)?#?"(?:\\[\s\S]|[^"\\])*(?:"|$)/y],
      ['s', /#\\(?:[A-Za-z]+|[\s\S])/y],
      ['n', /#(?:true|false|[tf])(?![^\s()[\]{}"',`;])/y],
      [
        'n',
        /[+-]?(?:\d+(?:\/\d+|\.\d*)?|\.\d+)(?:e[+-]?\d+)?(?![^\s()[\]{}"',`;])/y,
      ],
      ['p', /#:[^\s()[\]{}"',`;]+/y],
      // a symbol is data, like a string
      ['s', /'[^\s()[\]{}"',`;#]+/y],
    ],
    id: /[^\s()[\]{}"',`;#][^\s()[\]{}"',`;]*/y,
    lisp: true,
    kw: words(
      'define define-values define-syntax define-syntax-rule define-syntaxes define-struct define-match-expander define/contract define/match define/public define/override define/private define/augment define/pubment struct class class* mixin interface inherit super super-new init init-field field new send inner this lambda λ case-lambda let let* letrec let-values let*-values let/ec let/cc letrec-values parameterize if cond else case when unless and or begin begin0 set! match match* match-define match-lambda match-let do for for* for/list for*/list for/fold for*/fold for/hash for*/hash for/sum for/and for/or for/first for/last for/vector for/set for/product quote quasiquote unquote syntax syntax-rules syntax-case syntax-parse with-syntax with-handlers raise error provide require module module* module+ all-defined-out struct-out only-in except-in prefix-in rename-in for-syntax begin-for-syntax delay force values call-with-values',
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
  cc: 'cpp',
  cpp: 'cpp',
  cxx: 'cpp',
  hh: 'cpp',
  hpp: 'cpp',
  hxx: 'cpp',
  'c++': 'cpp', // behind ```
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
  rkt: 'racket',
  scheme: 'racket', // behind ```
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
    inC = lang === 'c' || lang === 'cpp',
    machine = lang === 'asm' || inC,
    lines = [''],
    spots = new Map((known.links ?? []).map(x => [x[0] + ':' + x[1], x]));
  const inside: number[] = []; // for each ${ that we are in: how many { are open there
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
    const at = (k: number) =>
      spots.get(lines.length + ':' + (i - from + 1 + k));
    let s = at(0);
    // c:total is total behind a prefix, and set-item-price! is made from item
    for (let k = 1; L.lisp && !s && k < w.length; k++) s = at(k);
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
      call = L.lisp
        ? text[i - 1] === '(' || /[-_]/.test(w) // (map f x): also f is one
        : /^\s*\(/.test(text.slice(i + w.length, i + w.length + 3));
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
      file = cls === 's' && inC && included(s),
      r =
        lang === 'asm' && cls === 'k' && word(world, s.slice(1).toUpperCase());
    if (cls === 'c') comment(s, o, '</span>');
    else if (file) {
      const url = esc(srcURL(world, file, 0, 0, ctx.at));
      put(`${o}<a data-in href="${url}">`, s, '</a></span>');
    } else if (r) put(o + toManual(ctx, r), s, '</a></span>');
    else if (
      cls === 's' &&
      inC &&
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
    const c = text[i]!;
    if (L.templates && (c === '`' || (c === '}' && inside.at(-1) === 0))) {
      flush();
      if (c === '}') inside.pop();
      TEMPLATE.lastIndex = i + 1;
      const m = TEMPLATE.exec(text)!;
      if (m[1] === '${') inside.push(0);
      token('s', c + m[0]);
      step(c + m[0]);
      continue;
    }
    for (const [cls, re] of L.rules) {
      re.lastIndex = i;
      const m = re.exec(text);
      if (!m?.[0]) continue;
      flush();
      token(cls, m[0]);
      step(m[0]);
      continue outer;
    }
    const id = L.id ?? ID;
    id.lastIndex = i;
    const w = id.exec(text);
    if (w) {
      flush();
      name(w[0]);
      i += w[0].length;
      continue;
    }
    if (inside.length && (c === '{' || c === '}'))
      inside[inside.length - 1]! += c === '{' ? 1 : -1;
    plain += c;
    step(c);
  }
  flush();
  return lines;
}
