// What a technical book in HTML needs: parts for one processor, formulas, previews of
// figures and sections, and comments on single lines of code.
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const w = useWindow();

test('parts for one processor', async () => {
  const p = await w.open('/doc/book/ch3.html'),
    x86 = p.locator('.callout.facet-0', { hasText: 'in rax' }),
    arm = p.locator('.callout.facet-1', { hasText: 'in x0' }),
    choose = (n: string) =>
      p.locator('.bar .switch button', { hasText: n }).click();
  await p.locator('.blk', { hasText: 'It is a number.' }).waitFor();
  expect(await p.locator('.callout').count()).toBe(2);
  await choose('Arm');
  await arm.waitFor();
  expect(await x86.count()).toBe(0);
  await choose('x86');
  await x86.waitFor();
  expect(await arm.count()).toBe(0);
});

test('formulas', async () => {
  const p = await w.open('/doc/book/ch3.html', { colorScheme: 'dark' }),
    power = p.locator('math', { has: p.locator('msup') }),
    grammar = p.locator('.blk', { has: p.locator('math[display=block]') }),
    box = async (s: string) => (await grammar.locator(s).boundingBox())!;
  await power.waitFor();
  // the browser knows MathML: the 64 is smaller, and above the line
  const [two, high] = await power
    .locator('mn')
    .evaluateAll(all => all.map(x => x.getBoundingClientRect().toJSON()));
  expect(high.height).toBeLessThan(two.height);
  expect(high.bottom).toBeLessThan(two.bottom);

  // columns as in the file, and the gray of the page
  const e = await box('mtr:nth-child(1) mtd:nth-child(1) mi'),
    program = await box('mtr:nth-child(2) mtd:nth-child(1) mi');
  expect(Math.abs(e.x - program.x)).toBeLessThan(3);
  const colour = (s: string) =>
    grammar.locator(s).evaluate(x => getComputedStyle(x).color);
  expect(await colour('[data-quiet]')).toBe('rgb(143, 156, 152)');

  // only code can be a name, and a formula stays in its place
  expect(await grammar.locator('a').allInnerTexts()).toEqual(['map_image']);
  const far = p.locator('mi', { hasText: 'far away' });
  expect(
    await far.evaluate(x => {
      const r = x.getBoundingClientRect();
      return document.elementsFromPoint(r.x + 2, r.y + 2).includes(x);
    }),
  ).toBe(false);
  await w.picture(p, 'formulas');
});

test('the card of a figure shows the figure', async () => {
  const p = await w.open('/doc/book/ch10.html'),
    card = p.locator('#card');
  await p.locator('a', { hasText: 'figure 3.1' }).hover();
  await card.locator('figcaption', { hasText: 'Figure 3.1.' }).waitFor();
  expect(await card.locator('pre').innerText()).toMatch(
    /^long start\(void\) \{[^]*return sum;\n\}$/,
  );
  expect(await card.locator('pre .k').first().innerText()).toBe('return');
  // a name in it leads to the source, and below is where it stands
  await card.locator('figcaption a', { hasText: 'map_image' }).waitFor();
  expect(await card.locator('.facts').innerText()).toMatch(/In\s+Registers/);
  await w.picture(p, 'figure');
  await p.locator('a', { hasText: 'figure 3.1' }).click();
  await p.locator('.blk.flash[data-ids="f3-1"]').waitFor();
});

test('the card of a section has the parts for this reader', async () => {
  const p = await w.open('/doc/book/ch3.html'),
    card = p.locator('#card'),
    link = p.locator('a', { hasText: 'the result' }),
    look = async () => {
      await p.mouse.move(0, 0);
      await link.hover();
      await card.locator('.facts').waitFor();
      return (await card.locator('.prose').first().innerText()).split(/\n+/);
    };
  await link.scrollIntoViewIfNeeded(); // a card goes away when the page scrolls
  await p.waitForTimeout(100);
  expect(await look()).toEqual([
    'Where the result is',
    'On x86 it is in rax.',
    'On Arm it is in x0.',
    'It is a number.',
  ]);
  await p.locator('.bar .switch button', { hasText: 'Arm' }).click();
  expect(await look()).toEqual([
    'Where the result is',
    'On Arm it is in x0.',
    'It is a number.',
  ]);
});

test('a term stands above what it means', async () => {
  const p = await w.open('/doc/book/ch3.html'),
    term = (await p.locator('.prose dt').boundingBox())!,
    words = p.locator('.prose dd'),
    box = (await words.boundingBox())!,
    line = (await words.locator('em').boundingBox())!;
  expect(box.y).toBeGreaterThanOrEqual(term.y + term.height);
  expect(box.height).toBeLessThan(2 * line.height); // one line, not torn apart
  // the font would write a sign for "times" into "2 x86"
  expect(
    await p.evaluate(
      () => getComputedStyle(document.body).fontVariantLigatures,
    ),
  ).toBe('no-contextual');
});
