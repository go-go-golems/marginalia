// Two people in one text: names, what each may change, and where the other is.
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const w = useWindow();
const enter = async (width: number) => {
  const p = await w.open('/lab/02-physical-memory', {
    viewport: { width, height: 800 },
  });
  await p.locator('.blk h2').first().waitFor();
  return p;
};
async function write(p: Page, text: string, name?: string) {
  const k = p.locator('.blk.p').first();
  await k.hover();
  await k.locator('.add').click();
  if (name) await p.locator('.write .name').fill(name);
  await p.locator('.write textarea').fill(text);
  await p.locator('.write .primary').click();
  await p.locator('.msg', { hasText: text }).waitFor();
}

test('names, and who may change what', async () => {
  const [a, b] = [await enter(1300), await enter(700)];
  await write(a, 'Is this from Ann?', 'Ann');
  const there = b.locator('.msg', { hasText: 'Is this from Ann?' }),
    here = a.locator('.msg', { hasText: 'Is this from Ann?' });
  await there.waitFor();
  expect(await there.innerText()).toMatch(/^Ann /);
  expect(await there.locator('.edit').count()).toBe(0);
  expect(await here.innerText()).toMatch(/^You /);
  expect(await here.locator('.edit').count()).toBe(1);

  // the name, by the circle at the top
  await b.locator('#people .me').click();
  await b.keyboard.type('  Bob   B. '); // the field has the keyboard
  const dots = b.locator('.menu.who .colours .face');
  expect(
    await dots.evaluateAll(es =>
      es.map(
        e =>
          getComputedStyle(e).borderTopWidth + (e as HTMLElement).offsetWidth,
      ),
    ),
  ).toEqual(Array(8).fill('2px22'));
  await dots.nth(3).click();
  await b.locator('.menu.who .primary').click();
  await b.locator('#people .me[title="You are Bob B."]').waitFor();
  await write(b, 'And this from Bob?');
  await a.locator('.msg', { hasText: /^Bob B\. / }).waitFor();

  // nobody else is called LLM
  await b.locator('#people .me').click();
  await b.locator('.menu.who .field').fill('llm');
  await b.locator('.menu.who .primary').click();
  await b.locator('.menu.who [role="alert"]').waitFor();
  expect(w.complaints.splice(0).join()).toMatch(/status of 400/);
  await b.keyboard.press('Escape');

  // among people the LLM is not asked, until somebody writes @llm
  const talk = b.locator('.thread', { hasText: 'And this from Bob?' }),
    same = a.locator('.thread', { hasText: 'And this from Bob?' }),
    ask = talk.locator('.ask input');
  await talk.getByText('Reply', { exact: true }).click();
  expect(await ask.isChecked()).toBe(true);
  await talk.locator('.write button', { hasText: 'Cancel' }).click();
  await talk.locator('.edit').click();
  await ask.uncheck();
  await talk.locator('.write .primary').click();
  await talk.getByText('LLM is not asked').waitFor();
  await same.getByText('LLM is not asked').waitFor();
  expect(await same.locator('.stat.wait').count()).toBe(0);
  await talk.getByText('Reply', { exact: true }).click();
  expect(await ask.isChecked()).toBe(false);
  await talk
    .locator('.write textarea')
    .pressSequentially('What do you say, @llm');
  expect([await ask.isChecked(), await ask.isDisabled()]).toEqual([true, true]);
  await talk.locator('.write .primary').click();
  await same.getByText('Waiting for an answer').waitFor();

  // a link from another site leads to the same person
  const c = await b.context().newPage();
  await c.route('http://other.example/', r =>
    r.fulfill({
      contentType: 'text/html',
      body: `<a href="${w.url('/')}">go</a>`,
    }),
  );
  await c.goto('http://other.example/');
  await c.click('a');
  await c.locator('#people .me[title="You are Bob B."]').waitFor();
  // a closed page says goodbye, a closed context does not
  await Promise.all([a, b, c].map(p => p.close()));
});

const spotOf = (p: Page, text: string) =>
  p.locator('.blk.p', { hasText: 'Two owners write' }).evaluate((e, text) => {
    const all = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
    while (all.nextNode()) {
      const n = all.currentNode as Text,
        i = n.data.indexOf(text);
      if (i < 0) continue;
      const r = document.createRange();
      r.setStart(n, i);
      r.setEnd(n, i + text.length);
      const b = r.getBoundingClientRect();
      return { x: b.left, y: b.top, h: b.height, w: b.width };
    }
    throw new Error('no such words: ' + text);
  }, text);

test('where the other points, and what is selected there', async () => {
  const [a, b] = [await enter(1300), await enter(700)];
  // whoever was here in the test before may take a while to be gone. They have names, so
  // first this one has to be there: otherwise two can be somebody else
  const faces = a.locator('#people .face');
  await a.locator('#people .face[title^="Guest is reading 02-phys"]').waitFor();
  await expect.poll(() => faces.count(), { timeout: 20000 }).toBe(2);
  const from = await spotOf(b, 'owners');
  await b.mouse.move(from.x + 1, from.y + from.h / 2);
  const flag = a.locator('.flag');
  await flag.waitFor();
  const want = await spotOf(a, 'owners');
  await expect
    .poll(async () => {
      const got = (await flag.boundingBox())!;
      return Math.hypot(got.x - want.x, got.y - want.y); // it glides there
    })
    .toBeLessThan(5);
  const to = await spotOf(b, 'same page');
  await b.mouse.down();
  await b.mouse.move(to.x + to.w, to.y + to.h / 2, { steps: 5 });
  await b.mouse.up();
  const seen = () =>
    a.evaluate(() =>
      [...CSS.highlights]
        .flatMap(([, h]) => [...h])
        .map(r => String(r).replace(/\s+/g, ' '))
        .join(),
    );
  await expect.poll(seen).toMatch(/^owners .*page$/);
  await w.picture(a, 'people');
  await b.close();
  await flag.waitFor({ state: 'detached' });
  expect(await a.locator('#people .face').count()).toBe(1);
});
