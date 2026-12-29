// The way of a reader: a lab, its source, a name, the list of files, folding.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { SHOWN, SOURCE, useWindow } from './window.ts';

const w = useWindow();

test('a lab opens with its source beside it', async () => {
  const p = await w.open('/');
  await p.locator('.labs a').first().click();
  await p
    .locator(SOURCE + ' .ln')
    .first()
    .waitFor();
  const [l, r] = await Promise.all(
    ['.view.doc', SOURCE].map(s => p.locator(s).first().boundingBox()),
  );
  expect(l!.x + l!.width).toBeLessThanOrEqual(r!.x + 1);
  expect(p.url()).toMatch(/\/lab\/01-initial-boot$/);
  expect(await p.title()).toBe('Lab 1 · Sample');
  await p.locator('mermaid-picture[data-drawn="yes"] svg').waitFor();
  await w.picture(p, 'lab');

  // a file and line in the text leads to that place, beside the lab
  await p.locator('.prose a[href*="image.c"]').first().click();
  await p.locator(SOURCE + ' h1', { hasText: 'image.c' }).waitFor();
  expect(await p.locator('.view.doc:not(.off)').count()).toBe(1);
  await p.locator(SOURCE + ' .ln.flash[data-n="8"]').waitFor();
});

test('a name has a card and a page', async () => {
  const p = await w.open('/src/boot/image.c');
  await p.locator('.nm.def[data-id$="/map"]').first().click();
  const card = p.locator('#card');
  await card.waitFor();
  expect(await card.innerText()).toMatch(/map_image[^]*Lab 1/);
  await w.picture(p, 'card');
  await card.locator('a', { hasText: 'map_image' }).click();
  await card.waitFor({ state: 'detached' });
  await p.goto(w.url('/name/boot/image.c/map'));
  await p.locator('.name .uses tr').first().waitFor();
  expect(await p.locator('.name .uses').innerText()).toContain('n += map(');
  await w.picture(p, 'name');
});

test('a card appears under a resting pointer, and goes away', async () => {
  const p = await w.open('/lab/01-initial-boot'),
    cr3 = p.locator('.prose .reg[data-reg="CR3"]').first();
  await cr3.hover();
  await p.locator('#card a', { hasText: 'Sample manual, page' }).waitFor();
  expect(await cr3.getAttribute('href')).toMatch(/#page=3219$/);
  await p.mouse.move(5, 5);
  await p.locator('#card').waitFor({ state: 'detached' });
});

test('the list of files: sections open and stay as they were left', async () => {
  const p = await w.open('/lab/02-physical-memory'),
    part = (n: string) => p.locator(`#tree [data-part="${n}"]`),
    fold = (n: string) => part(n).locator('summary').first().click();
  await part('Labs').locator('a').nth(1).waitFor();
  expect(await part('Labs').locator('a').allInnerTexts()).toEqual([
    '1 initial boot',
    '2 physical memory',
  ]);
  expect(await part('Labs').locator('[aria-current]').count()).toBe(1);
  expect(await part('Reports').locator('a').count()).toBe(0);
  await fold('Reports');
  await part('Reports').locator('a').first().waitFor();
  await fold('Labs');
  await part('Labs').locator('a').first().waitFor({ state: 'detached' });
  await p.reload();
  await part('Reports').locator('a').first().waitFor();
  await part('Labs').locator('a').first().waitFor(); // it has the file in view
  await fold('Source');
  expect(await part('Source').locator('summary').nth(1).innerText()).toBe(
    'boot',
  );
});

test('a text for two facets', async () => {
  const p = await w.open('/lab/01-initial-boot'),
    x86 = p.locator('.callout.facet-0'),
    arm = p.locator('.callout.facet-1'),
    show = (n: string) =>
      p.locator('.bar .switch button', { hasText: n }).click(),
    counts = async () => [await x86.count(), await arm.count()];
  await x86.waitFor();
  expect(await counts()).toEqual([1, 1]);
  await show('x86');
  expect(await counts()).toEqual([1, 0]);
  expect(await p.locator('[data-part="Labs on Arm"]').count()).toBe(0);
  await show('Arm');
  expect(await counts()).toEqual([0, 1]);
  await p.reload();
  await arm.waitFor();
  expect(await counts()).toEqual([0, 1]);
  await show('Both');
  // the part is one piece, and can be folded
  expect(await x86.locator('.blk').count()).toBe(2);
  await x86.locator('summary').click();
  expect(await x86.locator('.blk').first().isVisible()).toBe(false);
});

test('sections fold up to the next heading of their level', async () => {
  const p = await w.open('/lab/01-initial-boot'),
    head = (t: string) => p.locator('.blk h2', { hasText: t }),
    inner = p.locator('.blk h3:visible');
  await head('Background').waitFor();
  expect(await inner.count()).toBe(3);
  await head('Background').locator('.fold').click();
  expect(await inner.count()).toBe(1);
  expect(await head('Implementation').isVisible()).toBe(true);
  await p.evaluate(() => (location.hash = 'tlb')); // a link into it opens it
  await p.locator('.blk h3', { hasText: 'TLB' }).waitFor();
  expect(await inner.count()).toBe(3);
});

test('a name is found with the keyboard', async () => {
  const p = await w.open('/');
  await p.locator('.labs').waitFor();
  const now = await p.evaluate(() => {
    const o = { key: '/', bubbles: true, cancelable: true };
    document.body.dispatchEvent(new KeyboardEvent('keydown', o));
    return document.activeElement?.id; // or the next letters would be lost
  });
  expect(now).toBe('filter');
  await p.keyboard.type('kernel_main');
  await p.locator('#tree a.fn', { hasText: 'kernel_main' }).waitFor();
  await p.keyboard.press('Enter');
  await p.locator(SOURCE + ' h1', { hasText: 'main.c' }).waitFor();
  expect(await p.locator('.ln.flash').getAttribute('data-n')).toBe('3');
});

test('a file as of an earlier lab, and what changed since', async () => {
  const p = await w.open('/src/boot/image.c?at=lab-01'),
    version = p.locator(SHOWN + ' .head select');
  await version.waitFor();
  expect(await version.inputValue()).toBe('lab-01');
  expect(await p.locator('.dtab.on').innerText()).toContain('lab 1');
  await version.selectOption('');
  await p.waitForURL(w.url('/src/boot/image.c'));
  await p.goto(w.url('/src/nucleus/main.c'));
  await p
    .locator(SOURCE + ' .ln')
    .first()
    .waitFor();
  const changed = p.locator('#tree [data-part="Changed"]');
  await changed.locator('summary').click();
  await changed.locator('select').selectOption('lab-01');
  await p
    .locator(SOURCE + ' .ln.new')
    .first()
    .waitFor();
  expect(
    await changed.locator('a', { hasText: 'main.c' }).innerText(),
  ).toContain('+');
});

test('better links arrive while the page is open', async () => {
  const p = await w.open('/src/farm/main.moo');
  await p.locator(SOURCE + ' .ln', { hasText: 'say add 1 2' }).waitFor();
  expect(await p.locator('.nm').count()).toBe(0); // the source is still running
  writeFileSync(join(w.repo, '.git/moo-may-go'), '');
  await p.locator('.nm', { hasText: 'add' }).click();
  await p.locator('#card', { hasText: 'sum.moo' }).waitFor();
});
