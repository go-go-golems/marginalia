import { expect, test } from 'vitest';
import { numbered, numbersIn } from './codelines.ts';
import { blockHTML, blocks } from './markdown.ts';
import { makeWorld } from './world.ts';

// what stands on each line, without our button
const lines = (html: string) =>
  [
    ...html.matchAll(
      /<span class="cl" data-n="(\d+)"><button[^>]*><\/button>([^]*?)<\/span>(?=<span class="cl"|$|<\/code>)/g,
    ),
  ].map(m => [+m[1]!, m[2]]);

test('each line has its number', () => {
  expect(lines(numbered('a\n\nb', 7))).toEqual([
    [7, 'a\n'],
    [8, '\n'],
    [9, 'b'],
  ]);
  // a file often ends its listing with a line break
  expect(lines(numbered('a\n', 1))).toEqual([[1, 'a\n']]);
  expect(numbered('', 1)).toBe('');
  expect(lines(numbered('a\nb\nc', 7, 9)).map(x => x[0])).toEqual([7, 9, 10]);
  expect([...numbersIn(numbered('a\nb', 4))]).toEqual([4, 5]);
});
test('an element over several lines is closed and begun again', () => {
  expect(
    lines(numbered('<b class="c">x <i>y\nz</i>\n</b>w<br>v\nu', 1)),
  ).toEqual([
    [1, '<b class="c">x <i>y</i></b>\n'],
    [2, '<b class="c"><i>z</i></b>\n'],
    [3, '<b class="c"></b>w<br>v\n'],
    [4, 'u'],
  ]);
});
test('in Markdown the code begins below the fence, in HTML where the server says', () => {
  const world = makeWorld(
      { facets: [], glossary: {}, collections: [] } as never,
      [],
      [],
      [],
    ),
    b = blocks('a\n\n```c\n/* x\n   y */\nint z;\n```\n', [])[1]!,
    html = (s: string) =>
      blockHTML(
        { kind: 'figure', a: 1, b: 9, text: '', html: s },
        { world },
        true,
      );
  expect(lines(blockHTML(b, { world }, true)).map(x => x[0])).toEqual([
    4, 5, 6,
  ]);
  expect(blockHTML(b, { world })).not.toContain('class="cl"');
  expect(
    html(
      '<figure><pre data-line="5"><code data-lang="c">a\nb</code></pre><figcaption>x\ny</figcaption></figure>',
    ).replace(/<button[^>]*><\/button>/g, ''),
  ).toBe(
    '<figure><pre><code data-lang="c"><span class="cl" data-n="5">a\n</span><span class="cl" data-n="6">b</span></code></pre><figcaption>x\ny</figcaption></figure>',
  );
  expect(
    html(
      '<pre data-line="5"><b>$</b> <code>ls</code>\n<code>a</code></pre>',
    ).match(/<span class="cl" data-n="\d+">/g),
  ).toHaveLength(2);
  expect(
    lines(html('<pre data-line="1 3 4"><code>a\nb\nc</code></pre>')).map(
      x => x[0],
    ),
  ).toEqual([1, 3, 4]); // a comment of two lines stands before b
});
