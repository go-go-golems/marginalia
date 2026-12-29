// Every page opens, in dark and in a narrow window, without an error. With REPO=,
// those of another repository.
import { expect, test } from 'vitest';
import type { Work } from '../src/api/types.ts';
import { SHOWN, useWindow } from './window.ts';

const w = useWindow();

test('all pages', { timeout: 280_000 }, async () => {
  const work: Work = await w.get('/api/work'),
    old: string[] = await w.get('/api/old'),
    urls = [
      '/',
      '/tickets',
      '/diary',
      '/commits',
      '/comments',
      '/notes',
      '/commit/' + work.log[0]!.id,
      ...work.tickets.map(t => '/ticket/' + t.id),
      ...work.collections.flatMap(c => c.texts.map(t => '/doc/' + t.path)),
      ...work.tickets.flatMap(t => t.docs.map(d => '/doc/' + d.path)),
      ...old.filter(f => /\/(loader|loop)\.c$/.test(f)).map(f => '/src/' + f),
    ],
    p = await w.open('/', {
      viewport: { width: 420, height: 800 },
      colorScheme: 'dark',
    }),
    bad: string[] = [];
  for (const u of urls) {
    await p.goto(w.url(u));
    await p
      .locator(SHOWN)
      .locator('.page > *, .prose > *, .ln')
      .first()
      .waitFor()
      .catch(() => bad.push(u + ' stays empty'));
    const wide = await p.evaluate(() => {
      const s = document.querySelector('.dview:not(.off) .vscroll');
      return s ? s.scrollWidth - s.clientWidth : 0;
    });
    if (wide > 0) bad.push(`${u}: ${wide} pixels stick out`);
    if (!(await p.title()).includes(' · ')) bad.push(u + ' has no title');
  }
  expect(bad).toEqual([]);
  expect(urls.length).toBeGreaterThan(10);
  await w.picture(p, 'narrow');
});
