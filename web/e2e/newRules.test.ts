// The script of the repository changes while somebody reads.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const script = (rule: string, more = '') => `
const { site, by } = require("marginalia");
module.exports = site("Sample")${more}
  .collection("Labs", c => c.files("labs/*.md").home())
  .tickets(t => t.folders(${rule}));
`;
const w = useWindow({ script: script('by.year') });

test('new rules appear, and a mistake leaves the old ones', async () => {
  const p = await w.open('/tickets'),
    page = p.locator(SHOWN),
    save = (text: string) =>
      writeFileSync(join(w.repo, '.marginalia.js'), text),
    titles = () => page.locator('.folder > summary > a').allInnerTexts(),
    problem = p.locator('.problem');
  await page.locator('.folder').first().waitFor();
  const [year] = await titles();
  expect(year).toMatch(/^20\d\d$/);
  expect(await problem.count()).toBe(0);

  save(script('by.status'));
  await page.getByText('active', { exact: true }).first().waitFor();

  save(script('by.statuss'));
  await problem.getByText('Did you mean "status"?').waitFor();
  expect(await problem.innerText()).toContain('at .marginalia.js:5');
  expect(await titles()).toContain('active');
  await w.picture(p, 'rules-mistake');

  save(script('x => "All of them"'));
  await page.getByText('All of them', { exact: true }).waitFor();
  expect(await problem.count()).toBe(0);

  save(script('by.status', '.lead("Something else")'));
  await problem.getByText('started again').waitFor();
  expect(await titles()).toEqual(['All of them']);
  save(script('x => "All of them"'));
  await problem.waitFor({ state: 'detached' });
});
