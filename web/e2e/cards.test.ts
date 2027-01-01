// What appears when the pointer rests on a link: own contents, and those of a script.
import { expect, test } from 'vitest';
import type { Page } from 'playwright';
import { useWindow } from './window.ts';

const script = `
const { site, tickets } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home())
  .collection("Notes", c => c.files("notes/*.md").about("What was read."))
  .link("ticket", l => l.match(/\\bT-\\d+\\b/).to((m, repo) => repo.ticket(m[0]))
    .hint((m, t) => "The hint of " + t.id))
  .link("standard", l => l.match(/\\bRFC ?(\\d+)\\b/)
    .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1]))
  .link("paper", l => l.match("the paper").to("https://example.com/paper"))
  .card("ticket", c => c
    .where(t => t.id === "T-1")
    .text(t => "**" + t.title + "**, read in " + "notes")
    .facts({ Status: t => t.status, Open: t => t.open || null })
    .text((t, { get, from }) => get(tickets()).length + " tickets, from " + from))
  .view("Tasks", v => v.files("ttmp/**/tasks.md"))
  .card("Tasks", c => c.text(d => "Of " + d.ticket.id + ": " + d.sections[0].text.match(/\\[ \\]/g).length + " left"))
  .card("text", c => c.own().text(d => "Of the list " + d.collection)
    .text(d => d.front.Kept && "Kept " + d.front.Kept + ", parts: " + d.sections.filter(s => s.level === 2).map(s => s.title).join(", ")))
  .card("symbol", c => c.where(s => s.name === "map_image").own()
    .text(s => "It is a " + s.kind + " in " + s.path))
  .card("standard", c => c.text(l => l.word + " leads to " + l.to))
  .card("commit", c => c.own());
`;
const note = `# Rules

The first paragraph of the rules.

T-1, T-12, RFC 9110, the paper, boot/image.c:3,
[its part](other.md#a-part) and \`map_image()\`.

`;
const other = `---
Kept: for the test
---

# Another note

It has *one* paragraph, with a [link](rules.md).

## Before

no

## A part

What this part says.

\`\`\`
# no heading
\`\`\`

### Below

not this
`;
const w = useWindow({
  script,
  files: {
    'repo/notes/rules.md': note,
    'repo/notes/other.md': other,
    ...Object.fromEntries(
      [1, 12].map(n => [
        `repo/ttmp/2026/01/05/T-${n}--x/index.md`,
        `---\nTitle: About T-${n}\nTicket: T-${n}\nStatus: active\nTopics: [a]\n` +
          `Summary: Why T-${n} is there.\n---\n`,
      ]),
    ),
    'repo/ttmp/2026/01/05/T-12--x/tasks.md':
      '# Tasks\n\n- [x] one\n- [ ] two\n- [ ] three\n',
  },
});

// what the card says when the pointer rests on a link with exactly these words
async function rest(p: Page, words: string) {
  await p.mouse.move(2, 2);
  await p.locator('#card').waitFor({ state: 'detached' });
  await p
    .locator('.view.doc .prose a')
    .filter({
      hasText: new RegExp(`^${words.replace(/[\\^$.*+?()[\]{}|]/g, '\\$&')}$`),
    })
    .first()
    .hover({ timeout: 2000 });
  await p.locator('#card').waitFor({ timeout: 2000 });
  return p.locator('#card').innerText();
}

test('a card appears beside a link', async () => {
  const p = await w.open('/doc/notes/rules.md');
  await p.locator('.view.doc a', { hasText: 'T-12' }).waitFor();

  // by the script, after the hint of its link
  expect(await rest(p, 'T-1')).toMatch(
    /^The hint of T-1\s+About T-1, read in notes\s+Status\s+active\s+\d tickets, from notes\/rules\.md$/,
  );
  await w.picture(p, 'card-ticket');
  const part = await rest(p, 'its part');
  expect(part).toMatch(/^A part\s+What this part says\.\s+# no heading\s+In\s/);
  expect(part).toMatch(/Of the list Notes\s+Kept for the test/);
  await w.picture(p, 'card-section');
  expect(await rest(p, 'map_image')).toMatch(
    /map_image[^]*It is a function in boot\/image\.c$/,
  );
  await w.picture(p, 'card-symbol');
  // the lines that the link names
  await rest(p, 'boot/image.c:3');
  expect(await p.locator('#card pre').innerText()).toContain('map_image');
  await w.picture(p, 'card-lines');
});

test('a ticket in the list of files has the same card, beside the list', async () => {
  const p = await w.open('/doc/notes/rules.md'),
    list = p.locator('#files'),
    card = p.locator('#card'),
    row = (id: string) =>
      list.locator('summary', { hasText: new RegExp(`^${id}$`) });
  await list.locator('summary', { hasText: 'Tickets' }).click();
  await row('T-1').hover();
  expect(await card.innerText()).toMatch(
    /^About T-1, read in notes\s+Status\s+active\s+\d tickets, from$/,
  );
  const at = (await card.boundingBox())!,
    left = (await list.boundingBox())!,
    line = (await row('T-1').boundingBox())!;
  expect(at.x).toBeGreaterThanOrEqual(left.x + left.width);
  expect(Math.abs(at.y - line.y)).toBeLessThan(2);
  await w.picture(p, 'card-ticket-left');

  // the script says nothing about this one: what Marginalia knows, and the way to its page
  await row('T-12').hover();
  await card.getByText('1 of 3 done').waitFor();
  // who opens the folder wants to see its files
  await row('T-12').click();
  await card.waitFor({ state: 'detached' });
  const tasks = list.locator('a[href$="T-12--x/tasks.md"]');
  await tasks.waitFor();
  await p.waitForTimeout(700);
  expect(await card.count()).toBe(0);

  await row('T-1').hover();
  await card.waitFor();
  await row('T-12').hover();
  await card.locator('dl').getByRole('link', { name: 'T-12' }).click();
  await p.waitForURL('**/ticket/T-12');
});

test('so has a text there, with its metadata and sections for the script', async () => {
  const p = await w.open('/doc/notes/rules.md'),
    list = p.locator('#files'),
    card = p.locator('#card'),
    of = (path: string) => list.locator(`a[href$="${path}"]`);
  await of('notes/other.md').hover();
  expect(await card.innerText()).toMatch(
    /^Another note\s+It has one paragraph[^]*File\s+notes\/other\.md[^]*Kept for the test, parts: Before, A part$/,
  );
  await w.picture(p, 'card-text-left');
  // who presses it reads the text, and not the card
  await of('notes/other.md').click();
  await p.waitForURL('**/doc/notes/other.md');
  await p.waitForTimeout(900);
  expect(await card.count()).toBe(0);

  // the card of a view counts first
  await list.locator('summary', { hasText: 'Tickets' }).click();
  await list.locator('summary', { hasText: /^T-12$/ }).click();
  await of('T-12--x/tasks.md').hover();
  await card.getByText('Of T-12: 2 left').waitFor();

  // source has only its path
  await p.mouse.move(700, 500);
  await card.waitFor({ state: 'detached' });
  await list.locator('summary', { hasText: 'Source' }).click();
  const source = list.locator('.part[data-part="Source"]');
  await source.locator('summary', { hasText: /^boot$/ }).click();
  expect(await of('boot/image.c').getAttribute('title')).toBe('boot/image.c');
  await of('boot/image.c').hover();
  await p.waitForTimeout(900);
  expect(await card.count()).toBe(0);
});

test('without a card, a hint or a place of ours, nothing appears', async () => {
  const p = await w.open('/doc/notes/rules.md'),
    asked: string[] = [];
  p.on('request', r => r.url().includes('/api/card') && asked.push(r.url()));
  await p.locator('.view.doc a', { hasText: 'the paper' }).hover();
  await p.waitForTimeout(900);
  expect(await p.locator('#card').count()).toBe(0);
  expect(asked).toEqual([]);
});
