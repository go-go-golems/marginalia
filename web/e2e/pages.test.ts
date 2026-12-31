// Pages that a script describes, and what a reader can set on them.
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const script = `const { site, by, tickets, texts, param } = require("marginalia");
const boot = tickets().where(t => t.topics.includes("boot"));
const many = param("many", p => p.range(1, 5).start(4).label("How many")),
  status = param("status", p => p.choice("any", "active", "complete")),
  old = param("old", p => p.toggle().label("The old ones, too"));
module.exports = site("Sample")
  .collection("Labs", c => c.one("Lab").files("labs/*.md").milestone("lab-").home())
  .page("Boot", p => p.at("/team/boot").about("What *starts* the machine.")
    .text(c => "**" + c.get(boot).length + "** tickets, and \`boot/image.c\`. <b>x</b>")
    .section("Newest", s => s.list(boot.newest().take(2)))
    .section("All", s => s
      .table(boot, { Ticket: t => t.id, Topics: t => t.topics.join(", ") })
      .section("Inside", i => i.facts({ Day: c => c.today, Texts: c => c.get(texts()).length }))))
  .page("Recent", p => p.at("/recent").param(many).param(status).param(old)
    .list(tickets()
      .where((t, { params }) => (params.old || t.date > "2026") &&
        (params.status === "any" || t.status === params.status))
      .order("newest").take(c => c.params.many), t => ({ side: t.status })))
  .page("Words", p => p.at("/words")
    .folders(tickets(), t => t.title.split(" "), f => f.folders(by.year)))
  .page("Wrong", p => p.at("/wrong").text("Before.").list(tickets(), t => t.nam).text("After."));
`;
const ticket = (n: number, status: string, topics: string) => [
  `repo/ttmp/202${n > 1 ? 6 : 5}/01/0${n}/T-${n}--x/index.md`,
  `---\nTitle: About T-${n}\nTicket: T-${n}\nStatus: ${status}\nTopics: [${topics}]\n---\n`,
];
const w = useWindow({
  script,
  files: Object.fromEntries([
    ticket(1, 'active', 'boot'),
    ticket(2, 'complete', 'boot'),
    ticket(3, 'active', 'boot'),
    ticket(4, 'active', 'other'),
    ticket(5, 'active', 'other'),
    ticket(6, 'active', 'other'),
  ]),
});

test('a page with every kind of block', async () => {
  const p = await w.open('/'),
    page = p.locator(SHOWN);
  await p.locator('.bar nav').getByText('Boot').click();
  await p.waitForURL('**/team/boot');
  await page.locator('h1', { hasText: 'Boot' }).waitFor();
  expect(await page.locator('.lead i').innerText()).toBe('starts');
  const text = await page.locator('.own').innerText();
  expect(text).toMatch(/\d tickets, and boot\/image\.c\. <b>x<\/b>/);
  expect(await page.locator('.prose a').first().getAttribute('href')).toBe(
    '/src/boot/image.c',
  );
  expect(await page.locator('.row b').allInnerTexts()).toEqual([
    'About T-3',
    'About T-2',
  ]);
  expect(await page.locator('td').allInnerTexts()).toContain('T-1');
  expect(await page.locator('h3').innerText()).toBe('Inside');
  expect(await page.locator('dd').first().innerText()).toMatch(
    /^\d{4}-\d\d-\d\d$/,
  );
  expect(await p.title()).toContain('Boot');
  await w.picture(p, 'page-blocks');
  await page.getByText('About T-3').click();
  await p.waitForURL('**/ticket/T-3');
});

test('what is set stands in the address, and a link leads to the same list', async () => {
  const p = await w.open('/recent'),
    page = p.locator(SHOWN),
    titles = async () =>
      (await page.locator('.row b').allInnerTexts()).map(s => s.slice(6)),
    entries = () => p.evaluate(() => history.length);
  await page.locator('.row').first().waitFor();
  expect(await titles()).toEqual(['T-6', 'T-5', 'T-4', 'T-3']);
  const was = await entries(),
    slider = page.getByLabel('How many');
  await slider.focus();
  await slider.press('ArrowLeft');
  await slider.press('ArrowLeft');
  // the control moves before the server has answered
  expect(await page.locator('output').innerText()).toBe('2');
  await p.waitForURL('**/recent?many=2');
  await expect.poll(titles).toEqual(['T-6', 'T-5']);
  await page.getByLabel('status').selectOption('complete');
  await p.waitForURL('**/recent?many=2&status=complete');
  await expect.poll(titles).toEqual(['T-2']);
  expect(await entries()).toBe(was);
  await w.picture(p, 'page-params');

  const other = await w.open('/recent?status=active&old=1&many=5'),
    list = other.locator(SHOWN);
  await list.locator('.row').first().waitFor();
  expect(await list.locator('.row b').allInnerTexts()).toHaveLength(5);
  expect(await list.getByLabel('The old ones, too').isChecked()).toBe(true);
  // the value of the start does not stand in the address
  await list.getByLabel('The old ones, too').uncheck();
  await other.waitForURL('**/recent?status=active&many=5');

  // another page and back: it is as it was
  await p.locator('.bar nav').getByText('Words').click();
  await page.locator('h1', { hasText: 'Words' }).waitFor();
  await p.goBack();
  await p.waitForURL('**/recent?many=2&status=complete');
  await expect.poll(titles).toEqual(['T-2']);
  // the bar leads to the page as it is at the start
  await p.locator('.bar nav').getByText('Recent').click();
  await expect.poll(titles).toHaveLength(4);
  expect(await slider.inputValue()).toBe('4');

  // what is no value of the parameter counts as not set
  const wrong = await w.open('/recent?many=99&status=x');
  await wrong.locator(SHOWN).locator('.row').first().waitFor();
  expect(await wrong.locator(SHOWN).locator('output').innerText()).toBe('4');
});

test('folders, and a mistake in one block', async () => {
  const p = await w.open('/words'),
    page = p.locator(SHOWN);
  await page.locator('summary', { hasText: 'About' }).click();
  await page.locator('.folder[open]').getByText('2026').click();
  await page
    .locator('.folder[open] .folder[open]')
    .getByText('About T-3')
    .waitFor();
  await w.picture(p, 'page-folders');
  await p.locator('.bar nav').getByText('Wrong').click();
  await page.getByText('After.').waitFor();
  expect(await page.locator('.mistake pre').innerText()).toContain(
    'a ticket has no "nam"',
  );
  await page.getByText('Before.').waitFor();
});
