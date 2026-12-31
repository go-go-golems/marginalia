// A diary as a script shows it: the newest step first and open, the others closed.
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const D = 'ttmp/2026/01/05/T-1--x/reference/01-diary.md';
const step = (n: number, commit: string) => `## Step ${n}: Number ${n}

What happened in step ${n}.

### Prompt Context

**Commit (code):** ${commit}

The prompt of step ${n}.
`;
const w = useWindow({
  script: `
const { site } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home())
  .view("Diary", v => v
    .files("ttmp/**/*diary*.md")
    .head(h => h.own().facts({
      Steps: d => d.sections.filter(s => /^Step/.test(s.title)).length,
    }))
    .section(/^Step \\d+/, s => s
      .order("newest")
      .about(x => /\\*\\*Commit \\(code\\):\\*\\* *(.+)/.exec(x.text)?.[1])
      .fold((x, all) => x !== all.at(-1)))
    .section("Old notes", s => s.hide()));
`,
  files: {
    'repo/ttmp/2026/01/05/T-1--x/index.md':
      '---\nTitle: About T-1\nTicket: T-1\nStatus: active\nTopics: [a]\n---\n',
    [`repo/${D}`]:
      '---\nTitle: Diary\nTicket: T-1\nDocType: reference\n---\n# Diary\n\n## Goal\n\nThe goal.\n\n' +
      step(1, 'one') +
      '\n' +
      step(2, 'two') +
      '\n' +
      step(3, 'three') +
      '\n## Old notes\n\nThis is old.\n',
  },
});

test('the newest step comes first, and the others are closed', async () => {
  const p = await w.open('/doc/' + D),
    text = p.locator('.view.doc .prose').first(),
    seen = async () =>
      (await text.locator('.blk:visible h2').allInnerTexts()).map(s =>
        s.trim(),
      );
  await text.locator('h2', { hasText: 'Step 3' }).waitFor();
  expect(await seen()).toEqual([
    'Goal',
    'Step 3: Number 3',
    'Step 2: Number 2',
    'Step 1: Number 1',
  ]);
  expect(await text.locator('.above').innerText()).toMatch(
    /^T-1 · reference\s+Steps\s+3$/,
  );
  expect(await text.locator('.about:visible').allInnerTexts()).toEqual([
    'three',
    'two',
    'one',
  ]);
  expect(await text.getByText('What happened in step 3.').isVisible()).toBe(
    true,
  );
  expect(await text.getByText('What happened in step 1.').isVisible()).toBe(
    false,
  );
  expect(await text.innerText()).toContain('1 section is not shown.');
  await w.picture(p, 'view-diary');

  // the reader opens one, and what is left out
  await text.locator('h2', { hasText: 'Step 1' }).click();
  await text.getByText('What happened in step 1.').waitFor();
  await text.getByRole('button', { name: 'Show', exact: true }).click();
  await text.getByText('This is old.').waitFor();

  // a link to a place in a closed section opens it
  await p.goto(w.url('/doc/' + D + '#step-2-number-2'));
  await p.locator('.view.doc h2', { hasText: 'Step 2' }).waitFor();
  await p.goto(w.url('/doc/' + D + '#L25'));
  await p.getByText('What happened in step 2.').waitFor();
});

test('a section with an open comment is open', async () => {
  const lines = (await w.get('/api/file?path=' + D)).text.split('\n'),
    line = lines.indexOf('The prompt of step 1.') + 1;
  w.cli(['comments', 'ask', D, String(line)], 'Why?');
  const p = await w.open('/doc/' + D),
    text = p.locator('.view.doc .prose').first();
  await text.locator('.thread', { hasText: 'Why?' }).waitFor();
  expect(await text.getByText('What happened in step 1.').isVisible()).toBe(
    true,
  );
  expect(await text.getByText('What happened in step 2.').isVisible()).toBe(
    false,
  );
  // it stands at its line, although the step is now the last one
  const above = await text
    .locator('.thread')
    .evaluate(e => e.parentElement!.previousElementSibling!.textContent);
  expect(above).toContain('The prompt of step 1.');
});
