// A chapter in HTML: read like any other text, and it cannot run anything.
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { SOURCE, useWindow } from './window.ts';

const w = useWindow();

test('a chapter in HTML is a text like the others', async () => {
  const p = await w.open('/doc/book/ch2.html'),
    said: string[] = [];
  p.on('console', m => said.push(m.text()));
  const doc = p.locator('.view.doc:not(.off)');
  await doc.locator('h1', { hasText: 'Page tables' }).waitFor();
  expect(await doc.locator('.tw td').allInnerTexts()).toEqual([
    '0',
    'present <b>',
  ]);

  // its style sheet colours the drawing, which has the size of its viewBox
  const drawing = doc.locator('figure img');
  await drawing.scrollIntoViewIfNeeded();
  await expect
    .poll(() => drawing.evaluate((i: HTMLImageElement) => i.naturalWidth))
    .toBe(90);
  const colour = await drawing.evaluate((i: HTMLImageElement) => {
    const c = document.createElement('canvas').getContext('2d')!;
    c.drawImage(i, 0, 0);
    return [...c.getImageData(5, 5, 1, 1).data].join();
  });
  expect(colour).toBe('51,102,204,255');
  await w.picture(p, 'html');

  // nothing of the file runs, also if somebody clicks on it
  await doc
    .locator('.blk', { hasText: 'A loader calls' })
    .click({ position: { x: 4, y: 4 } });
  expect(
    await doc.locator('script, [onclick], [onerror], [style*=fixed]').count(),
  ).toBe(0);
  expect(said.join()).not.toContain('ran');

  // a name leads to the source, #ch10 to another chapter
  await doc.locator('a', { hasText: 'chapter 10' }).click();
  await p.locator('.view.doc:not(.off) h1', { hasText: 'Memory' }).waitFor();
  expect(p.url()).toMatch(/\/doc\/book\/ch10\.html#ch10$/);
});

test('a link leads to a place in the chapter', async () => {
  const p = await w.open('/doc/book/ch2.html#s2-2');
  const faults = p.locator('.blk[data-ids~="s2-2"]');
  await faults.waitFor();
  await expect
    .poll(async () => (await faults.boundingBox())!.y)
    .toBeLessThan(880); // the text ends below it
  expect(await p.locator(SOURCE).count()).toBeLessThanOrEqual(1);
});

test('a heading is found as it is, and as GitHub writes it', async () => {
  for (const [to, title] of [
    ['with-foo--bar', 'With foo--bar'],
    ['this-that', 'This & that'],
    ['this--that', 'This & that'],
  ]) {
    const p = await w.open('/doc/docs/README.md#' + to);
    await p.locator('.blk.flash', { hasText: title }).waitFor();
  }
});

test('a comment on a paragraph of HTML moves with it', async () => {
  const p = await w.open('/doc/book/ch2.html'),
    block = p.locator('.blk', { hasText: 'Paragraph 3.' });
  await block.hover();
  await block.locator('.add').click();
  await p.locator('.write textarea').fill('Is this right?');
  await p.locator('.write textarea').press('Control+Enter');
  await p.locator('.msg', { hasText: 'Is this right?' }).waitFor();
  const file = join(w.repo, 'book/ch2.html'),
    before = readFileSync(file, 'utf8');
  writeFileSync(
    file,
    before.replace('<h2 id="s2-1">', '<p>New.</p>\n\n<h2 id="s2-1">'),
  );
  try {
    await p.reload();
    const after = p.locator('.blk', { hasText: 'Paragraph 3.' });
    await after.waitFor();
    const line = before.split('\n').findIndex(l => l === '<p>Paragraph 3.</p>');
    await p.locator('.msg', { hasText: 'Is this right?' }).waitFor();
    expect(await after.getAttribute('data-a')).toBe(String(line + 3));
  } finally {
    writeFileSync(file, before);
  }
});
