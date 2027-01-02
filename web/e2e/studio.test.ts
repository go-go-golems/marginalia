// An art direction studio: what one sees of it while its artists work, and comments on
// their pictures, their words and their papers.
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { SHOWN, useWindow } from './window.ts';

const w = useWindow({ studio: true });
const address = (p: Page) => decodeURI(p.url().replace(w.url(''), ''));
const stage = (p: Page) => p.locator('.stage img').first().getAttribute('src');
async function draw(p: Page, [x, y, dx, dy]: number[]) {
  const b = (await p.locator('.stage').boundingBox())!;
  await p.mouse.move(b.x + b.width * x!, b.y + b.height * y!);
  await p.mouse.down();
  await p.mouse.move(b.x + b.width * (x! + dx!), b.y + b.height * (y! + dy!));
  await p.mouse.up();
}

test('from what happens now to one view in all rounds', async () => {
  const p = await w.open('/');
  await p.locator('.bar a', { hasText: 'Studio' }).click();
  const page = p.locator(SHOWN);
  // the artist of the fixture was last seen in 1970
  await page.locator('.card', { hasText: 'Low mist' }).waitFor();
  expect(await page.locator('.card .wait').textContent()).toContain(
    'Last picture',
  );
  await w.picture(p, 'studio');
  await page.locator('nav a', { hasText: 'Works' }).click();
  await page.locator('.switch button', { hasText: 'Taken' }).click();
  expect(await page.locator('.card').count()).toBe(1);
  await page.locator('.card').click();

  await p.locator('.stage img').waitFor();
  expect(address(p)).toBe('/studio/work/evening');
  expect(await stage(p)).toBe('/gallery/evening/5001-r2-2175.jpg');
  await p.getByRole('link', { name: '2290:-90' }).first().click();
  expect(await stage(p)).toBe('/gallery/evening/5002-r2-2290_-90.jpg');
  expect(address(p)).toBe('/studio/work/evening#p-5002-r2-2290_-90.jpg');
  await p.keyboard.press('ArrowLeft'); // the round before it, from the same place
  expect(await stage(p)).toBe('/gallery/evening/2002-r1-2290_-90.jpg');
  await p.locator('.round', { hasText: 'The slot is narrow now.' }).waitFor();
  await p.keyboard.press('Shift+ArrowLeft'); // another picture of this round
  expect(await stage(p)).toBe('/gallery/evening/2001-r1-2175.jpg');
  await p.goBack();
  expect(await stage(p)).toBe('/gallery/evening/2002-r1-2290_-90.jpg');

  await p.getByLabel('Compare with another round').selectOption('Round 2');
  await p.locator('.stage .before').waitFor();
  await p.getByLabel('How much of each picture is shown').fill('30');
  expect(await p.locator('.stage .edge').getAttribute('style')).toContain(
    '30%',
  );
  await w.picture(p, 'work');
});

test('a comment on a picture goes to the art director, and stays with the view', async () => {
  const p = await w.open('/studio/picture/evening/2001-r1-2175.jpg');
  await p.locator('.stage img').waitFor();
  await draw(p, [0.25, 0.25, 0.25, 0.25]);
  await p.keyboard.type('Much too bright.');
  await p.keyboard.press('Control+Enter');
  await p
    .locator('.numbered details.thread', { hasText: 'Much too' })
    .waitFor();
  const [t] = await w.get('/api/threads'),
    read = w.cli(['comments', 'pending']);
  expect(read).toContain(
    `=== ${t.id}  The last sun on the bones: 2175, round 1\n` +
      '    page:     /studio/picture/evening/2001-r1-2175.jpg\n' +
      '    work:     evening\n',
  );
  expect(read).toMatch(
    /picture: +\/.*\/art\/gallery\/evening\/2001-r1-2175\.jpg {2}\(300 x 200\)/,
  );
  expect(read).toMatch(
    /the area: from 7\d,(49|50|51) to 1[45]\d,(99|10\d) in it/,
  );
  expect(read).toMatch(/cut out: +\/.*\.jpg/);

  // the next round shows that something was said here
  await p.keyboard.press('Escape');
  await p.locator('.strip a').nth(1).click();
  await p.locator('.mark.other').waitFor();
  await p.locator('.row', { hasText: 'Much too bright.' }).click();
  expect(await stage(p)).toBe('/gallery/evening/2001-r1-2175.jpg');
  await p.locator('.thread.flash').waitFor();

  w.cli(['comments', 'reply', t.id], 'I have told the artist.');
  await p.getByText('I have told the artist.').waitFor();
  // from the list of all comments one comes back to it
  await p.goto(w.url('/comments'));
  await p.locator(`${SHOWN} .where`, { hasText: '2175, round 1' }).click();
  await p.locator('.stage').waitFor();
  expect(address(p)).toBe('/studio/work/evening#t-' + t.id);
});

test('two spots of a picture and a round are finished first, and sent together', async () => {
  const p = await w.open('/studio/work/mist'),
    LATER = 'Control+Shift+Enter',
    before = (await w.get('/api/threads')).length;
  await p.locator('.stage img').waitFor();
  const shown = await stage(p);
  await draw(p, [0.1, 0.1, 0.2, 0.2]);
  await p.keyboard.type('Too dark here.');
  await p.keyboard.press(LATER);
  await p.locator('.thread.later', { hasText: 'Too dark here.' }).waitFor();
  await draw(p, [0.6, 0.5, 0.2, 0.2]);
  await p.keyboard.type('And here.');
  await p.keyboard.press(LATER);
  await p.locator('.thread.later', { hasText: 'And here.' }).waitFor();
  expect(await p.locator('.stage .mark.fresh b').allInnerTexts()).toEqual([
    '1',
    '2',
  ]);
  const second = p.locator('.numbered', { hasText: 'And here.' });
  expect(await second.locator('> b').innerText()).toBe('2');

  await p.getByRole('button', { name: 'Comment on all of this work' }).click();
  await p.keyboard.type('Otherwise good.');
  await p.keyboard.press(LATER);
  await p.locator('.thread.later', { hasText: 'Otherwise good.' }).waitFor();
  await p.reload();
  await p.locator('.thread.later').nth(2).waitFor();
  expect(await stage(p)).toBe(shown);
  await w.picture(p, 'later-studio');
  expect(await w.get('/api/threads')).toHaveLength(before);
  await p.locator('.unsent button').click();
  await p.locator('.numbered details.thread').nth(1).waitFor();
  await p.locator('.unsent').waitFor({ state: 'detached' });
  const all = (await w.get('/api/threads')) as {
    area: number[] | null;
    messages: { text: string }[];
  }[];
  const at = (words: string) =>
    all.find(t => t.messages[0]!.text === words)!.area;
  expect(all).toHaveLength(before + 3);
  expect(at('Too dark here.')![0]).toBeCloseTo(0.1, 1);
  expect(at('And here.')![0]).toBeCloseTo(0.6, 1);
  expect(at('Otherwise good.')).toBeFalsy();
});

test('words of a round, a paper, and all of a work', async () => {
  const p = await w.open('/studio/round/evening/2');
  const words = p.locator('.round .say', { hasText: 'most beautiful' });
  await words.locator('p').selectText();
  await words.locator('p').click({ button: 'right' });
  await p.locator('.menu button', { hasText: 'Comment on “The' }).click();
  await p.keyboard.type('I agree.');
  await p.keyboard.press('Control+Enter');
  await p.locator('.round details.thread', { hasText: 'I agree.' }).waitFor();
  await p.getByRole('button', { name: 'Comment on all of this work' }).click();
  await p.keyboard.type('A good evening.');
  await p.keyboard.press('Control+Enter');
  await p.locator('details.thread', { hasText: 'A good evening.' }).waitFor();

  await p.getByRole('link', { name: 'Brief' }).click();
  const line = p.locator(SHOWN + ' .blk', { hasText: 'Only the bones' });
  await line.hover();
  await line.locator('.add').click();
  await p.keyboard.type('And the pool?');
  await p.reload(); // the draft is still at its line
  await p.locator('.write textarea').press('Control+Enter');
  await p.locator('details.thread', { hasText: 'And the pool?' }).waitFor();
  await p.locator('figcaption', { hasText: 'was.jpg' }).waitFor();
  await w.picture(p, 'paper');

  const read = w.cli(['comments', 'pending']);
  expect(read).toContain('The last sun on the bones: round 2\n');
  expect(read).toContain('--- on the words: The most beautiful one so far.');
  expect(read).toContain('The last sun on the bones: Brief:5-5');
  expect(read).toContain('>    5 | Only the bones have sun.');
});

test('the page follows the artist, but not away from what one writes', async () => {
  const p = await w.open('/studio/work/mist');
  await p.locator('.stage img').waitFor();
  w.desk.round('mist', 2, '190', 'The mist is lower.');
  await p.locator('.round', { hasText: 'The mist is lower.' }).waitFor();
  expect(await stage(p)).toContain('-r2-190.jpg');
  await draw(p, [0.1, 0.1, 0.3, 0.3]);
  await p.keyboard.type('More of th');
  w.desk.round('mist', 3, '190', 'And softer.');
  await p.locator('.row', { hasText: 'And softer.' }).waitFor();
  expect(await stage(p)).toContain('-r2-190.jpg');
  await p.keyboard.type('is.');
  expect(await p.locator('.write textarea').inputValue()).toBe('More of this.');

  await p.goto(w.url('/studio'));
  await p.locator('.card', { hasText: 'just now' }).waitFor();
  w.desk.run("UPDATE person SET works = 0, ended = 1 WHERE id = 'mist'");
  await p.locator('.lead', { hasText: 'Nobody is at work.' }).waitFor();
  await p
    .locator('section', { hasText: 'Waiting for the art director' })
    .locator('.card', { hasText: 'Low mist' })
    .waitFor();
});

test('a new round leaves alone what one writes about a round, and an answer', async () => {
  const p = await w.open('/studio/work/mist');
  await p.locator('.stage img').waitFor();
  w.desk.round('mist', 5, '190', 'Thinner now.');
  await p.locator('.round', { hasText: 'Thinner now.' }).waitFor();
  await p.getByRole('button', { name: 'Comment on this round' }).click();
  await p.keyboard.type('Too th');
  w.desk.round('mist', 6, '190', 'Thicker again.');
  await p.locator('.row', { hasText: 'Thicker again.' }).waitFor();
  await p.keyboard.type('in.');
  expect(await p.locator('.write textarea').inputValue()).toBe('Too thin.');
  expect(await stage(p)).toContain('-r5-190.jpg');
  await p.keyboard.press('Control+Enter');

  // nothing is being written any more, so the page follows again
  await p.locator('.round', { hasText: 'Thicker again.' }).waitFor();
  await p.getByRole('button', { name: 'Comment on this round' }).click();
  await p.keyboard.type('Better.');
  await p.keyboard.press('Control+Enter');
  const said = p.locator('.round details.thread', { hasText: 'Better.' });
  await said.getByRole('button', { name: 'Reply' }).click();
  await p.keyboard.type('Much bet');
  w.desk.round('mist', 7, '190', 'The last one.');
  await p.locator('.row', { hasText: 'The last one.' }).waitFor();
  await p.keyboard.type('ter.');
  expect(await said.locator('textarea').inputValue()).toBe('Much better.');
});

test('what happens before the page listens is not missed', async () => {
  const p = await w.open('/');
  let listen = () => {};
  const held = new Promise<void>(go => (listen = go));
  await p.route('**/api/events', async r => {
    await held;
    await r.continue();
  });
  await p.goto(w.url('/studio/work/mist'));
  await p.locator('.stage img').waitFor();
  w.desk.round('mist', 9, '190', 'Nobody has heard of this.');
  listen();
  await p.locator('.round', { hasText: 'Nobody has heard of this.' }).waitFor();
});
