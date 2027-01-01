// The lines of a listing in a text, each with its number in the file, so that one can
// comment on it. This works on HTML that is finished: an element that goes over several
// lines, such as a long comment, is closed at the end of a line and begun again.
const VOID = /^<(?:br|img|hr)\b/;
const BUTTON =
  '<button type="button" class="on" tabindex="-1" aria-label="Comment on this line"></button>';

// The numbers are those of the first lines. The others follow the last one.
export function numbered(html: string, ...first: number[]): string {
  const open: string[] = [];
  let out = '',
    line = '',
    k = 0,
    n = 0;
  const end = (sign: string) => {
    n = first[k++] ?? n + 1;
    const close = open.map(x => `</${/^<(\w+)/.exec(x)![1]}>`).reverse();
    out += `<span class="cl" data-n="${n}">${BUTTON}${line}${close.join('')}${sign}</span>`;
    line = open.join('');
  };
  for (const x of html.split(/(<[^>]*>|\n)/)) {
    if (x === '\n') {
      end(x);
      continue;
    }
    if (x.startsWith('</')) open.pop();
    else if (x.startsWith('<') && !VOID.test(x)) open.push(x);
    line += x;
  }
  if (line) end('');
  return out;
}
// which lines of the file are in such a listing
export const numbersIn = (html: string) =>
  new Set(
    [...html.matchAll(/<span class="cl" data-n="(\d+)"/g)].map(m => +m[1]!),
  );
