// Comments on single lines of a listing in a text.
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const CODE = 'docs/code.md',
  w = useWindow({
    files: {
      ['repo/' + CODE]:
        '# Code\n\n```c\nint a;\nint b;\nint c;\nint d;\n```\n\nThe end.\n',
    },
  }),
  CH3 = 'book/ch3.html',
  read = (f: string) => readFileSync(join(w.repo, f), 'utf8'),
  lineOf = (f: string, words: string) =>
    read(f)
      .split('\n')
      .findIndex(l => l.includes(words)) + 1;

// The line with these words, and how to begin a comment on it
const line = (p: Page, words: string) => p.locator('.cl', { hasText: words });
async function press(p: Page, words: string) {
  await line(p, words).hover();
  await line(p, words).locator('.on').click();
}
const threadsOn = async (f: string) =>
  (
    (await w.get('/api/file?path=' + f)) as {
      threads: { at: number; to: number; quote: string[] }[];
    }
  ).threads.map(t => [t.at, t.to, t.quote.join('|')]);
// what stands below a line
const below = (p: Page, words: string) =>
  line(p, words).evaluate(
    e => (e.nextElementSibling as HTMLElement | null)?.className ?? '',
  );

test('a comment on one line stands below it and moves with it', async () => {
  const p = await w.open('/doc/' + CH3),
    at = lineOf(CH3, 'long sum');
  // the lines are as far apart as in code without them: 1.58 x 12.8px
  expect((await line(p, 'long sum').boundingBox())!.height).toBeCloseTo(
    20.2,
    0,
  );
  await press(p, 'long sum');
  await p.keyboard.type('Why long?');
  expect(await below(p, 'long sum')).toBe('incode');
  await line(p, 'long sum').and(p.locator('.sel')).waitFor();
  await p.keyboard.press('Control+Enter');
  await p.locator('.cl.has + .incode .msg', { hasText: 'Why long?' }).waitFor();
  expect(await threadsOn(CH3)).toEqual([[at, at, '    long sum = 10 + 32;']]);
  await w.picture(p, 'line');

  // somebody else who opens it, and a new line above
  const before = read(CH3);
  writeFileSync(
    join(w.repo, CH3),
    before.replace('    long sum', '    int n;\n    long sum'),
  );
  try {
    await p.reload();
    await p.locator('.incode .msg', { hasText: 'Why long?' }).waitFor();
    expect(await line(p, 'long sum').getAttribute('data-n')).toBe(
      String(at + 1),
    );
    expect(await below(p, 'long sum')).toBe('incode');
  } finally {
    writeFileSync(join(w.repo, CH3), before);
  }
});

test('who writes keeps the cursor when something else changes', async () => {
  const p = await w.open('/doc/' + CH3),
    field = p.locator('.incode textarea'),
    before = read(CH3);
  await press(p, 'return sum');
  await p.keyboard.type('One');
  // another comment in the same listing, above
  w.cli(['comments', 'ask', CH3, String(lineOf(CH3, '/* the sum'))], 'Is it?');
  await p.locator('.incode .msg', { hasText: 'Is it?' }).waitFor();
  await p.keyboard.type(' two');
  // the listing itself: all its lines are new elements then
  writeFileSync(
    join(w.repo, CH3),
    before
      .replace('10 + 32', '10 + 30 + 2')
      .replace('<p>It is a', '<p>New</p>\n<p>It is a'),
  );
  try {
    await line(p, '10 + 30 + 2').waitFor();
    await p.keyboard.type(' three');
    expect(await field.inputValue()).toBe('One two three');
    expect(await below(p, 'return sum')).toBe('incode');
  } finally {
    writeFileSync(join(w.repo, CH3), before);
  }
  await line(p, '10 + 32').waitFor();
  await p.keyboard.type(' four');
  expect(await field.inputValue()).toBe('One two three four');
  await p.locator('.incode button', { hasText: 'Cancel' }).click();
  expect(await below(p, 'return sum')).toBe('cl'); // the next line
});

test('several lines, by a drag or a selection', async () => {
  const p = await w.open('/doc/' + CODE);
  const from = (await line(p, 'int b;').locator('.on').boundingBox())!,
    to = (await line(p, 'int c;').boundingBox())!,
    end = (await p.locator('.blk', { hasText: 'The end' }).boundingBox())!;
  await p.mouse.move(from.x + 5, from.y + 5);
  await p.mouse.down();
  await p.mouse.move(to.x + 60, to.y + 5, { steps: 3 });
  expect(await p.locator('.cl.sel').count()).toBe(2);
  await p.mouse.move(end.x + 20, end.y + 5); // it does not leave the listing
  expect(await p.locator('.cl.sel').count()).toBe(2);
  await p.mouse.move(to.x + 60, to.y + 5);
  await p.mouse.up();
  await p.keyboard.type('Both');
  await p.keyboard.press('Control+Enter');
  await p.locator('.incode .msg', { hasText: 'Both' }).waitFor();
  expect(await below(p, 'int c;')).toBe('incode');
  expect(await threadsOn(CODE)).toEqual([[5, 6, 'int b;|int c;']]);

  // the whole block has its own button, and its comment stands below it
  await p.locator('.blk.code').hover();
  await p.locator('.blk.code > .add').click();
  await p.keyboard.type('All of it');
  await p.keyboard.press('Control+Enter');
  await p.locator('.msg', { hasText: 'All of it' }).waitFor();
  expect(
    await p.locator('.incode .msg', { hasText: 'All of it' }).count(),
  ).toBe(0);
  expect((await threadsOn(CODE)).map(t => t.slice(0, 2))).toContainEqual([
    3, 8,
  ]);

  // words in two lines, with the right button
  await p.evaluate(() => {
    const at = (words: string) =>
        [...document.querySelectorAll('.cl')].find(e =>
          e.textContent.includes(words),
        )!,
      text = (e: Element) => {
        const w = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
        return w.nextNode()!;
      },
      r = document.createRange();
    r.setStart(text(at('int a;')), 0);
    r.setEnd(text(at('int b;')), 3);
    getSelection()!.removeAllRanges();
    getSelection()!.addRange(r);
  });
  expect(await p.evaluate(() => getSelection()!.toString())).toBe(
    'int a;\nint',
  );
  await line(p, 'int a;').click({ button: 'right', position: { x: 30, y: 8 } });
  await p.locator('.menu button', { hasText: 'Comment on' }).click();
  expect(await p.locator('.incode .was').innerText()).toMatch(/int a;\s+int$/);
  expect(await below(p, 'int b;')).toBe('incode');
});

test('an address leads to a line of the listing', async () => {
  const n = lineOf(CH3, 'return sum'),
    p = await w.open(`/doc/${CH3}#L${n}`);
  await p.locator('.cl.flash', { hasText: 'return sum' }).waitFor();
  expect(await p.locator('.flash').count()).toBe(1);
  await line(p, 'long start').click({
    button: 'right',
    position: { x: 60, y: 8 },
  });
  expect(await p.locator('.menu button').allInnerTexts()).toEqual([
    'Comment on this line',
    'Note to myself',
    'Bookmark',
    'Copy a link to this line',
  ]);
});

const CELL = 'book/cell.html',
  HIDDEN = 'book/hidden.html',
  v = useWindow({
    files: {
      ['repo/' + CELL]:
        '<h1>Cells</h1>\n\n<table>\n<tr><td>before</td><td><pre><code>one\ntwo</code></pre></td></tr>\n</table>\n',
      ['repo/' + HIDDEN]:
        '<h1>Hidden</h1>\n\n<pre><code>one;\n<!-- not\nshown -->two;\nthree;</code></pre>\n',
    },
  });

test('a listing in a cell of a table has no empty lines around it', async () => {
  const p = await v.open('/doc/' + CELL);
  const pre = p.locator('td pre');
  await pre.locator('.cl').nth(1).waitFor();
  const gaps = await pre.evaluate(e => {
    const box = e.getBoundingClientRect(),
      lines = [...e.querySelectorAll('.cl')].map(l =>
        l.getBoundingClientRect(),
      );
    return [lines[0]!.top - box.top, box.bottom - lines.at(-1)!.bottom];
  });
  expect(gaps).toEqual([12, 12]); // its padding, and nothing else
  const below = await pre.evaluate(
    e =>
      e.closest('td')!.getBoundingClientRect().bottom -
      e.getBoundingClientRect().bottom,
  );
  expect(Math.round(below)).toBe(8); // that of the cell, and its line
});

test('a comment stands on its line behind lines that are not shown', async () => {
  const p = await v.open('/doc/' + HIDDEN);
  await press(p, 'three;');
  await p.keyboard.type('Which one?');
  await p.keyboard.press('Control+Enter');
  await p.locator('.incode', { hasText: 'Which one?' }).first().waitFor();
  // the page shows it before the server has it
  await expect
    .poll(async () => {
      const { threads } = (await v.get('/api/file?path=' + HIDDEN)) as {
        threads: { at: number; quote: string[] }[];
      };
      return threads.map(t => [t.at, t.quote]);
    })
    .toEqual([[6, ['three;</code></pre>']]]);
});
