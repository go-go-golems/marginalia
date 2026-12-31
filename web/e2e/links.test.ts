// Words of a text that lead somewhere because the script of the repository says so.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const script = (more = '') => `
const { site, tickets } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home())
  .collection("Notes", c => c.files("notes/*.md").about("What was read."))
  .link("ticket", l => l
    .match(/\\bT-\\d+\\b/)
    .to((m, repo) => repo.ticket(m[0]))
    .hint((m, t) => t.title + " (" + t.status + ")")
    .must())
  .link("standard", l => l
    .match(/\\bRFC ?(\\d+)\\b/)
    .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1]))
  .page("Mine", p => p.at("/mine")
    .table(tickets(), { Ticket: t => t.id }))${more};
`;
const note = `# Rules

See T-1, T-12 and T-99. A \`T-1\` in code, and **RFC 9110**, but not XT-1.
A [link with T-1](https://example.com) keeps its address.

| Ticket |
|---|
| T-1 |
`;
const w = useWindow({
  script: script(),
  files: {
    'repo/notes/rules.md': note,
    ...Object.fromEntries(
      [1, 12].map(n => [
        `repo/ttmp/2026/01/05/T-${n}--x/index.md`,
        `---\nTitle: About T-${n}\nTicket: T-${n}\nStatus: active\nTopics: [a]\n---\n`,
      ]),
    ),
  },
});

test('words lead where the script says', async () => {
  const p = await w.open('/doc/notes/rules.md'),
    text = p.locator('.view.doc .prose');
  await text.locator('a', { hasText: 'T-12' }).waitFor();
  const all = await text
    .locator('a')
    .evaluateAll(as =>
      as.map(a => [
        a.textContent,
        a.getAttribute('href'),
        a.getAttribute('data-hint') ?? '',
        a.getAttribute('target'),
      ]),
    );
  expect(all).toEqual([
    ['T-1', '/ticket/T-1', 'About T-1 (active)', null],
    ['T-12', '/ticket/T-12', 'About T-12 (active)', null],
    ['T-1', '/ticket/T-1', 'About T-1 (active)', null],
    ['RFC 9110', 'https://www.rfc-editor.org/rfc/rfc9110', '', '_blank'],
    ['link with T-1', 'https://example.com', '', '_blank'],
    ['T-1', '/ticket/T-1', 'About T-1 (active)', null],
  ]);
  await w.picture(p, 'own-links');
  await text.locator('a', { hasText: 'T-12' }).click();
  await p.waitForURL('**/ticket/T-12');

  await p.goto(w.url('/mine'));
  await p
    .locator(SHOWN + ' td a')
    .first()
    .waitFor();
  expect(await p.locator(SHOWN + ' td a').allInnerTexts()).toContain('T-12');
});

test('a new rule reaches comments that are open', async () => {
  // written before the page opens: news about a comment would fetch all of them again
  const p = await w.open('/notes'),
    link = p.locator(SHOWN + ' a', { hasText: 'T-12' });
  await p.evaluate(() =>
    fetch('/api/threads', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ kind: 'comment', text: 'See T-12.' }),
    }),
  );
  await p.goto(w.url('/comments'));
  await link.waitFor();
  expect(await link.getAttribute('href')).toBe('/ticket/T-12');
  const file = join(w.repo, '.marginalia.js');
  writeFileSync(
    file,
    script().replace('repo.ticket(m[0])', '"/tickets?of=" + m[0]'),
  );
  await p
    .locator(SHOWN + ' a[href="/tickets?of=T-12"]')
    .waitFor({ timeout: 8000 });
  writeFileSync(file, script());
});

test('marginalia check reports what leads nowhere', () => {
  let said = '';
  try {
    w.cli(['check', 'notes/rules.md', '--format', 'json']);
  } catch (e) {
    said = String((e as { stdout: string }).stdout);
  }
  expect(JSON.parse(said)).toEqual([
    {
      kind: 'link',
      path: 'notes/rules.md',
      line: 3,
      written: 'T-99',
      problem: 'the link "ticket" leads nowhere',
    },
  ]);
});

test('a mistake in a rule stands above the text', async () => {
  const p = await w.open('/doc/notes/rules.md');
  await p.locator('.view.doc a', { hasText: 'T-12' }).waitFor();
  writeFileSync(
    join(w.repo, '.marginalia.js'),
    script('.link("rules", l => l.match("Rules").to(m => m.nothing.here))'),
  );
  const box = p.locator('.view.doc .mistake pre');
  await box.waitFor();
  expect(await box.innerText()).toContain('link "rules": Cannot read property');
  // the other links are there
  expect(await p.locator('.view.doc a', { hasText: 'T-12' }).count()).toBe(1);
});
