// What a technical book in HTML needs: parts for one processor, formulas, previews of
// figures and sections, and comments on single lines of code.
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const w = useWindow();

test('parts for one processor', async () => {
  const p = await w.open('/doc/book/ch3.html'),
    x86 = p.locator('.callout.facet-0', { hasText: 'in rax' }),
    arm = p.locator('.callout.facet-1', { hasText: 'in x0' }),
    choose = (n: string) =>
      p.locator('.bar .switch button', { hasText: n }).click();
  await p.locator('.blk', { hasText: 'It is a number.' }).waitFor();
  expect(await p.locator('.callout').count()).toBe(2);
  await choose('Arm');
  await arm.waitFor();
  expect(await x86.count()).toBe(0);
  await choose('x86');
  await x86.waitFor();
  expect(await arm.count()).toBe(0);
});
