// Text into HTML. All text of files and comments goes through esc, here and
// nowhere else, before React puts it into the page.
const NAMED: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};
export const esc = (s: unknown) =>
  String(s).replace(/[&<>"']/g, c => NAMED[c]!);

type Inner = string | false | null | undefined | Inner[];
// An element: tag('a.dim', { href }, inner, ...). Values of attributes are
// escaped here; "inner" is HTML already. What is false or null is left out.
export function tag(
  what: string,
  attrs: Record<string, unknown> = {},
  ...inner: Inner[]
): string {
  const [name, ...classes] = what.split('.'),
    all: Record<string, unknown> = { class: classes.join(' '), ...attrs },
    text = Object.entries(all)
      .filter(([, v]) => v !== '' && v !== false && v != null)
      .map(([k, v]) => (v === true ? ' ' + k : ` ${k}="${esc(v)}"`))
      .join(''),
    html = (inner.flat(9) as Inner[]).filter(Boolean);
  return `<${name}${text}>${html.join('')}</${name}>`;
}

// for a place that is a link already: a link inside it is not allowed
export const noLinks = (html: string) => html.replace(/<\/?a\b[^>]*>/g, '');

export const slug = (s: string) =>
  s
    .toLowerCase()
    .replace(/[^\w\s-]/g, '')
    .trim()
    .replace(/\s+/g, '-');
