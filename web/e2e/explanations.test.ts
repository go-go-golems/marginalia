// What a script explains to the readers: a sign beside a title, and the card of a link.
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const script = `
const { site, tickets, param } = require("marginalia");
const many = param("many", x => x.range(1, 9).label("Entries").doc("How many are shown."));
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home())
  .collection("Notes", c => c.files("notes/*.md").about("What was read."))
  .tickets(t => t.doc({ text: "What we work on.", see: "notes/a.md" }))
  .link("standard", l => l.match(/\\bRFC ?(\\d+)\\b/).hint("A standard")
    .doc({ text: "Standards are at their editor.", example: "RFC 9110" })
    .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1]))
  .view("Note", v => v.files("notes/*.md").doc("Notes are never changed."))
  .page("Newest", p => p.at("/newest").param(many)
    .doc(c => "Made from " + c.get(tickets()).length + " tickets.")
    .list(tickets().take(c => c.params.many)));
`;
const w = useWindow({
  script,
  files: { 'repo/notes/a.md': '# A\n\nSee RFC 9110.\n' },
});

test('signs, with the mouse and with the keyboard', async () => {
  const p = await w.open('/newest'),
    card = p.locator('#card');
  await p.locator('h1 .why').hover();
  expect(await card.innerText()).toMatch(/^Made from \d+ tickets\.$/);
  await w.picture(p, 'explanation');
  await p.locator('.params .why').focus();
  await p.keyboard.press('Enter');
  await expect.poll(() => card.innerText()).toBe('How many are shown.');
  await p.keyboard.press('Escape');
  await expect.poll(() => card.count()).toBe(0);

  await p.goto(w.url('/tickets'));
  await p.locator('h1 .why').click();
  await expect.poll(() => card.innerText()).toContain('What we work on.');
  await card.locator('a', { hasText: 'notes/a.md' }).click();
  await p.locator('.eyebrow .why').click();
  await expect.poll(() => card.innerText()).toBe('Notes are never changed.');
});

test('a link has it in its card', async () => {
  const p = await w.open('/doc/notes/a.md');
  await p.locator('a[data-rule]').hover();
  expect(await p.locator('#card').innerText()).toMatch(
    /^A standard\s+Standards are at their editor\.\s+Example\s+RFC 9110$/,
  );
});
