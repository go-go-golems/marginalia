// A block of an HTML text, with our links. The server has written it from its list of
// elements: each < begins a tag, and all others are &lt;. See pkg/htmltext.
import { numbered } from './codelines.ts';
import { highlight, langNamed } from './highlight.ts';
import { esc, tag } from './html.ts';
import { linked } from './links.ts';
import type { Block } from './markdown.ts';
import { anchor, picture, target } from './target.ts';
import { type Context, speaksOfOld } from './world.ts';

const SIGN: Record<string, string> = {
  '&lt;': '<',
  '&gt;': '>',
  '&amp;': '&',
  '&#34;': '"',
  '&#39;': "'",
};
const plain = (s: string) =>
  s.replace(/&(?:lt|gt|amp|#34|#39);/g, m => SIGN[m]!);
const value = (tag: string, name: string) =>
  plain(new RegExp(` ${name}="([^"]*)"`).exec(tag)?.[1] ?? '');

// The server says with which line of the file a listing begins, or the line of each of its
// lines if something between them is not shown.
const listing = (html: string, first: number[]) => {
  const only = /^(<code[^>]*>)((?:(?!<\/?code)[^])*)(<\/code>)$/.exec(html);
  return only
    ? only[1]! + numbered(only[2]!, ...first) + only[3]!
    : numbered(html, ...first);
};
export function htmlBlock(b: Block, ctx: Context, lines = false): string {
  const old = speaksOfOld(ctx.world, b.text),
    parts = b.html!.split(/(<[^>]*>)/);
  let out = '',
    code = 0,
    pre = false,
    before = '', // what stands before the listing that we are in
    first: number[] = [], // and its first line, if they shall have numbers
    formula = false, // in <math>: only what is code there can be a name
    link: string | null = null; // how the link ends that we are in
  parts.forEach((x, i) => {
    if (!x.startsWith('<')) {
      const s = plain(x);
      if (link !== null || (formula && !code)) out += esc(s);
      // code without elements in it gets our colours
      else if (
        pre &&
        parts[i + 1] === '</code>' &&
        /^<code/.test(parts[i - 1]!)
      )
        out += highlight(
          s,
          langNamed(value(parts[i - 1]!, 'data-lang')),
          ctx,
        ).join('\n');
      else out += linked(s, ctx, code > 0, old);
      return;
    }
    const [, end, name] = /^<(\/?)(\w+)/.exec(x)!;
    if (name === 'a') {
      if (end) {
        out += link ?? '';
        link = null;
        return;
      }
      const t = target(value(x, 'href'), ctx);
      link = t ? '</a>' : '';
      out += t ? anchor(t, '').slice(0, -4) : '';
      return;
    }
    if (name === 'img') {
      const src = value(x, 'src'),
        shown = /^data:image\//.test(src) ? src : picture(src, ctx),
        alt = value(x, 'alt'),
        img = shown ? tag('img', { src: shown, alt }).slice(0, -6) : esc(alt);
      // in a link, the whole drawing is one
      out +=
        link === null && src.startsWith('data:image/svg+xml,')
          ? `<svg-picture>${img}</svg-picture>`
          : img;
      return;
    }
    if (name === 'code') code += end ? -1 : 1;
    if (name === 'pre') {
      pre = !end;
      if (end)
        out = before + (first.length ? listing(out, first) : out) + '</pre>';
      else {
        before = out + '<pre>';
        out = '';
        first = lines ? value(x, 'data-line').split(' ').map(Number) : [];
      }
      return;
    }
    if (name === 'math') formula = !end;
    if (name === 'table')
      out += end ? '</table></div>' : '<div class="tw"><table>';
    else out += x;
  });
  return out;
}
