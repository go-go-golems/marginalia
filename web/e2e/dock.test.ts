// Tabs and tiles: by the pointer, by the keyboard, and after a reload.
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { SHOWN, SOURCE, useWindow } from './window.ts';

const w = useWindow();
const tab = (p: Page, name: string) =>
  p.locator('.dtab', {
    has: p.locator('.lbl', { hasText: new RegExp('^' + name) }),
  });
async function two() {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.prose a[href*="image.c"]').first().click();
  await p
    .locator(SOURCE + ' .ln')
    .first()
    .waitFor();
  return p;
}
async function drag(p: Page, from: string, x: number, y: number) {
  await tab(p, from).locator('.lbl').hover();
  await p.mouse.down();
  await p.mouse.move(x, y, { steps: 6 });
  await p.locator('.drop-hint').waitFor();
}

test('a covered view keeps its place, and so does one that moves', async () => {
  const p = await two(),
    box = p.locator('.view.doc .vscroll'),
    // the paragraph at the top. In a tile of another width it is at another height
    first = () =>
      box.evaluate(e => {
        const top = e.getBoundingClientRect().top + 8;
        return [...e.querySelectorAll<HTMLElement>('.blk')].find(
          b => b.getBoundingClientRect().bottom > top,
        )!.dataset.a;
      });
  await box.evaluate(e => (e.scrollTop = 300));
  const before = await first();
  // the source onto the text: both are tabs of one tile
  const at = (await p.locator('.view.doc').boundingBox())!;
  await drag(p, 'image.c', at.x + at.width / 2, at.y + at.height / 2);
  expect(await p.locator('.drop-hint').innerText()).toBe('add as a tab');
  await p.mouse.up();
  expect(await p.locator('.dstrip').count()).toBe(1);
  expect(await p.locator(SHOWN).count()).toBe(1);
  await tab(p, 'Lab 1').locator('.lbl').click();
  expect(await first()).toBe(before);
  // and to the left edge: a tile of its own again
  await drag(p, 'image.c', at.x + 30, at.y + at.height / 2);
  expect(await p.locator('.drop-hint').innerText()).toBe('split left');
  await p.mouse.up();
  expect(await p.locator('.dstrip').count()).toBe(2);
  expect(await first()).toBe(before);
  const [doc, file] = await Promise.all(
    ['.view.doc', '.view.file'].map(s => p.locator(s).boundingBox()),
  );
  expect(file!.x).toBeLessThan(doc!.x);
  await p.reload();
  await p
    .locator(SOURCE + ' .ln')
    .first()
    .waitFor();
  expect(await p.locator('.dstrip').count()).toBe(2);
});

test('Escape ends a drag without a change', async () => {
  const p = await two();
  await drag(p, 'image.c', 500, 400);
  await p.keyboard.press('Escape');
  expect(await p.locator('.drop-hint, .drag-ghost').count()).toBe(0);
  await p.mouse.up();
  expect(await p.locator('.dstrip').count()).toBe(2);
});

test('the keyboard moves, resizes and closes', async () => {
  const p = await two(),
    width = async () => (await p.locator('.view.doc').boundingBox())!.width,
    before = await width();
  await p.locator('.dgutter').focus();
  await p.keyboard.press('ArrowRight');
  expect(await width()).toBeGreaterThan(before + 10);
  await tab(p, 'image.c').locator('.lbl').focus();
  await p.keyboard.press('Shift+ArrowLeft'); // to the tile at the left
  expect(await p.locator('.dstrip').count()).toBe(1);
  await p.keyboard.press('Delete');
  await tab(p, 'image.c').waitFor({ state: 'detached' });
  expect(await p.title()).toBe('Lab 1 · Sample');
});

test('the gutter follows the pointer', async () => {
  const p = await two(),
    g = (await p.locator('.dgutter').boundingBox())!;
  await p.mouse.move(g.x + g.width / 2, 400);
  await p.mouse.down();
  await p.mouse.move(g.x + 150, 400, { steps: 4 });
  await p.mouse.up();
  const now = (await p.locator('.dgutter').boundingBox())!;
  expect(Math.abs(now.x + now.width / 2 - g.x - 150)).toBeLessThan(4);
});

test('the + of a tile and the menu of a link open beside', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.tabact').click();
  await p.keyboard.type('main.c');
  await p.locator('.menu button', { hasText: 'main.c' }).first().click();
  await p.locator(SOURCE + ' h1', { hasText: 'main.c' }).waitFor();
  expect(await p.locator('.dstrip').count()).toBe(1);
  await tab(p, 'Lab 1').locator('.lbl').click();
  await p
    .locator('.prose a[href*="image.c"]')
    .first()
    .click({ button: 'right' });
  await p.locator('.menu button', { hasText: 'Open below' }).click();
  await p.locator(SOURCE + ' h1', { hasText: 'image.c' }).waitFor();
  const [doc, file] = await Promise.all(
    ['.view.doc', SOURCE].map(s => p.locator(s).boundingBox()),
  );
  expect(file!.y).toBeGreaterThan(doc!.y + 100);
});

test('back and forward follow what was opened', async () => {
  const p = await w.open('/tickets');
  await p.locator('.view.plain .row').first().click();
  await p.waitForURL(w.url('/ticket/SAMPLE-ONE'));
  await p.goBack();
  await p.waitForURL(w.url('/tickets'));
  expect(await p.title()).toBe('Tickets · Sample');
  await p.goForward();
  await p.locator('.view.ticket:not(.off) h1').waitFor();
});
