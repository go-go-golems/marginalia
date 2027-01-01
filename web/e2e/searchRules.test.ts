// What a script adds to the window of Ctrl-K.
import { expect, test } from 'vitest';
import { SHOWN, SOURCE, useWindow } from './window.ts';

const w = useWindow({
  script: `const { site, texts } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md"))
  .search("Shortcuts", f => f
    .entry("Run all tests", { copy: "make test", words: "verify" })
    .entry("Read the first lab", { to: "/doc/labs/01-initial-boot.md", beside: "/src/boot/image.c" })
    .start())
  .search("Number", f => f.answer((typed, c) => /^\\d$/.test(typed) &&
    c.get(texts("Labs")).find(x => x.path.includes("0" + typed + "-"))))
  .search("text", f => f.rank(t => t.rnk));`,
});

test('its lines open, copy, and answer', async () => {
  const p = await w.open('/commits', {
      permissions: ['clipboard-read', 'clipboard-write'],
    }),
    box = p.getByRole('dialog', { name: 'Search' }),
    first = box.getByRole('option').first(),
    start = async (words: string) => {
      await p.locator('#filter').waitFor();
      await p.keyboard.press('Control+k');
      await p.keyboard.type(words);
      await first.waitFor();
    };
  await start('');
  expect(await first.innerText()).toMatch(/Run all tests[^]*Shortcuts/);
  // a mistake in a rule stands there, and what it is about is found all the same
  await box.getByText('a text has no "rnk"').waitFor();
  await p.keyboard.type('boot');
  await expect.poll(() => box.innerText()).toContain('Initial boot');
  await w.picture(p, 'search-mistake');

  await p.keyboard.press('Control+a');
  await p.keyboard.type('verify');
  await p.keyboard.press('Enter');
  await box.waitFor({ state: 'detached' });
  await expect
    .poll(() => p.evaluate(() => navigator.clipboard.readText()))
    .toBe('make test');

  await start('read the first');
  await p.keyboard.press('Enter');
  await p.locator(SOURCE + ' h1', { hasText: 'image.c' }).waitFor();
  await p.locator(SHOWN + ' .prose h1', { hasText: 'boot' }).waitFor();

  await start('2');
  await expect.poll(() => first.innerText()).toContain('Number');
  await p.keyboard.press('Enter');
  await p.waitForURL(/02-/);
});
