// Names that a script gives to files in the list at the left.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const script = `const { site } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c
    .one("Lab").files("labs/[0-9][0-9]-*.md").milestone("lab-").home())
  .sidebar(b => b
    .file("ttmp/**/*diary*.md", f => f.label("Diary").side(d => d.front.LastUpdated))
    .file("ttmp/**/*.md", f => f.label(d => d.title).side(d => d.front.Status))
    .file("labs/*.md", f => f.label(d => d.title.toUpperCase()))
    .file("boot/*.c", f => f.label(d => d.titel)));
`;
const at = 'ttmp/2026/02/03/NAMES--x/',
  doc = (title: string, more: string) => `---\nTitle: ${title}\n${more}\n---\n`;
const w = useWindow({
  script,
  files: {
    [`repo/${at}index.md`]: doc('Names of files', 'Ticket: NAMES'),
    [`repo/${at}design/01-long-name.md`]: doc(
      'Which <b>code</b> is indexed',
      'Status: active',
    ),
    [`repo/${at}design/02-other.md`]: doc('A report', 'Status: old'),
    [`repo/${at}design/03-third.md`]: doc('A report', 'Status: new'),
    [`repo/${at}design/04-none.md`]: 'It has no title.\n',
    [`repo/${at}reference/01-diary.md`]: doc(
      'Diary',
      'LastUpdated: 2026-02-05',
    ),
  },
});

test('titles, and a text at the side', async () => {
  const p = await w.open('/doc/' + at + 'design/01-long-name.md'),
    list = p.locator('#files'),
    folder = list.locator('details', {
      has: p.locator('> summary', { hasText: 'design' }),
    });
  await folder.last().locator('a').first().waitFor();
  expect(await folder.last().locator('> a').allInnerTexts()).toEqual([
    'Which <b>code</b> is indexed\nactive',
    'A report 02-other.md\nold',
    'A report 03-third.md\nnew',
    '04-none.md',
  ]);
  // its card has the path
  await folder.last().locator('> a').first().hover();
  await p
    .locator('#card .facts')
    .getByText(at + 'design/01-long-name.md')
    .waitFor();
  await w.picture(p, 'labels');

  // a mistake stands once above the list
  expect(await list.locator('.mistake').innerText()).toContain(
    'a file has no "titel". Did you mean "title"?',
  );

  // it is found by its title and by its path, and there the path stays
  const find = p.getByLabel('Find a file or a name');
  await find.fill('is indexed');
  await list.getByText('NAMES/design/01-long-name.md').waitFor();
  expect(await list.locator('a').allInnerTexts()).toEqual([
    'NAMES/design/01-long-name.md Which <b>code</b> is indexed',
  ]);
  await find.fill('02-other');
  await list.getByText('NAMES/design/02-other.md').waitFor();
  await find.fill('');

  writeFileSync(
    join(w.repo, at, 'design/04-none.md'),
    doc('It has one', 'Status: active'),
  );
  await folder.last().getByText('It has one').waitFor();
});
