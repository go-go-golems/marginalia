// A repository with tickets and without settings: the pack for docmgr counts by itself.
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const AT = 'ttmp/2026/02/03/TREE-10-SHAKE--b/';
const w = useWindow({
  files: {
    'repo/docs/plan.md':
      '# The plan\n\nFirst comes TREE-10, and TREE-11 later. All of it is UTF-8.\n',
    [`repo/${AT}index.md`]:
      '---\nTitle: Shake the tree\nTicket: TREE-10-SHAKE\nStatus: active\nTopics: [size]\nSummary: Less code.\n---\n',
    [`repo/${AT}tasks.md`]: '# Tasks\n\n- [x] Guide\n- [ ] Code\n',
    [`repo/${AT}design-doc/01-how-to-shake.md`]:
      '---\nTitle: How to shake\nDocType: design-doc\nSummary: Roots first.\nRelatedFiles:\n  - Path: repo://boot/image.c\n---\n# How\n\n## The roots\n\nx\n',
    [`repo/${AT}reference/01-diary.md`]:
      '---\nTitle: Diary\nDocType: reference\nLastUpdated: 2026-02-05\n---\n# Diary\n\n## Step 1: A guide\n\nIt has roots.\n\n' +
      '## Step 2: The code\n\nIt is shorter.\n\n### Technical details\n\nMany.\n',
  },
});

test('folders by day, the page Now, and IDs that lead to tickets', async () => {
  const p = await w.open('/tickets');
  await p
    .locator(SHOWN)
    .getByRole('link', { name: 'Tue 3 February 2026' })
    .waitFor();
  // a closed folder says what is in it
  await p.locator(SHOWN).getByText('Shake the tree').first().waitFor();
  await w.picture(p, 'docmgr-tickets');
  await p.getByRole('link', { name: 'Now', exact: true }).first().click();
  await p.locator(SHOWN).getByText('TREE-10-SHAKE · 1 open, 1 done').waitFor();
  await w.picture(p, 'docmgr-now');

  await p.goto(p.url().replace(/\/now.*/, '/doc/docs/plan.md'));
  const text = p.locator(SHOWN + ' .prose');
  await text.getByRole('link', { name: 'TREE-10' }).hover();
  const card = p.locator('#card');
  await card.getByText('1 of 2 done').waitFor();
  expect(await card.innerText()).toMatch(/Shake the tree[^]*Less code/);
  expect(await text.getByRole('link').allInnerTexts()).toEqual(['TREE-10']);
  await w.picture(p, 'docmgr-card');
});

test('titles in the list of files, and the newest step of a diary first', async () => {
  const p = await w.open('/doc/' + AT + 'reference/01-diary.md');
  const steps = p.locator(SHOWN + ' .prose h2');
  await expect.poll(() => steps.count()).toBe(2);
  expect(await steps.allInnerTexts()).toEqual([
    expect.stringContaining('The code'),
    expect.stringContaining('A guide'),
  ]);
  await p.getByText('2 steps, the newest first.').waitFor();
  await w.picture(p, 'docmgr-diary');
  await p.getByText('design-doc', { exact: true }).click();
  await p.getByText('How to shake').hover();
  const card = p.locator('#card');
  await card.getByText('The roots').waitFor();
  // a path of docmgr is a link, if there is such a file
  await card.getByRole('link', { name: 'boot/image.c' }).waitFor();
  await w.picture(p, 'docmgr-guide');
});
