// Links in diagrams: cards, menus and tabs as in the text around them, and nothing that a
// drawing in a comment could do to the page.
import type { Locator, Page } from 'playwright';
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const svg = (inside: string, more = '') =>
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 60" width="400" height="60"${more}>${inside}</svg>`,
  fenced = (kind: string, s: string) => '```' + kind + '\n' + s + '\n```\n\n';

const plan = `# Plan

${fenced(
  'mermaid',
  `flowchart LR
  A["map_image()"] --> B[Open it]
  B --> C[gone]
  C --> D[map_image]
  D --> E[last]
  E --> F["boot/image.c:8 and then map()"]
  click B href "../boot/image.h" "The head"
  click C href "../boot/gone.c"`,
)}
Two drawings with the same ids and classes:

${fenced(
  'svg',
  svg(`<style>:root { --ink: rgb(1, 2, 3) } .box { fill: var(--ink) } p { display: none }</style>
<defs><marker id="tip"><path d="M0 0L9 9"/></marker></defs>
<rect class="box" id="one" width="100" height="40"/><text x="110" y="25">calls map_image() first</text>
<a href="../boot/image.h"><title>A hint</title><text x="310" y="25">the head</text></a>`),
)}
${fenced(
  'svg',
  svg(`<style>.box { fill: rgb(7, 8, 9) }</style>
<rect class="box" id="one" width="100" height="40"/><text x="110" y="25">map_image</text>
<a href="../boot/gone.c"><text id="dead" x="310" y="25">dead</text></a>`),
)}
${fenced('svg', '<svg viewBox="0 0 400 60" width="400"><rect width="100" height="40"/><text x="110" y="25">only words</text></svg>')}
${fenced('svg', '<svg xmlns="http://www.w3.org/2000/svg"><text>map_image() <b></text></svg>')}
The end.
`;
const chapter = `<article id="ch4"><h1>A chapter</h1>
<p>Text.</p>
<figure><svg viewBox="0 0 400 60"><title>Two boxes</title><rect class="box" width="100" height="40"/>
<a href="#there"><text x="110" y="25">there</text></a><text x="210" y="25">map_image()</text>
<a href="#ch2"><text x="310" y="25">tables</text></a></svg></figure>
<p><a href="../boot/image.h"><svg viewBox="0 0 400 60"><text x="10" y="25">map_image()</text></svg></a></p>
${'<p>More.</p>\n'.repeat(60)}<h2 id="there">There</h2></article>
`;
const ran = "console.error('ran')",
  evil = svg(
    `<script>${ran}</script><style>:host, :root { position: fixed !important; inset: 0 !important; z-index: 99; contain: none !important }
.view, p { display: none !important } @import url(https://a.example/x.css);</style>
<foreignObject width="100" height="40"><form xmlns="http://www.w3.org/1999/xhtml"><input name="bad"/></form></foreignObject>
<a id="a1" href="javascript:${ran}"><text y="20">one</text></a>
<a id="a2" xmlns:xlink="http://www.w3.org/1999/xlink" xlink:href="javascript:${ran}"><text y="40">two</text></a>
<a id="a3" href="../boot/image.h" onclick="${ran}" data-in="" data-ticket="X" data-id="boot/image.c/map"><set attributeName="href" to="javascript:${ran}"/>
<animate attributeName="xlink:href" values="javascript:${ran}"/><text x="100" y="20">three</text></a>
<image href="https://a.example/x.png" width="9" height="9" onerror="${ran}"/><use href="https://a.example/x.svg#a"/>
<rect id="far" width="5" height="5" onload="${ran}" style="position: fixed"/><text x="200" y="20">map_image()</text>`,
    ` onload="${ran}"`,
  );

const w = useWindow({
  files: { 'repo/docs/plan.md': plan, 'repo/book/ch4.html': chapter },
});
const drawing = (p: Page, n: number) =>
  p.locator('svg-picture').nth(n).locator('svg');
// By hand: Playwright takes a link in a <text> for covered by what is below the words
const at = async (p: Page, l: Locator) => {
  await l.scrollIntoViewIfNeeded();
  const b = (await l.boundingBox())!;
  await p.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
};
const press = async (p: Page, l: Locator, button?: 'right') => {
  await at(p, l);
  await p.mouse.down({ button });
  await p.mouse.up({ button });
};

test('a Mermaid diagram has links like the text', async () => {
  const p = await w.open('/doc/docs/plan.md'),
    box = p.locator('mermaid-picture[data-drawn="yes"]');
  await box.locator('svg').waitFor();
  const links = () =>
    box
      .locator('a')
      .evaluateAll(as =>
        as.map(a => a.textContent!.trim() + ' ' + a.getAttribute('href')),
      );
  // `last` could be a word, and a file that is gone has no link
  const all = [
    'map_image /src/boot/image.c#L8',
    'Open it /src/boot/image.h',
    'map_image /src/boot/image.c#L8',
    'boot/image.c:8 /src/boot/image.c#L8',
    'map /src/boot/image.c#L5',
  ];
  await expect.poll(links).toEqual(all);
  await at(p, box.locator('a').first());
  await p.locator('#card', { hasText: 'map_image' }).waitFor();
  await w.picture(p, 'mermaid-links');
  await p.mouse.move(5, 5);
  await p.locator('#card').waitFor({ state: 'detached' });

  await p.evaluate(() => Object.assign(window, { stays: true }));
  await press(p, box.locator('a').nth(1));
  await p.locator(SHOWN + ' h1', { hasText: 'image.h' }).waitFor();
  expect(await p.evaluate(() => 'stays' in window)).toBe(true);

  // drawn again for the dark, it has them again
  await p.getByRole('button', { name: 'Dark' }).click();
  await expect.poll(links).toEqual(all);
});

test('an SVG with links is a drawing of its own in the page', async () => {
  const p = await w.open('/doc/docs/plan.md'),
    first = drawing(p, 0),
    second = drawing(p, 1),
    fill = (n: number) =>
      drawing(p, n)
        .locator('#one')
        .evaluate(e => getComputedStyle(e).fill);
  await first.waitFor();
  expect(await first.locator('a').count()).toBe(2);
  expect(await first.locator('title').count()).toBe(0);
  // same classes and ids, and each has its own; the page keeps its paragraphs
  expect([await fill(0), await fill(1)]).toEqual([
    'rgb(1, 2, 3)',
    'rgb(7, 8, 9)',
  ]);
  expect(await p.locator('.prose p').last().isVisible()).toBe(true);
  // what leads nowhere is words, but keeps its name
  expect(await second.locator('a').count()).toBe(1);
  expect(await second.locator('#dead').textContent()).toBe('dead');
  // nothing to press, or no XML: still an image
  for (const n of [2, 3]) {
    expect(await p.locator('svg-picture').nth(n).locator('svg').count()).toBe(
      0,
    );
    expect(await p.locator('svg-picture img').nth(n).isVisible()).toBe(true);
  }
  expect((await first.boundingBox())!.width).toBe(400);
  // this one has no xmlns
  const plain = p.locator('svg-picture img').nth(2);
  expect(await plain.evaluate(e => (e as HTMLImageElement).naturalWidth)).toBe(
    400,
  );
  await w.picture(p, 'svg-links');

  // the pointer comes into the drawing beside a link, and goes to it from there
  await at(p, first.locator('#one'));
  await at(p, first.locator('a').first());
  await p.locator('#card', { hasText: 'map_image' }).waitFor();
  await at(p, first.locator('#one'));
  await p.locator('#card').waitFor({ state: 'detached' });

  await press(p, first.locator('a').first(), 'right');
  await p.locator('.menu', { hasText: 'Open on the right' }).waitFor();
  await p.keyboard.press('Escape');

  await p.evaluate(() => Object.assign(window, { stays: true }));
  await press(p, first.locator('a').nth(1));
  await p.locator(SHOWN + ' h1', { hasText: 'image.h' }).waitFor();
  expect(await p.evaluate(() => 'stays' in window)).toBe(true);
});

test('an SVG in an HTML text has them, too', async () => {
  const p = await w.open('/doc/book/ch4.html'),
    one = drawing(p, 0);
  await one.waitFor();
  expect(await one.getAttribute('aria-label')).toBe('Two boxes');
  // in a link, the whole drawing is one
  expect(await p.locator('svg-picture').count()).toBe(1);
  expect(await p.locator('.prose a > img').count()).toBe(1);
  // a place in this file, and another file of the book
  expect(await one.locator('a').last().getAttribute('href')).toBe(
    '/doc/book/ch2.html#ch2',
  );
  await press(p, one.locator('a').first());
  await expect
    .poll(() =>
      p
        .locator('.prose h2')
        .evaluate(e => e.getBoundingClientRect().top < innerHeight),
    )
    .toBe(true);
});

test('a drawing in a comment can do nothing to the page', async () => {
  const p = await w.open('/doc/docs/plan.md');
  await drawing(p, 0).waitFor();
  const end = p.locator('.blk.p', { hasText: 'The end.' });
  await end.hover();
  await end.locator('.add').click();
  await p.locator('.write textarea').fill(fenced('svg', evil));
  await p.locator('.write .primary').click();
  const mine = p.locator('.thread svg-picture'),
    it = mine.locator('svg');
  await it.waitFor();
  expect(
    await it.evaluate(e => {
      const all = [e, ...e.querySelectorAll('*')];
      return {
        names: [...new Set(all.map(x => x.localName))].sort(),
        bad: all
          .flatMap(x => [...x.attributes])
          .filter(a => /^on|script:|example|ticket/.test(a.name + a.value))
          .map(a => a.name + '=' + a.value),
        links: [...e.querySelectorAll('a')].map(a => [
          a.id,
          a.getAttribute('href'),
          a.dataset.id,
        ]),
      };
    }),
  ).toEqual({
    names: ['a', 'g', 'image', 'rect', 'svg', 'text', 'use'],
    bad: [],
    links: [
      ['a3', '/src/boot/image.h', undefined],
      ['', '/src/boot/image.c#L8', 'boot/image.c/map_image'],
    ],
  });
  // its frame is that of the comment, whatever its styles say
  const [frame, thread] = await Promise.all(
    [mine, p.locator('.thread')].map(l => l.boundingBox()),
  );
  expect(frame!.width).toBeLessThanOrEqual(thread!.width);
  expect(frame!.height).toBeLessThan(200);
  expect(
    await p.evaluate(() => {
      const top = document.elementFromPoint(20, 20)!;
      return top.localName !== 'svg-picture';
    }),
  ).toBe(true);
  expect(await p.locator('.prose p').last().isVisible()).toBe(true);
  await w.picture(p, 'svg-evil');
});
