// Pictures: opened from a text, commented on at a spot, and what the agent reads.
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from 'playwright';
import { expect, test } from 'vitest';
import { png } from './png.ts';
import { SHOWN, useWindow } from './window.ts';

const w = useWindow();
const BOX = [150, 100, 120, 80] as [number, number, number, number]; // in docs/box.png

// draw a frame with the mouse, in fractions of the picture
async function draw(p: Page, [x, y, dx, dy]: number[]) {
  const b = (await p.locator('.stage').boundingBox())!;
  await p.mouse.move(b.x + b.width * x!, b.y + b.height * y!);
  await p.mouse.down();
  await p.mouse.move(b.x + b.width * (x! + dx! / 2), b.y + b.height * y!);
  await p.mouse.move(b.x + b.width * (x! + dx!), b.y + b.height * (y! + dy!));
  await p.mouse.up();
}

test('a frame on a picture, what the agent reads, and a picture that changes', async () => {
  const p = await w.open('/doc/docs/pictures.md');
  await p.locator('figure img').click();
  await p.locator('.stage img').waitFor();
  expect(new URL(p.url()).pathname).toBe('/src/docs/box.png');
  // it is never larger than it is
  await expect
    .poll(async () => (await p.locator('.stage').boundingBox())!.width)
    .toBeLessThanOrEqual(600);

  await draw(p, [0.25, 0.25, 0.2, 0.2]);
  await p.locator('.mark.fresh').waitFor();
  await p.keyboard.type('This box is too bright.');
  await p.reload(); // what is written survives, and so does its frame
  await p.locator('.mark.fresh').waitFor();
  await p.locator('.write .primary', { hasText: 'this spot' }).click();
  await p.locator('.thread.waiting').waitFor();
  await p.locator('.mark:not(.fresh)', { hasText: '1' }).waitFor();
  await w.picture(p, 'picture');

  const [t] = await w.get('/api/threads');
  t.area.forEach((n: number, i: number) =>
    expect(n).toBeCloseTo([0.25, 0.25, 0.2, 0.2][i]!, 1),
  );
  const read = w.cli(['comments', 'pending']);
  expect(read).toContain(`=== ${t.id}  docs/box.png`);
  expect(read).toContain('docs/box.png  (600 x 400)');
  expect(read).toMatch(/the area: from 1[45]\d,\d+ to 2[67]\d,1[78]\d in it/);
  const cut = /cut out: +(.*)/.exec(read)![1]!;
  expect(existsSync(cut)).toBe(true);
  expect(readFileSync(cut).subarray(0, 2)).toEqual(Buffer.from([0xff, 0xd8]));

  // the answer appears beside the picture
  w.cli(['comments', 'reply', t.id], 'It is darker now.');
  await p.getByText('It is darker now.').waitFor();
  writeFileSync(
    join(w.repo, 'docs/box.png'),
    png([600, 400], [40, 60, 110], BOX, [90, 90, 90]),
  );
  await p.getByText('This picture has changed since').waitFor();
  await p.locator('.thread .cutout').waitFor();
  expect(await p.locator('.mark.other').count()).toBe(1);
  expect(w.cli(['comments', 'show', t.id])).toContain('It has changed since');

  // the list of all comments shows what it is on
  await p.goto(w.url('/comments'));
  const list = p.locator(SHOWN, { hasText: 'Ask a general question' });
  await list.locator('.thread .cutout').waitFor();
  await w.picture(p, 'comments');
  await list.locator('.where', { hasText: 'box.png' }).click();
  await p.locator('.stage').waitFor();
});

test('a press makes a small frame, and a comment can be on all of a picture', async () => {
  const p = await w.open('/src/docs/line.svg');
  await p.locator('.stage').click({ position: { x: 5, y: 5 } });
  await p.locator('.mark.fresh').waitFor();
  await p.keyboard.type('Here it begins.');
  await p.keyboard.press('Control+Enter');
  await p.locator('details.thread', { hasText: 'Here it begins.' }).waitFor();
  await p.getByRole('button', { name: 'Comment on all of it' }).click();
  await p.keyboard.type('A fine line.');
  await p.keyboard.press('Control+Enter');
  await p.locator('details.thread', { hasText: 'A fine line.' }).waitFor();
  expect(await p.locator('.mark').count()).toBe(1);
  // an SVG cannot be cut out, so its place is said in percent
  expect(w.cli(['comments', 'pending'])).toMatch(
    /line\.svg\n    the area: \d+ % from the left, \d+ % from the top, 6 % wide, 6 % high\n---/,
  );
  // and it is a source file as well
  await p.getByRole('button', { name: 'Source' }).click();
  await p.locator('.ln', { hasText: 'stroke' }).waitFor();
});
