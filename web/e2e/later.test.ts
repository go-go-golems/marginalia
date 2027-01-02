// Several comments are written, put aside, and sent together.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { choose, marks, select } from './select.ts';
import { useWindow } from './window.ts';

const text = '# A text\n\nThe reader and the writer.\n\nA second paragraph.\n',
  code = 'one\ntwo\nthree\nfour\n',
  w = useWindow({
    files: {
      'repo/docs/text.md': text,
      'repo/docs/changed.md': text,
      'repo/boot/list.txt': code,
      'repo/boot/moves.txt': code,
    },
  });
const number = (p: Page, n: number) =>
    p.locator(`.ln[data-n="${n}"] .no`).click(),
  bar = (p: Page) => p.locator('.bar .unsent'),
  aside = (p: Page, words: string) =>
    p.locator('.thread.later', { hasText: words }),
  LATER = 'Control+Shift+Enter';
interface Said {
  id: string;
  path: string;
  line: number;
  messages: { id: number; text: string }[];
}
const said = async (path: string) =>
  ((await w.get('/api/threads')) as Said[]).filter(t => t.path === path);

test('three comments wake the LLM once, with all three', async () => {
  const waiting = w.start(['comments', 'wait']),
    p = await w.open('/doc/docs/text.md');
  await p.locator('#watch', { hasText: 'LLM reads comments' }).waitFor();
  await select(p.locator('.blk.p').first(), 'the writer');
  await choose(p, 'Comment on');
  await p.keyboard.type('Who is this?');
  await p.locator('.write button', { hasText: 'Later' }).click();
  await aside(p, 'Who is this?').waitFor();
  await p.mouse.move(5, 5);
  await expect.poll(() => marks(p)).toEqual(['said: reader and [the writer]']);
  expect(await bar(p).innerText()).toMatch(/1 not sent\s*Send$/);

  // two in one file: the second does not take the place of the first
  await p.goto(w.url('/src/boot/list.txt'));
  await number(p, 2);
  await p.keyboard.type('Why two?');
  await p.keyboard.press(LATER);
  await aside(p, 'Why two?').waitFor();
  await number(p, 4);
  await p.keyboard.type('And four?');
  await p.keyboard.press(LATER);
  await aside(p, 'And four?').waitFor();
  expect(await p.locator('.view.file .thread.later').count()).toBe(2);
  await p.reload();
  await aside(p, 'Why two?').waitFor();
  await w.picture(p, 'later');
  expect(await bar(p).innerText()).toMatch(/3 not sent\s*Send all$/);
  expect(await w.get('/api/threads')).toEqual([]);

  // all of them in one list, in the order in which they were written
  await bar(p).locator('a').click();
  const list = p.locator('.page .thread.later');
  await list.first().waitFor();
  expect(await list.locator('.where').allInnerTexts()).toEqual([
    'text.md:3',
    'list.txt:2',
    'list.txt:4',
  ]);
  await w.picture(p, 'later-list');
  // one is changed there
  await list.nth(1).locator('button', { hasText: 'Edit' }).click();
  await p.locator('.page .write textarea').waitFor();
  await p.keyboard.press('End');
  await p.keyboard.type(' Really.');
  expect(await bar(p).innerText()).toMatch(/^2 not sent/);
  await p.keyboard.press(LATER);
  await expect.poll(() => bar(p).innerText()).toMatch(/^3 not sent/);
  await list.nth(1).locator('.where').click();
  await p.locator('.view.file .ln[data-n="2"]').waitFor();

  await bar(p).locator('button').click();
  const printed = await waiting;
  for (const words of ['Who is this?', 'Why two? Really.', 'And four?'])
    expect(printed).toContain(words);
  await bar(p).waitFor({ state: 'detached' });
  await p.locator('.toast', { hasText: '3 comments are sent.' }).waitFor();
  await p.locator('.view.file .thread.waiting').nth(1).waitFor();
  expect(await p.locator('.thread.fresh').count()).toBe(0);
  expect((await said('boot/list.txt')).map(t => t.line).sort()).toEqual([2, 4]);
});

test('an answer and a changed comment, together', async () => {
  const p = await w.open('/comments');
  const ask = async (words: string) => {
    await p.locator('button', { hasText: 'Ask a general question' }).click();
    await p.keyboard.type(words);
  };
  await ask('The first one');
  await p.keyboard.press('Control+Enter');
  const first = p.locator('details.thread', { hasText: 'The first one' });
  await first.locator('button', { hasText: 'Reply' }).click();
  await p.keyboard.type('More about it');
  await p.keyboard.press(LATER);
  await first.locator('.aside', { hasText: 'More about it' }).waitFor();
  // Reply again goes on with the same
  await first.locator('button', { hasText: 'Reply' }).click();
  const box = first.locator('.write textarea');
  expect(await box.inputValue()).toBe('More about it');
  await box.press(LATER);
  await ask('A general one');
  await p.keyboard.press(LATER);
  expect(await p.locator('.page .thread.later .where').allInnerTexts()).toEqual(
    ['Answers “The first one”'],
  );

  // thrown away, and brought back
  await aside(p, 'A general one')
    .locator('button', { hasText: 'Discard' })
    .click();
  await expect.poll(() => bar(p).innerText()).toMatch(/^1 not sent/);
  await p.locator('.toast button', { hasText: 'Undo' }).click();
  await expect.poll(() => bar(p).innerText()).toMatch(/^2 not sent/);
  await bar(p).locator('button').click();
  await first.locator('.msg', { hasText: 'More about it' }).waitFor();
  await p.locator('details.thread', { hasText: 'A general one' }).waitFor();

  await first.locator('.edit').first().click();
  await first.locator('.write textarea').fill('The first one, better');
  await p.keyboard.press(LATER);
  await first.locator('.aside').waitFor();
  await bar(p).locator('button').click();
  await p
    .locator('details.thread .msg', { hasText: 'The first one, better' })
    .waitFor();
});

test('a line that has moved is found, and one that has changed comes back', async () => {
  const p = await w.open('/src/boot/moves.txt');
  await number(p, 3);
  await p.keyboard.type('On three');
  await p.keyboard.press(LATER);
  await p.goto(w.url('/doc/docs/changed.md'));
  await p.locator('.blk.p').nth(1).hover();
  await p.locator('.blk.p').nth(1).locator('.add').click();
  await p.keyboard.type('On the second');
  await p.keyboard.press(LATER);
  await aside(p, 'On the second').waitFor();
  await p.goto(w.url('/comments')); // both texts are closed
  writeFileSync(join(w.repo, 'boot/moves.txt'), 'zero\nhalf\n' + code);
  writeFileSync(
    join(w.repo, 'docs/changed.md'),
    text.replace('A second', 'Another'),
  );

  await bar(p).locator('button').click();
  await p
    .locator('.toast', { hasText: 'Nothing was sent, because one of them' })
    .waitFor();
  w.complaints.splice(0); // the browser complains about the code 409
  const open = p.locator('.page .write');
  expect(await open.locator('textarea').inputValue()).toBe('On the second');
  expect(await open.locator('[role=alert]').innerText()).toContain(
    'These lines changed',
  );
  expect(await said('boot/moves.txt')).toEqual([]);
  expect(await bar(p).innerText()).toMatch(/^1 not sent/);

  // in the text one sees what is there now, and that is what it is on then
  await p.locator('.page .where', { hasText: 'changed.md:5' }).click();
  const there = p.locator('.view.doc .write');
  await there.locator('button', { hasText: 'Later' }).click();
  await expect.poll(() => bar(p).innerText()).toMatch(/^2 not sent/);
  await bar(p).locator('button').click();
  await bar(p).waitFor({ state: 'detached' });
  expect((await said('boot/moves.txt')).map(t => t.line)).toEqual([5]);
  expect((await said('docs/changed.md')).map(t => t.line)).toEqual([5]);
});

test('two windows of one person do not send the same thing twice', async () => {
  const p = await w.open('/src/boot/list.txt'),
    q = w.watch(await p.context().newPage());
  await q.goto(w.url('/comments'));
  await q.locator('h1', { hasText: 'Comments' }).waitFor();
  await number(p, 1);
  await p.keyboard.type('Written here');
  expect(await bar(q).count()).toBe(0);
  await p.keyboard.press(LATER);
  await aside(q, 'Written here').waitFor();
  // changed there
  await aside(q, 'Written here').locator('button', { hasText: 'Edit' }).click();
  await q.keyboard.press('End');
  await q.keyboard.type(', and there');
  await q.keyboard.press(LATER);
  await aside(p, 'Written here, and there').waitFor();
  await bar(q).locator('button').click();
  await bar(p).waitFor({ state: 'detached' });
  await bar(q).waitFor({ state: 'detached' });
  expect(
    (await said('boot/list.txt')).filter(t =>
      t.messages[0]!.text.startsWith('Written here'),
    ),
  ).toHaveLength(1);
});

test('two windows that send at the same moment save it once', async () => {
  const p = await w.open('/src/boot/list.txt'),
    q = w.watch(await p.context().newPage());
  await q.goto(w.url('/comments'));
  await number(p, 1);
  await p.keyboard.type('Only once');
  await p.keyboard.press(LATER);
  await aside(q, 'Only once').waitFor();
  let here = 0,
    go = () => {};
  const both = new Promise<void>(done => (go = done));
  await p.context().route('**/api/send', async r => {
    if (++here === 2) go();
    await both;
    await r.continue();
  });
  await Promise.all([
    bar(p).locator('button').click(),
    bar(q).locator('button').click(),
  ]);
  await bar(p).waitFor({ state: 'detached' });
  await bar(q).waitFor({ state: 'detached' });
  await p.locator('.toast', { hasText: 'Sent.' }).waitFor();
  await q.locator('.toast', { hasText: 'Sent.' }).waitFor();
  expect(
    (await said('boot/list.txt')).filter(
      t => t.messages[0]!.text === 'Only once',
    ),
  ).toHaveLength(1);
});

test('what one writes while the others are being sent is kept', async () => {
  const p = await w.open('/src/boot/list.txt');
  for (const [n, words] of [
    [1, 'First'],
    [3, 'Second'],
  ] as const) {
    await number(p, n);
    await p.keyboard.type(words);
    await p.keyboard.press(LATER);
    await aside(p, words).waitFor();
  }
  let go = () => {};
  const held = new Promise<void>(done => (go = done));
  await p.route('**/api/send', async r => {
    await held;
    await r.continue();
  });
  await bar(p).locator('button').click();
  await aside(p, 'Second').locator('button', { hasText: 'Edit' }).click();
  await p.keyboard.press('End');
  await p.keyboard.type(', and more');
  go();
  await p.locator('.toast', { hasText: '2 comments are sent.' }).waitFor();
  expect(await p.locator('.write textarea').inputValue()).toBe(
    'Second, and more',
  );
  await aside(p, 'First').waitFor({ state: 'detached' });
});

test('on a narrow screen, the bar keeps its place for the pages', async () => {
  const p = await w.open('/src/boot/list.txt');
  await p.setViewportSize({ width: 390, height: 700 });
  await p.locator('#people').waitFor();
  const places = () =>
    p.evaluate(() =>
      ['.bar nav', '#people'].map(s => {
        const { left, right } = document
          .querySelector(s)!
          .getBoundingClientRect();
        return [left, right].map(Math.round);
      }),
    );
  const before = await places();
  await number(p, 2);
  await p.keyboard.type('From a phone');
  await p.keyboard.press(LATER);
  await bar(p).waitFor();
  expect(await places()).toEqual(before);
  await w.picture(p, 'later-narrow');
  // what the LLM works on is above it, and not on it
  const [corner, unsent] = await Promise.all([
    p.locator('#corner').boundingBox(),
    bar(p).boundingBox(),
  ]);
  expect(corner!.y + corner!.height).toBeLessThan(unsent!.y);
  await bar(p).locator('button').click();
  await bar(p).waitFor({ state: 'detached' });
});

test('more than one request can take are sent one after the other', async () => {
  const p = await w.open('/comments'),
    before = (await w.get('/api/threads')).length;
  await p.evaluate(() => {
    for (let i = 1; i <= 101; i++) {
      const key = 'later:many' + i;
      localStorage.setItem(
        'draft:' + key,
        JSON.stringify({
          key,
          home: 'comments',
          kind: 'comment',
          on: null,
          text: 'Question ' + i,
          ask: true,
          later: true,
          when: i,
          once: key,
        }),
      );
    }
  });
  await p.reload();
  await expect
    .poll(() => bar(p).innerText())
    .toMatch(/^101 not sent\s*Send 100$/);
  await bar(p).locator('button').click();
  await expect.poll(() => bar(p).innerText()).toMatch(/^1 not sent\s*Send$/);
  expect(await w.get('/api/threads')).toHaveLength(before + 100);
  await aside(p, 'Question 101').waitFor();
  await bar(p).locator('button').click();
  await bar(p).waitFor({ state: 'detached' });
  expect(await w.get('/api/threads')).toHaveLength(before + 101);
});
