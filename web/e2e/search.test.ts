// Ctrl-K: a window that finds everything.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { SHOWN, SOURCE, useWindow } from './window.ts';

const w = useWindow();
const box = (p: Page) => p.getByRole('dialog', { name: 'Search' }),
  field = (p: Page) => p.getByRole('combobox', { name: 'Search' }),
  found = (p: Page) => box(p).getByRole('option'),
  chosen = (p: Page) => box(p).locator('[aria-selected="true"]');
async function start(p: Page, words = '') {
  await p.locator('#filter').waitFor(); // the page is there
  await p.keyboard.press('Control+k');
  await p.keyboard.type(words);
}
async function ask(p: Page, words: string) {
  await start(p, words);
  await found(p).first().waitFor();
}

test('words of a text lead to their place', async () => {
  const p = await w.open('/commits');
  await ask(p, 'paragraph 27');
  await expect.poll(() => found(p).count()).toBe(1);
  expect(await found(p).innerText()).toMatch(
    /Page tables[^]*Book › Entries[^]*In the text[^]*Paragraph 27\./,
  );
  await w.picture(p, 'search');
  await p.keyboard.press('Enter');
  await box(p).waitFor({ state: 'detached' });
  await p
    .locator(SHOWN + ' .blk.flash', { hasText: 'Paragraph 27.' })
    .waitFor();
});

test('Enter right behind the last letter waits for its answer', async () => {
  const p = await w.open('/');
  let held = 0;
  await p.route('**/api/search?q=map_image*', async r => {
    held++;
    await new Promise(go => setTimeout(go, 600));
    await r.continue();
  });
  await start(p, 'map_image');
  await p.keyboard.press('Enter');
  await p.locator(SOURCE + ' .ln.flash', { hasText: 'map_image' }).waitFor();
  expect(held).toBe(1);
  expect(await box(p).count()).toBe(0);
  // a source opens beside the text, as from a link in it
  expect(await p.locator(SHOWN).count()).toBe(2);
});

test('the keys: up and down, one kind, beside, and back', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.prose h1').waitFor();
  await ask(p, 'boot');
  const first = await chosen(p).innerText();
  await p.keyboard.press('ArrowDown');
  expect(await chosen(p).innerText()).not.toBe(first);
  expect(await field(p).getAttribute('aria-activedescendant')).toBe(
    await chosen(p).getAttribute('id'),
  );
  await p.keyboard.press('ArrowUp');
  await p.keyboard.press('ArrowUp'); // from the first to the last
  expect(await chosen(p).getAttribute('id')).toBe(
    'found-' + ((await found(p).count()) - 1),
  );
  // Tab goes from kind to kind, and the field keeps the focus
  const kind = box(p).locator('.kinds [aria-pressed="true"]');
  expect(await kind.innerText()).toMatch(/^All/);
  await p.keyboard.press('Tab');
  await expect.poll(() => kind.innerText()).not.toMatch(/^All/);
  await box(p).locator('.kinds button', { hasText: 'Files' }).click();
  await expect
    .poll(async () => [
      ...new Set(await box(p).locator('#found i').allInnerTexts()),
    ])
    .toEqual(['File']);
  await p.keyboard.type('/image.c');
  await expect.poll(() => found(p).count()).toBe(1);
  await p.keyboard.press('Control+Enter');
  await p.locator(SOURCE + ' h1', { hasText: 'image.c' }).waitFor();
  expect(await p.locator('.view.doc:not(.off)').count()).toBe(1);
});

test('before anything is typed: what was used last, and the pages', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.prose h1').waitFor();
  await p.goto(w.url('/commits'));
  await p.locator(SHOWN + ' h1', { hasText: 'Commits' }).waitFor();
  await p.keyboard.press('Control+k');
  await found(p).first().waitFor();
  expect(await chosen(p).innerText()).toMatch(/Initial boot[^]*Opened last/);
  await box(p).getByText('Reports', { exact: true }).waitFor();
  await w.picture(p, 'search-start');
  await p.keyboard.press('Enter'); // back to the text before
  await p.waitForURL('**/lab/01-initial-boot');
});

test('it takes the focus and gives it back', async () => {
  const p = await w.open('/');
  await p.locator('#filter').fill('ima');
  await p.keyboard.press('Control+k');
  await field(p).fill('boot');
  expect(await field(p).evaluate(e => e === document.activeElement)).toBe(true);
  await p.keyboard.press('Escape');
  await box(p).waitFor({ state: 'detached' });
  await p.keyboard.type('ge.c');
  expect(await p.locator('#filter').inputValue()).toBe('image.c');
  // the same keys close it, and so does a press beside it
  await p.keyboard.press('Control+k');
  await box(p).waitFor();
  await p.keyboard.press('Control+k');
  await box(p).waitFor({ state: 'detached' });
  await p.getByRole('button', { name: 'Search' }).click();
  await p.mouse.click(5, 300);
  await box(p).waitFor({ state: 'detached' });
});

test('the + of a tile opens what is found in that tile', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.prose a[href*="image.c"]').first().click();
  await p.locator(SOURCE + ' h1', { hasText: 'image.c' }).waitFor(); // beside the lab
  const tabs = p.locator('.dstrip').filter({ hasText: 'image.c' });
  const before = await tabs.locator('.dtab').count();
  await tabs.locator('.tabact').click();
  await p.keyboard.type('how to work');
  await p.keyboard.press('Enter');
  await box(p).waitFor({ state: 'detached' });
  await expect.poll(() => tabs.locator('.dtab').count()).toBe(before + 1);
  expect(await tabs.locator('.dtab.on').innerText()).toMatch(
    /How to work|README/,
  );
  expect(await p.locator('.dstrip').count()).toBe(2);
});

test('nothing, signs of a pattern, and a text that is written now', async () => {
  const p = await w.open('/');
  await start(p, '(.*[zebra');
  await box(p).getByText('Nothing has all these words.').waitFor();
  writeFileSync(join(w.repo, 'reports/09-zebra.md'), '# A (.*[zebra\n');
  await found(p).first().waitFor({ timeout: 15_000 });
  expect(await chosen(p).locator('mark').allInnerTexts()).toEqual([
    '(.*[zebra',
  ]);
});

test('a card beside it, and the menu of a link', async () => {
  const p = await w.open('/');
  await ask(p, 'initial boot');
  await found(p).first().hover();
  const card = p.locator('#card');
  await card.waitFor();
  const [a, b] = await Promise.all([box(p).boundingBox(), card.boundingBox()]);
  expect(b!.x).toBeGreaterThanOrEqual(a!.x + a!.width);
  expect(b!.x + b!.width).toBeLessThanOrEqual(1440);
  await found(p).first().click({ button: 'right' });
  await p.getByRole('button', { name: 'Copy the link' }).waitFor();
});
