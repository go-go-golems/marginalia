// Lists that a script of the repository divides into folders.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const script = `const { site, by } = require("marginalia");
const MONTHS = ["January", "February", "March"];
module.exports = site("Sample")
  .collection("Labs", c => c
    .one("Lab").files("labs/[0-9][0-9]-*.md").milestone("lab-").home()
    .folders(x => (x.tag ? "Finished" : "Being written")))
  .collection("Reports", c => c.files("reports/*.md").about("What we know."))
  .tickets(t => t
    .folders(by.year, f => f.order("newest"))
    .folders(by.month, f => f.title(m => MONTHS[m - 1]).about((m, some) =>
      some.length + " here, see \`boot/image.c\`"))
    .folders(by.topic));
`;
const ticket = (date: string, id: string, topics: string) => [
  `repo/ttmp/${date}/${id}--x/index.md`,
  `---\nTitle: About ${id}\nTicket: ${id}\nStatus: active\nTopics: [${topics}]\n---\n`,
];
const w = useWindow({
  script,
  files: Object.fromEntries([
    ticket('2025/03/04', 'OLD-1', 'boot'),
    ticket('2026/01/05', 'NEW-1', 'boot, page tables'),
    ticket('2026/02/05', 'NEW-2', 'a/b'),
    ticket('2026/02/06', 'NEW-2', 'a/b'), // the same name again
    ['repo/ttmp/2026/02/07/LOOSE--x/notes.md', '# No ticket\n'],
  ]),
});

test('from the list down to a ticket, and back', async () => {
  const p = await w.open('/tickets'),
    page = p.locator(SHOWN),
    titles = () =>
      page.locator('.folder > summary > a:visible').allInnerTexts();
  await page.getByText('2026', { exact: true }).waitFor();
  expect(await titles()).toEqual(['2026', '2025']);
  // its line opens it here
  await page
    .locator('summary', { hasText: '2026' })
    .first()
    .click({
      position: { x: 300, y: 10 },
    });
  await page.getByText('February', { exact: true }).waitFor();
  expect(await titles()).toEqual(['2026', 'January', 'February', '2025']);
  await w.picture(p, 'folders');
  // its title is a page
  await page.getByText('January', { exact: true }).click();
  await p.waitForURL('**/tickets/2026/01');
  await page.locator('h1', { hasText: 'January' }).waitFor();
  expect(await p.title()).toContain('January');
  expect(await titles()).toEqual(['boot', 'page tables', 'Other']);
  await page.getByText('page tables', { exact: true }).click();
  await p.waitForURL('**/tickets/2026/01/page%20tables');
  await page.getByText('About NEW-1').waitFor();
  expect(await page.locator('.eyebrow').innerText()).toBe(
    'Tickets › 2026 › January',
  );
  await w.picture(p, 'folder');
  await p.reload();
  await page.getByText('About NEW-1').waitFor();
  await page.locator('.eyebrow').getByText('2026').click();
  await p.waitForURL('**/tickets/2026');
  await page.getByText('February', { exact: true }).waitFor();
  await page.locator('.eyebrow').getByText('Tickets').click();
  await p.waitForURL('**/tickets');
});

// the sample has a ticket of its own, in January and without a topic
test('the list at the left has the same folders', async () => {
  const p = await w.open('/tickets'),
    part = p.locator('#files details[data-part="Tickets"]'),
    rows = () => part.locator('details > summary').allInnerTexts(),
    row = (words: string) => part.locator('summary').getByText(words);
  await part.locator('> summary').click();
  await row('2026').waitFor();
  expect(await rows()).toEqual(['2026\n4', '2025\n1', 'LOOSE']);
  await row('2026').click();
  await row('January').click();
  await row('page tables').click();
  expect(await rows()).toEqual([
    ...['2026\n4', 'January\n2', 'boot\n1', 'page tables\n1', 'NEW-1'],
    ...['Other\n1', 'February\n2', '2025\n1', 'LOOSE'],
  ]);
  await w.picture(p, 'folders-left');
  // what was opened stays open
  await p.reload();
  await row('NEW-1').waitFor();

  // the folders of the text in use are open by themselves, and can be closed
  const q = await w.open('/doc/ttmp/2025/03/04/OLD-1--x/index.md');
  await q.locator('#files a[aria-current="page"]').waitFor();
  const old = q.locator('#files details[data-part="Tickets"]');
  expect(await old.locator('details[open] > summary').allInnerTexts()).toEqual([
    '2025\n1',
    'March\n1',
    'boot\n1',
    'OLD-1',
  ]);
  await old.getByText('2025').click();
  await old.getByText('OLD-1').waitFor({ state: 'detached' });
});

test('at the left, each of two tickets with one name has its own card', async () => {
  const p = await w.open('/tickets'),
    list = p.locator('#files'),
    open = (name: string) =>
      list.locator('summary', { hasText: name }).last().click();
  await open('Tickets');
  for (const name of ['2026', 'February', 'a/b']) await open(name);
  const both = list.locator('summary', { hasText: 'NEW-2' });
  expect(await both.count()).toBe(2);
  const link = p.locator('#card dl a', { hasText: 'NEW-2' }),
    leads = async () => {
      await link.waitFor();
      return link.getAttribute('href');
    };
  // the page of a ticket is that of the first one
  await both.first().hover();
  expect(await leads()).toBe('/ticket/NEW-2');
  await p.mouse.move(900, 20);
  await link.waitFor({ state: 'detached' });
  await both.last().hover();
  expect(await leads()).toBe('/doc/ttmp/2026/02/05/NEW-2--x/index.md');
});

test('a key with a slash, and two tickets of one name', async () => {
  const p = await w.open('/tickets/2026/02/a%2Fb'),
    page = p.locator(SHOWN);
  await page.locator('h1', { hasText: 'a/b' }).waitFor();
  expect(await page.locator('.row').count()).toBe(2);
});

test('a folder that is not there leads to the next one above', async () => {
  const p = await w.open('/tickets/2026/12'),
    page = p.locator(SHOWN);
  await page.getByText('There is no such folder.').waitFor();
  expect(await page.locator('.eyebrow').innerText()).toBe('Tickets › 2026');
});

test('the first page has folders, too', async () => {
  const p = await w.open('/'),
    page = p.locator(SHOWN);
  await page.locator('.folder', { hasText: 'Finished' }).first().waitFor();
  await w.picture(p, 'folders-home');
  await page.getByText('Finished', { exact: true }).click();
  await p.waitForURL('**/texts/labs/Finished');
  await page.locator('.labs h3', { hasText: 'Initial boot' }).waitFor();
  await page.locator('.eyebrow').getByText('Labs').click();
  await p.waitForURL(w.url('/'));
});

test('a new ticket comes into its folder while the page is open', async () => {
  const p = await w.open('/tickets/2026/01/boot'),
    page = p.locator(SHOWN);
  await page.getByText('About NEW-1').waitFor();
  const index = 'ttmp/2026/01/05/NEW-1--x/index.md';
  writeFileSync(
    join(w.repo, index),
    '---\nTitle: Another title\nTicket: NEW-1\nTopics: [boot]\n---\n',
  );
  await page.getByText('Another title').waitFor();
});
