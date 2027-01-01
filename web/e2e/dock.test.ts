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

test('each strip of tabs is above its view', async () => {
  const p = await two(),
    lefts = (s: string) =>
      p
        .locator(s)
        .evaluateAll(all =>
          all.map(e => Math.round(e.getBoundingClientRect().x)).sort(),
        );
  expect(await lefts('.dstrip')).toEqual(await lefts('.view:not(.off)'));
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

test('the menu of a tab closes the others, or those on one side', async () => {
  const p = await two(),
    read = p.locator('.dstrip').first(),
    tabs = async () =>
      (await read.locator('.dtab .lbl').allInnerTexts()).map(s => s.trim()),
    menu = p.locator('.menu'),
    choose = async (name: string, what: string) => {
      await tab(p, name).locator('.lbl').click({ button: 'right' });
      await menu.getByRole('button', { name: what, exact: true }).click();
      await menu.waitFor({ state: 'detached' });
    },
    fill = async (...names: string[]) => {
      for (const name of names) {
        await p.locator('header').getByRole('link', { name }).click();
        await tab(p, name).waitFor();
      }
    };
  await fill('Tickets', 'Diary', 'Commits', 'Comments');
  expect((await tabs()).slice(1)).toEqual([
    'Tickets',
    'Diary',
    'Commits',
    'Comments',
  ]);
  await tab(p, 'Diary').locator('.lbl').click({ button: 'right' });
  expect(await menu.getByRole('button').allInnerTexts()).toEqual([
    'Close',
    'Close all others',
    'Close left',
    'Close right',
  ]);
  await w.picture(p, 'tab-menu');
  await p.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached' });

  await choose('Diary', 'Close right'); // the one in use was there
  expect((await tabs()).slice(1)).toEqual(['Tickets', 'Diary']);
  expect(await p.title()).toBe('Diary · Sample');
  await choose('Diary', 'Close left');
  expect(await tabs()).toEqual(['Diary']);
  // nothing else can be closed here, and the source in the other tile stays
  await tab(p, 'Diary').locator('.lbl').click({ button: 'right' });
  expect(await menu.getByRole('button').allInnerTexts()).toEqual(['Close']);
  await p.keyboard.press('Escape');
  expect(await tab(p, 'image.c').count()).toBe(1);

  await fill('Tickets', 'Commits');
  await choose('Diary', 'Close all others');
  expect(await tabs()).toEqual(['Diary']);
  expect(await tab(p, 'image.c').count()).toBe(1);
  // with the keyboard: the menu is below the tab, and gives the focus back
  await fill('Tickets');
  await tab(p, 'Tickets').locator('.lbl').focus();
  await p.keyboard.press('ContextMenu');
  await menu.waitFor();
  await p.keyboard.press('Escape');
  await p.keyboard.press('ContextMenu');
  await menu.waitFor();
  await p.keyboard.press('ArrowDown');
  await p.keyboard.press('Enter');
  await expect.poll(tabs).toEqual(['Tickets']);
  // and the keyboard is on a tab again, whether that one is still there or not
  const at = () =>
    p.evaluate(() => document.activeElement?.closest('.dtab')?.textContent);
  expect(await at()).toContain('Tickets');
  await fill('Diary', 'Commits');
  await tab(p, 'Diary').locator('.lbl').focus();
  await p.keyboard.press('ContextMenu');
  await menu.waitFor();
  await p.keyboard.press('Enter'); // Close
  await expect.poll(tabs).toEqual(['Tickets', 'Commits']);
  expect(await at()).toContain('Commits');
  await p.keyboard.press('Delete');
  await expect.poll(tabs).toEqual(['Tickets']);
  expect(await at()).toContain('Tickets');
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

test('both columns get another width, and keep it', async () => {
  const p = await w.open('/lab/01-initial-boot'),
    line = (name: string) => p.getByRole('separator', { name }),
    files = line('Width of the list of files'),
    side = line('Width of the list beside the text').first(),
    width = async (what: string) =>
      Math.round((await p.locator(what).first().boundingBox())!.width),
    pull = async (it: typeof files, by: number) => {
      const b = (await it.boundingBox())!;
      await p.mouse.move(b.x, 400);
      await p.mouse.down();
      await p.mouse.move(b.x + by, 400, { steps: 4 });
      await p.mouse.up();
    };
  await p.locator('.view.doc .side').first().waitFor();
  expect([await width('#files'), await width('.side')]).toEqual([244, 208]);
  await pull(files, 100);
  await pull(side, -60);
  expect([await width('#files'), await width('.side')]).toEqual([344, 268]);
  await p.reload();
  await p.locator('.view.doc .side').first().waitFor();
  expect([await width('#files'), await width('.side')]).toEqual([344, 268]);
  await w.picture(p, 'columns');
  // the keyboard moves the lines, too, and a double click brings them back
  await files.focus();
  await p.keyboard.press('ArrowLeft');
  await side.focus();
  await p.keyboard.press('ArrowLeft');
  expect([await width('#files'), await width('.side')]).toEqual([328, 284]);
  // the text keeps its room
  await pull(side, -900);
  expect(await width('.view.doc .vscroll')).toBeGreaterThanOrEqual(448);
  await side.dblclick();
  expect(await width('.side')).toBe(208);
  // as far as the edge: the list is shut, and comes back as wide as before
  await pull(files, -300);
  expect(await p.locator('#files, .cols > .edge').count()).toBe(0);
  expect(await p.locator('body').getAttribute('class')).not.toContain(
    'resizing',
  );
  await p.getByRole('button', { name: 'Files' }).click();
  expect(await width('#files')).toBe(328);
  await files.dblclick();
  expect(await width('#files')).toBe(244);
});

test('the key / opens the list and leads to its field', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.getByRole('button', { name: 'Files' }).click();
  expect(await p.locator('#files').count()).toBe(0);
  await p.keyboard.type('/main');
  expect(await p.locator('#filter').inputValue()).toBe('main');
});

test('the + of a tile and the menu of a link open beside', async () => {
  const p = await w.open('/lab/01-initial-boot');
  await p.locator('.tabact').click();
  await p.keyboard.type('main.c');
  await p.getByRole('option', { name: 'main.c' }).first().click();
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
