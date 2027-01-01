// Where the address in a link of a text leads.
import { tag } from './html.ts';
import { type Context, srcURL } from './world.ts';

type Target = { in: string } | { out: string } | null;
// A page of ours, whatever computer it was copied from. 8767 is our usual port
const OWN = /^(?:http:\/\/(?:127\.0\.0\.1|localhost):8767)?(\/(?![\/\\]).*)$/;
const decoded = (s: string) => {
  try {
    return decodeURIComponent(s);
  } catch {
    return s; // a % that means itself
  }
};
// Where a link in a document leads: a relative one to a file of the repository
export function target(url: string, ctx: Context): Target {
  const w = ctx.world,
    own = OWN.exec(url);
  if (own) return { in: own[1]! };
  if (/^https?:\/\//.test(url)) return { out: url };
  if (/^[\w+.-]+:/.test(url) || !ctx.path) return null;
  const [path = '', hash = ''] = url.split('#'),
    at = ctx.path.split('/').slice(0, -1);
  if (!path) return { in: srcURL(w, ctx.path) + '#' + hash };
  for (const x of decoded(path).split('/'))
    if (x === '..') at.pop();
    else if (x && x !== '.') at.push(x);
  let p = at.join('/');
  if (w.files.has(p + '/README.md')) p += '/README.md';
  if (!w.files.has(p)) return null;
  const l = /^L(\d+)(?:-L?(\d+))?$/.exec(hash);
  return {
    in: srcURL(w, p, l?.[1], l?.[2], ctx.at) + (hash && !l ? '#' + hash : ''),
  };
}
const OUT = { target: '_blank', rel: 'noopener noreferrer' };
// the attributes of a link; true: without a value
export const linkTo = (
  t: NonNullable<Target>,
): Record<string, string | true> =>
  'in' in t ? { href: t.in, 'data-in': true } : { href: t.out, ...OUT };
export const anchor = (t: Target, inner: string) =>
  t ? tag('a', linkTo(t), inner) : inner;
export function picture(url: string, ctx: Context) {
  const t = /\.(png|jpe?g|gif|webp|svg)$/i.test(url) && target(url, ctx);
  return t && 'in' in t
    ? t.in.replace(/^\/src\//, '/picture/').replace(/\?.*/, '')
    : '';
}
