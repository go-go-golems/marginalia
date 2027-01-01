// Markdown as HTML: the part of it that documents and comments use.
import { numbered } from './codelines.ts';
import { langNamed, highlight } from './highlight.ts';
import { esc, slug, tag } from './html.ts';
import { htmlBlock } from './htmlblock.ts';
import { linked, pick } from './links.ts';
import { anchor, picture, target } from './target.ts';
import { type Context, speaksOfOld, srcURL } from './world.ts';

// ---- links
// [[NOTE]] or [[NOTE|words]], as Obsidian writes it: a text that we have too
function note(name: string, words: string | undefined, ctx: Context) {
  const own = name.split(' - ').pop()!,
    end = '-' + slug(own) + '.md',
    p = [...ctx.world.texts.keys()].find(x => x.endsWith(end));
  return anchor(p ? { in: srcURL(ctx.world, p) } : null, esc(words || own));
}

// One line: `code`, **bold**, *italics*, [links](to), files and names. A link's
// own text gets no links inside it.
// Code can stand between more than one `, and then have a ` in it.
const PIECE =
  /(?<!`)(`+)(?!`)([^]*?[^`])\1(?!`)|!?\[((?:`[^`]*`|[^\]`])+)\]\(([^()\s]+)\)|(https?:\/\/[^\s<)`]*[^\s<)`.,:;!?])|\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g;
function inline(s: string, ctx: Context, old: boolean, inLink = false): string {
  const parts: string[] = [],
    keep = (h: string) => '\u0001' + (parts.push(h) - 1) + '\u0002',
    links = (t: string, code: boolean) =>
      inLink ? esc(t) : linked(t, ctx, code, old);
  // what must stay in one piece is cut out first and put back at the end
  const cut = s
    .replace(/[\u0001\u0002]/g, '')
    .replace(PIECE, (m, _, code, text, url, bare, name, words) => {
      if (name) return keep(note(name, words, ctx));
      if (code)
        return keep(
          `<code>${links(code.replace(/^ ([^]*\S[^]*) $/, '$1'), true)}</code>`,
        );
      if (bare) return keep(anchor(target(bare, ctx), esc(bare)));
      const shown = m[0] === '!' && picture(url, ctx),
        img = `<img src="${esc(shown)}" alt="${esc(text)}" loading="lazy">`;
      if (!shown)
        return keep(anchor(target(url, ctx), inline(text, ctx, old, true)));
      // one that is pressed opens, and there one can comment on a part of it
      return keep(inLink ? img : anchor(target(url, ctx), img));
    });
  return links(cut, false)
    .replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>')
    .replace(/(^|[\s(])\*([^\s*](?:[^*]*[^\s*])?)\*(?![\w*])/g, '$1<i>$2</i>')
    .replace(/\u0001(\d+)\u0002/g, (_, i) => parts[i]!);
}
export const oneLine = (text: string, ctx: Context) =>
  inline(text, ctx, speaksOfOld(ctx.world, text));
// a comment: Markdown too, but a new line stays one
export const rich = (text: string, ctx: Context) =>
  blocks(text)
    .map(b => partHTML(b, ctx, false))
    .join('');

// ---- blocks
export interface Block {
  kind:
    | 'code'
    | 'h1'
    | 'h2'
    | 'h3'
    | 'h4'
    | 'hr'
    | 'table'
    | 'quote'
    | 'ul'
    | 'ol'
    | 'figure' // only in HTML
    | 'p';
  a: number; // its first and last line
  b: number;
  text: string;
  info?: string; // what is written behind ```
  only?: string; // the facet that it is for
  html?: string; // of an HTML text: harmless already, but without our links
  ids?: string[]; // and places in it
}
// the lines between two --- at the top of a document: how many there are
const frontLines = (ls: string[]) =>
  ls[0] === '---' ? ls.indexOf('---', 1) + 1 : 0;
// what is said there: key: value
export const front = (text: string): Record<string, string> => {
  const ls = text.split('\n');
  return Object.fromEntries(
    ls
      .slice(1, Math.max(1, frontLines(ls) - 1))
      .map(l => /^(\w+): *['"]?(.*?)['"]?$/.exec(l))
      .filter(m => m?.[2])
      .map(m => [m![1]!, m![2]!]),
  );
};

// A document, block by block. facets are the marks <!-- arm --> that begin a part
// for one facet. Without them it is a comment, which has nothing hidden: neither
// lines at its top nor <!-- -->.
export function blocks(text: string, facets?: string[]): Block[] {
  const out: Block[] = [],
    ls = text.split('\n');
  let i = facets ? frontLines(ls) : 0,
    only = '';
  const add = (kind: Block['kind'], a: number, text: string, info?: string) =>
    out.push({
      kind,
      a: a + 1,
      b: i,
      text,
      ...(only && { only }),
      ...(info !== undefined && { info }),
    });
  while (i < ls.length) {
    const a = i,
      l = ls[i]!;
    if (!l.trim() || (facets && /^<!--.*-->\s*$/.test(l))) {
      const m = /^<!-- (\S+) -->/.exec(l)?.[1];
      if (m === 'both') only = '';
      else if (m && facets?.includes(m)) only = m;
      i++;
      continue;
    }
    const fence = /^```+/.exec(l)?.[0]; // one of four can have one of three in it
    if (fence) {
      i++;
      while (i < ls.length && !ls[i]!.startsWith(fence)) i++;
      i++;
      const text = ls.slice(a + 1, i - 1).join('\n');
      i = Math.min(i, ls.length);
      add('code', a, text, l.slice(fence.length).trim());
      continue;
    }
    const h = /^(#{1,6}) (.*)/.exec(l);
    if (h) {
      i++;
      add(('h' + Math.min(h[1]!.length, 4)) as Block['kind'], a, h[2]!);
      continue;
    }
    if (/^(-{3,}|\*{3,})\s*$/.test(l)) {
      i++;
      add('hr', a, '');
      continue;
    }
    if (l.startsWith('|') && /^\|[\s:|-]+$/.test(ls[i + 1] || '')) {
      while (i < ls.length && ls[i]!.startsWith('|')) i++;
      add('table', a, ls.slice(a, i).join('\n'));
      continue;
    }
    if (l.startsWith('>')) {
      while (i < ls.length && ls[i]!.startsWith('>')) i++;
      const t = ls.slice(a, i).map(x => x.replace(/^> ?/, ''));
      add('quote', a, t.join('\n'));
      continue;
    }
    // inside a paragraph only "1." begins a list: a line can start with "571."
    const kind = /^[-*] /.test(l) ? 'ul' : /^\d+\. /.test(l) ? 'ol' : 'p';
    while (
      i < ls.length &&
      ls[i]!.trim() &&
      !/^(```|#{1,6} )/.test(ls[i]!) &&
      (kind !== 'p' || i === a || !/^([-*] |1\. |\||>)/.test(ls[i]!)) &&
      (kind !== 'ul' || i === a || !/^1\. /.test(ls[i]!)) &&
      (kind !== 'ol' || i === a || !/^[-*] /.test(ls[i]!))
    )
      i++;
    add(kind, a, ls.slice(a, i).join('\n'));
  }
  return out;
}

type One = (s: string) => string;
// a list, and the lists inside its items
function listHTML(text: string, one: One): string {
  const m = /^(\d+)\. /.exec(text),
    items = text.split(/\n(?=[-*] |\d+\. )/).map(l => {
      const ls = l.replace(/^([-*]|\d+\.) /, '').split('\n'),
        k = ls.findIndex((x, i) => i && /^\s+([-*]|\d+\.) /.test(x)),
        own = (k < 0 ? ls : ls.slice(0, k)).join(' '),
        sub = k < 0 ? [] : ls.slice(k),
        by = sub.length ? /^\s*/.exec(sub[0]!)![0].length : 0,
        box = /^\[([ xX])\] /.exec(own);
      return (
        `<li${box ? ` class="task${box[1] === ' ' ? '' : ' done'}"` : ''}>` +
        one(own.replace(/^\[[ xX]\] /, '').replace(/\s*<!--.*?-->/gs, '')) +
        (k < 0 ? '' : listHTML(sub.map(x => x.slice(by)).join('\n'), one)) +
        '</li>'
      );
    });
  return tag(m ? 'ol' : 'ul', { start: m && m[1] !== '1' && m[1] }, items);
}
function tableHTML(text: string, one: One) {
  // a | inside `code` or after a backslash belongs to the cell
  const cells = (l: string) =>
      (l.replace(/^\||\|\s*$/g, '').match(/(?:\\\||`[^`]*`|[^|])+/g) || []).map(
        c => one(c.trim().replaceAll('\\|', '|')),
      ),
    [head = '', line = '', ...body] = text.split('\n'),
    num = line
      .replace(/^\||\|\s*$/g, '')
      .split('|')
      .map(c => (/-:\s*$/.test(c) ? ' class="num"' : '')),
    row = (l: string, t: string) =>
      `<tr>${cells(l)
        .map((c, i) => `<${t}${num[i] || ''}>${c}</${t}>`)
        .join('')}</tr>`;
  return tag(
    'div.tw',
    {},
    tag(
      'table',
      {},
      tag('thead', {}, row(head, 'th')),
      tag(
        'tbody',
        {},
        body.map(l => row(l, 'td')),
      ),
    ),
  );
}
// Written into a page, an <svg> needs no xmlns. An image needs it, or it is broken
function asImage(svg: string) {
  const head = /^[^]*?<svg\b[^>]*/.exec(svg)?.[0];
  if (!head) return svg;
  let more = '';
  if (!/\sxmlns\s*=/.test(head)) more += ' xmlns="http://www.w3.org/2000/svg"';
  if (/\sxlink:/.test(svg) && !/\sxmlns:xlink\s*=/.test(head))
    more += ' xmlns:xlink="http://www.w3.org/1999/xlink"';
  return svg.replace(/<svg\b/, '<svg' + more);
}
// first: the line of the file with which the code begins, to number its lines
function codeHTML(b: Block, ctx: Context, one: One, first = 0) {
  // ```mermaid and ```svg are drawn. The words behind that are the caption. As an
  // image, an SVG cannot run anything, not even one from a comment. What takes its
  // place if there are links in it: svg.ts
  const info = b.info ?? '',
    drawn = /^(mermaid|svg)\b\s*(.*)$/.exec(info);
  if (drawn) {
    const src = 'data:image/svg+xml,' + encodeURIComponent(asImage(b.text)),
      alt = drawn[2] || 'A drawing';
    return tag(
      'figure.drawn',
      {},
      drawn[1] === 'svg'
        ? `<svg-picture><img src="${esc(src)}" alt="${esc(alt)}"></svg-picture>`
        : `<mermaid-picture><pre>${esc(b.text)}</pre></mermaid-picture>`,
      !!drawn[2] && tag('figcaption', {}, one(drawn[2])),
    );
  }
  // ```c boot/image.c:90   the code is from there
  const [lang = '', from = ''] = info.split(/\s+/),
    m = /^(.*?)(?::(\d+)(?:[-–](\d+))?)?$/.exec(from)!,
    path = from && pick(m[1]!, ctx, speaksOfOld(ctx.world, from)),
    body = highlight(b.text, langNamed(lang), ctx).join('\n'),
    url = path && srcURL(ctx.world, path, m[2], m[3], ctx.at);
  return (
    (url ? tag('a.from', { 'data-in': true, href: url }, esc(from)) : '') +
    `<pre><code>${first ? numbered(body, first) : body}</code></pre>`
  );
}
function partHTML(
  b: Block,
  ctx: Context,
  join: boolean,
  lines = false,
): string {
  const old = speaksOfOld(ctx.world, b.text),
    one: One = s => inline(join ? s.replace(/\s*\n\s*/g, ' ') : s, ctx, old);
  switch (b.kind) {
    case 'code':
      return codeHTML(b, ctx, one, lines ? b.a + 1 : 0);
    case 'hr':
      return '<hr>';
    case 'ul':
    case 'ol':
      return listHTML(b.text, one);
    case 'table':
      return tableHTML(b.text, one);
    case 'quote': {
      // > [!summary] and the like can be folded, and may have a title behind it
      const m = /^\[!(\w+)\][+-]? *(.*)\s*/.exec(b.text),
        name = m?.[1],
        inner = blocks(b.text.slice(m?.[0].length ?? 0))
          .map(x => partHTML(x, ctx, join))
          .join('');
      if (!name) return `<blockquote>${inner}</blockquote>`;
      const title = m[2] || name[0]!.toUpperCase() + name.slice(1);
      return tag(
        'details.callout',
        { open: true },
        tag('summary', {}, one(title)),
        inner,
      );
    }
  }
  // a picture alone is a figure, and the text in the brackets its caption
  const alone = /^!\[([^\]]+)\]\([^()\s]+\)$/.exec(b.text.trim());
  if (alone && /^(<a [^>]*>)?<img/.test(one(b.text)))
    return tag(
      'figure',
      {},
      one(b.text),
      tag('figcaption', {}, one(alone[1]!)),
    );
  return `<${b.kind}>${one(b.text)}</${b.kind}>`;
}
// lines: those of a listing get their numbers, for comments on them
export const blockHTML = (b: Block, ctx: Context, lines = false) => {
  if (b.html === undefined) return partHTML(b, ctx, true, lines);
  return b.kind === 'h1'
    ? `<h1>${htmlBlock(b, ctx)}</h1>`
    : htmlBlock(b, ctx, lines);
};
// what is inside a heading: the page adds an arrow for folding
export const headingHTML = (b: Block, ctx: Context) =>
  b.html === undefined ? oneLine(b.text, ctx) : htmlBlock(b, ctx);
