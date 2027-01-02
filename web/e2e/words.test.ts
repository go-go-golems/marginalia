// The words that a comment is about are marked in the text: these ones, and no others.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { choose, marks, select } from './select.ts';
import { useWindow } from './window.ts';

const text = `# A text

First the reader asks. Then the reader
waits for \`map()\` in [the file](../boot/image.c), and the reader goes on.

A second paragraph with the reader.

\`\`\`c
int a = map(a, a);
int b = map(a, a);
\`\`\`
`,
  long = Array.from({ length: 700 }, (_, i) => 'word' + i).join(' '),
  w = useWindow({
    studio: true,
    files: {
      ...Object.fromEntries(
        ['words', 'two', 'three', 'four', 'five'].map(f => [
          `repo/docs/${f}.md`,
          text,
        ]),
      ),
      'repo/docs/long.md': `# Long\n\n${long}\n`,
    },
  });
const write = (s: string) => writeFileSync(join(w.repo, 'docs/words.md'), s);
const comment = async (p: Page, words: string) => {
  await p.keyboard.type(words);
  await p.keyboard.press('Control+Enter');
  await p.locator('.thread:not(.fresh)', { hasText: words }).waitFor();
};
const away = (p: Page) => p.mouse.move(5, 5);
const poll = (p: Page) => expect.poll(() => marks(p));

test('the chosen one of three places, from the first letter to an answer', async () => {
  const p = await w.open('/doc/docs/words.md');
  await select(p.locator('.blk.p').first(), 'the reader', { nth: 2 });
  await choose(p, 'Comment on');
  // the selection is gone, and one still sees what one writes about
  await poll(p).toEqual(['near: asks. Then [the reader]']);
  await p.keyboard.type('Which one?');
  await p.reload();
  await poll(p).toEqual(['near: asks. Then [the reader]']);
  await p.locator('.write textarea').focus();
  await comment(p, ' The second?');
  await away(p);
  await poll(p).toEqual(['said: asks. Then [the reader]']);
  await w.picture(p, 'words');
  const [t] = await w.get('/api/threads');
  expect([t.sel, t.nth, t.line, t.end]).toEqual(['the reader', [2, 3], 3, 4]);
  expect(w.cli(['comments', 'show', String(t.id)])).toContain(
    '--- on the words: the reader  (the 2nd of 3 such places)\n',
  );

  // more strongly under the pointer
  await p.locator('.thread').hover();
  await poll(p).toEqual(['near: asks. Then [the reader]']);
  await w.picture(p, 'words-near');
  await away(p);

  // in the source of the same text, where a line has less of it
  const q = await w.open('/src/docs/words.md');
  await poll(q).toEqual(['said: asks. Then [the reader]']);
  await q.close();

  // what stands above changes, then another line break, then a place less
  write(text.replace('# A text', '# A text\n\nNew, for the reader.'));
  await p.getByText('New, for the reader.').waitFor();
  await poll(p).toEqual(['said: asks. Then [the reader]']);
  write(text.replace('Then the reader\nwaits', 'Then the\nreader waits'));
  await p.locator('.was', { hasText: 'changed since' }).waitFor();
  await poll(p).toEqual(['said: asks. Then [the reader]']);
  write(text.replace('First the reader', 'First somebody'));
  await p.getByText('First somebody').waitFor();
  await poll(p).toEqual([]);
  expect(await p.locator('.was', { hasText: 'On these words' }).count()).toBe(
    1,
  );
  write(text);
  await poll(p).toEqual(['said: asks. Then [the reader]']);

  // what is settled is only marked under the pointer
  await p.locator('.thread .btn', { hasText: 'Resolve' }).click();
  await p.locator('.thread.done').waitFor();
  await away(p);
  await poll(p).toEqual([]);
  await p.locator('.thread').hover();
  await poll(p).toEqual(['near: asks. Then [the reader]']);
});

test('over two paragraphs, a link and code, without the button between them', async () => {
  const p = await w.open('/doc/docs/two.md');
  await select(p.locator('.blk.p'), 'waits', { to: 'second' });
  await choose(p, 'Comment on');
  await comment(p, 'All of this.');
  await away(p);
  const [mark] = await marks(p);
  expect(mark).toMatch(
    /^said: .*\[waits for map\(\) in the file, and the reader goes on\..*A second\]$/,
  );
  const t = (await w.get('/api/threads')).find(
    (t: { path: string }) => t.path === 'docs/two.md',
  );
  expect(t.sel).toBe(
    'waits for map() in the file, and the reader goes on.\nA second',
  );
  expect([t.line, t.end, t.nth]).toEqual([3, 6, [1, 1]]);

  // a comment that stands between the two is not one of these words
  await select(p.locator('.blk.p').first(), 'First');
  await choose(p, 'Comment on');
  await comment(p, 'Between them.');
  await away(p);
  await poll(p).toHaveLength(2);
  expect(await marks(p)).toContain(mark);
  expect(
    await p.evaluate(() => {
      const all = [...document.querySelectorAll('.thread')];
      return [...CSS.highlights.get('said')!].some(r =>
        all.some(e => (r as Range).intersectsNode(e)),
      );
    }),
  ).toBe(false);
});

test('a mark goes away if another line of the comment changes the number of places', async () => {
  const p = await w.open('/doc/docs/five.md');
  await select(p.locator('.blk.p').first(), 'the reader', { nth: 2 });
  await choose(p, 'Comment on');
  await comment(p, 'The second.');
  const q = await w.open('/src/docs/five.md');
  await poll(q).toEqual(['said: asks. Then [the reader]']);
  // the third one is in the next line, and the line with the mark stays as it is
  writeFileSync(
    join(w.repo, 'docs/five.md'),
    text.replace('and the reader goes', 'and she goes'),
  );
  await q.locator('.ln', { hasText: 'and she goes' }).waitFor();
  await poll(q).toEqual([]);
});

test('in a listing, in the source and in HTML', async () => {
  let p = await w.open('/doc/docs/three.md');
  await select(p.locator('.cl', { hasText: 'int b' }), 'a', { nth: 3 });
  await choose(p, 'Comment on');
  await poll(p).toEqual(['near: b = map(a, [a]']);
  await comment(p, 'The last a.');
  await away(p);
  await poll(p).toEqual(['said: b = map(a, [a]']);

  p = await w.open('/src/boot/image.c'); // somebody else, who has only this open
  await select(p.locator('.ln[data-n="8"]'), 'image', { nth: 2 });
  await choose(p, 'Comment on');
  await comment(p, 'The type.');
  await away(p);
  await poll(p).toEqual(['said: mage(struct [image]']);
  // over two lines, with the spaces at their beginning
  await select(p.locator('.ln[data-n="10"], .ln[data-n="11"]'), 'at += 4096)', {
    to: 'n += map',
  });
  await choose(p, 'Note to myself');
  await comment(p, 'Two lines.');
  await away(p);
  await poll(p).toEqual([
    'said: mage(struct [image]',
    expect.stringMatching(/^noted: .*\[at \+= 4096\).* n \+= map\]$/),
  ]);

  p = await w.open('/doc/book/ch3.html');
  await select(p.locator('.blk', { hasText: 'says where it is' }), 'is');
  await choose(p, 'Comment on');
  await comment(p, 'In HTML.');
  await away(p);
  await poll(p).toEqual(['said: ys where it [is]']);
  await select(p.locator('.cl', { hasText: 'return' }), 'sum');
  await choose(p, 'Comment on');
  await comment(p, 'In its listing.');
  await select(p.locator('figcaption', { hasText: 'Figure 3.1' }), 'later');
  await choose(p, 'Comment on');
  await comment(p, 'Below the listing.');
  await away(p);
  const all = await marks(p);
  expect(all).toHaveLength(3);
  expect(all.join()).toContain('return [sum]');
  expect(all.join()).toContain('e() [later]');
});

test('a comment from before is marked only if its place is certain', async () => {
  const on = {
      path: 'docs/four.md',
      line: 3,
      end: 4,
      quote: text.split('\n').slice(2, 4),
    },
    post = (sel: string) =>
      fetch(w.url('/api/threads'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...on, sel, text: 'old: ' + sel }),
      });
  await post('the reader');
  await post('asks');
  await post('+A second'); // as it was saved before
  const p = await w.open('/doc/docs/four.md');
  await p.locator('.msg', { hasText: 'old: asks' }).waitFor();
  await poll(p).toEqual(['said: the reader [asks]']);
  await p.locator('.thread', { hasText: 'old: the reader' }).hover();
  await poll(p).toEqual(['said: the reader [asks]']);
});

test('in a round and in a paper of the studio', async () => {
  const p = await w.open('/studio/round/evening/2'),
    said = p.locator('.round .say').first(),
    words = (await said.innerText()).split('\n').at(-1)!.split(' ').slice(0, 2);
  await select(said, words.join(' '));
  await choose(p, 'Comment on');
  await comment(p, 'These two.');
  await away(p);
  await expect
    .poll(async () => (await marks(p)).join())
    .toContain(`[${words.join(' ')}]`);

  await p.goto(w.url('/studio/work/evening'));
  await p.locator('a[href^="/studio/paper/evening/"]').first().click();
  const block = p.locator('.view.paper .blk.p, .prose .blk.p').first();
  await block.waitFor();
  const some = (await block.innerText()).replace(/^\+\s*/, '').slice(0, 9);
  await select(block, some);
  await choose(p, 'Comment on');
  await comment(p, 'In the paper.');
  await away(p);
  await expect
    .poll(async () => (await marks(p)).join())
    .toContain(`[${some.trim()}]`);
});

test('very many words are copied as a whole, and marked to their end', async () => {
  const p = await w.open('/doc/docs/long.md', {
    viewport: { width: 1440, height: 2600 }, // all of it is visible
    permissions: ['clipboard-read', 'clipboard-write'],
  });
  await select(p.locator('.blk.p'), 'word1 ', { to: 'word699' });
  await p.getByRole('button', { name: 'Copy', exact: true }).last().click();
  await expect
    .poll(() => p.evaluate(() => navigator.clipboard.readText()))
    .toBe(long.slice('word0 '.length));
  await select(p.locator('.blk.p'), 'word1 ', { to: 'word699' });
  await choose(p, 'Comment on');
  await comment(p, 'Too long.');
  await away(p);
  await poll(p).toEqual([expect.stringMatching(/^said: .*word699\]$/)]);
});
