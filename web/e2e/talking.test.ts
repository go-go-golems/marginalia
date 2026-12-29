// Comments on lines and paragraphs, answers, notes, drafts and the tracker.
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const w = useWindow();

test('a comment on three lines, its answer, and what becomes of it', async () => {
  const p = await w.open('/src/boot/image.h'),
    no = (n: number) => p.locator(`.ln[data-n="${n}"] .no`),
    box = p.locator('.write textarea'),
    threads = () => p.locator('.thread');
  await no(4).hover();
  await p.mouse.down();
  await no(6).hover();
  await p.mouse.up();
  expect(await p.locator('.ln.sel').count()).toBe(3);
  await p.keyboard.type('Why is `map()` here?');
  await p.reload(); // what is written survives
  await box.waitFor();
  expect(await box.inputValue()).toBe('Why is `map()` here?');
  await p.locator('.write .primary').click();
  await p.locator('.thread.waiting').waitFor();
  expect(await p.locator('.ln.has').count()).toBe(3);
  const [t] = await w.get('/api/threads');
  expect([t.line, t.end]).toEqual([4, 6]);

  // the tracker
  const doing = p.locator('#doing');
  await doing.locator('.asked', { hasText: 'Why is' }).waitFor();
  w.cli(['doing', 'one', 'two']);
  await doing.locator('.now', { hasText: 'one' }).waitFor();
  expect(await doing.locator('p').count()).toBe(3);
  await p.locator('#doing.small').waitFor();
  await expect
    .poll(async () => (await doing.boundingBox())!.width)
    .toBeLessThan(40);
  await doing.hover();
  expect(await doing.locator('.now').isVisible()).toBe(true);
  await p.mouse.move(300, 300);
  w.cli(['doing']);
  await doing.locator('.now').waitFor({ state: 'detached' });

  // it can be changed until somebody has answered
  await p.locator('.edit').click();
  await box.fill('Why is `map()` here, and not there?');
  await p.locator('.write .primary').click();
  await p.locator('.msg', { hasText: 'and not there?' }).waitFor();
  expect(await p.locator('.msg').count()).toBe(1);

  // an answer appears by itself
  w.cli(['comments', 'reply', String(t.id)], 'So that the loader can use it.');
  await p.getByText('So that the loader can use it.').waitFor();
  expect(await p.locator('.thread.waiting').count()).toBe(0);
  expect(await p.locator('.msg a.nm, .msg a[data-id]').count()).toBeGreaterThan(
    0,
  );
  await w.picture(p, 'answer');

  // folded, and still folded after a reload
  await threads().locator('summary').click();
  await p.locator('.thread:not([open])').waitFor();
  expect(await p.locator('.msg').first().isVisible()).toBe(false);
  await p.reload();
  await p.locator('.thread:not([open])').waitFor();
  await threads().locator('summary').click();
  await p.locator('.thread .btn', { hasText: 'Resolve' }).click();
  await p.locator('.thread.done:not([open])').waitFor();
  expect(await p.locator('.ln.has').count()).toBe(0);
});

test('a note is for oneself, and not a comment', async () => {
  const p = await w.open('/doc/docs/README.md');
  await p.locator('.blk.p').nth(1).click({ button: 'right' });
  await p.locator('.menu button', { hasText: 'Note to myself' }).click();
  await p.keyboard.type('Read this again');
  await p.keyboard.press('Control+Enter');
  await p.locator('.thread.mine').waitFor();
  await p.goto(w.url('/notes'));
  await p.locator('.msg').getByText('Read this again').waitFor();
  await p.goto(w.url('/comments'));
  await p.locator('.page h1', { hasText: 'Comments' }).waitFor();
  expect(await p.getByText('Read this again').count()).toBe(0);
});

test('a comment on some words, with the right button', async () => {
  const p = await w.open('/lab/02-physical-memory'),
    word = p.locator('.blk.p', { hasText: 'Two owners' });
  await word.waitFor();
  await word.evaluate(e => {
    const text = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
    let n = text.nextNode() as Text;
    while (!n.data.includes('Two owners')) n = text.nextNode() as Text;
    getSelection()!.setBaseAndExtent(n, 4, n, 10);
  });
  await word.click({ button: 'right', position: { x: 60, y: 14 } });
  await p.locator('.menu button').first().click();
  await p.keyboard.type('Which ones?');
  await p.locator('.write .primary').click();
  const was = p.locator('.thread:not(.fresh) .was');
  await was.waitFor();
  expect(await was.innerText()).toMatch(/owners/);
  // a second one, written on the page of comments, is about nothing
  await p.goto(w.url('/comments'));
  await p.locator('button', { hasText: 'Ask a general question' }).click();
  await p.keyboard.type('And in general?');
  await p.keyboard.press('Control+Enter');
  await p.locator('.msg', { hasText: 'And in general?' }).waitFor();
});
