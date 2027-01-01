// Links in a drawing that is in the page already: those that its author wrote, and the
// names, files and words in its labels. They become links as in the text around it.
import { open, type Ref, refs } from './links.ts';
import { linkTo, target } from './target.ts';
import { type Context, speaksOfOld } from './world.ts';

// An element that is a drawing. What a word in it means, it hears from shell/Html.tsx.
export interface Drawing extends HTMLElement {
  context: Context;
}
export const DRAWINGS = 'mermaid-picture, svg-picture';

const PARTS = [
  'world',
  'path',
  'at',
  'files',
  'meaning',
  'own',
  'old',
] as const satisfies (keyof Context)[];
// some pages make a new context with the same content each time they are drawn
export const same = (a: Context | undefined, b: Context) =>
  !!a && PARTS.every(k => a[k] === b[k]);

// map_image, showCard or DocumentView, and not Start: that can be a word of English
const isName = (s: string) =>
  /^[A-Za-z_]\w*$/.test(s) && /[A-Za-z\d]_\w|[a-z\d][A-Z]/.test(s);
// A label is read as a sentence, unless it is one word that can only be a name.
export function labelRefs(text: string, ctx: Context, old: boolean): Ref[] {
  const word = text.trim(),
    from = text.indexOf(word);
  return isName(word)
    ? refs(word, ctx, true, old).map(r => ({
        ...r,
        from: r.from + from,
        to: r.to + from,
      }))
    : refs(text, ctx, false, old);
}

export const SVG = 'http://www.w3.org/2000/svg',
  XLINK = 'http://www.w3.org/1999/xlink';
const MINE = /^(href|target|rel|download|ping|data-.*)$/; // in a link, only we say this
const within = (e: Element, names: string) => !!e.parentElement?.closest(names);

// a link that leads nowhere is no link, but can have a place and a look
function unlink(a: Element) {
  const name =
      a.namespaceURI !== SVG ? 'span' : within(a, 'text') ? 'tspan' : 'g',
    e = document.createElementNS(a.namespaceURI, name);
  for (const x of a.attributes)
    if (!x.namespaceURI && !MINE.test(x.name)) e.setAttribute(x.name, x.value);
  e.append(...a.childNodes);
  a.replaceWith(e);
}
function ours(a: Element, ctx: Context) {
  const to = target(
    a.getAttribute('href') ?? a.getAttributeNS(XLINK, 'href') ?? '',
    ctx,
  );
  if (!to) {
    unlink(a);
    return 0;
  }
  a.removeAttributeNS(XLINK, 'href');
  for (const x of [...a.attributes])
    if (MINE.test(x.name)) a.removeAttribute(x.name);
  for (const [k, v] of Object.entries(linkTo(to)))
    a.setAttribute(k, v === true ? '' : v);
  return 1;
}

const anchorFor = (r: Ref, ctx: Context, near: Element) => {
  const t = document.createElement('template'),
    a = document.createElementNS(near.namespaceURI, 'a');
  t.innerHTML = open(r, ctx) + '</a>';
  for (const x of t.content.firstElementChild!.attributes)
    a.setAttribute(x.name, x.value);
  return a;
};
function label(t: Text, ctx: Context, old: boolean) {
  const all = labelRefs(t.data, ctx, old),
    parts: (Node | string)[] = [];
  let at = 0;
  for (const r of all) {
    const a = anchorFor(r, ctx, t.parentElement!);
    a.textContent = t.data.slice(r.from, r.to);
    parts.push(t.data.slice(at, r.from), a);
    at = r.to;
  }
  if (all.length) t.replaceWith(...parts, t.data.slice(at));
  return all.length;
}

// gives how many links there are then
export function link(drawing: Element, ctx: Context): number {
  let n = 0;
  for (const a of [...drawing.querySelectorAll('a')]) n += ours(a, ctx);
  const old = speaksOfOld(ctx.world, drawing.textContent),
    walk = document.createTreeWalker(drawing, NodeFilter.SHOW_TEXT),
    texts: Text[] = [];
  while (walk.nextNode()) texts.push(walk.currentNode as Text);
  for (const t of texts)
    if (!t.parentElement!.closest('a, style, script, title, desc, metadata'))
      n += label(t, ctx, old);
  return n;
}
