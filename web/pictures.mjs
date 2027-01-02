// Takes the pictures of the README. It writes comments, so give it copies of two
// repositories, each with a server that runs there. Glimmung OS has the source, the people
// and the picture, and Marginalia itself the diagram, the search and the tickets:
//   node pictures.mjs http://127.0.0.1:8770 COPY-OF-GLIMMUNG-OS ../docs/images
//   node pictures.mjs http://127.0.0.1:8771 COPY-OF-MARGINALIA ../docs/images own
// MARGINALIA names another program than dist/marginalia.
import { execFileSync } from 'node:child_process';
import { join, resolve } from 'node:path';
import { chromium } from 'playwright';

const [at, cwd, to, own] = process.argv.slice(2),
  program =
    process.env.MARGINALIA ??
    resolve(import.meta.dirname, '../dist/marginalia'),
  run = (words, input) =>
    execFileSync(program, words, { cwd, input, encoding: 'utf8' }),
  browser = await chromium.launch();

async function person(width, height, more = {}) {
  const c = await browser.newContext({
      viewport: { width, height },
      deviceScaleFactor: 1.5,
      ...more,
    }),
    p = await c.newPage();
  p.setDefaultTimeout(8000);
  p.on('pageerror', e => console.log('error:', e.message));
  return p;
}
async function save(p, name) {
  await p.waitForTimeout(700); // what moves has arrived
  await p.screenshot({ path: join(to, name + '.png') });
  console.log(name);
}
async function call(p, name) {
  await p.locator('#people .me').click();
  await p.locator('.menu.who .field').fill(name);
  await p.locator('.menu.who .primary').click();
  await p.locator(`#people .me[title="You are ${name}"]`).waitFor();
}
const line = (p, n) => p.locator(`.view.file:not(.off) .ln[data-n="${n}"]`);

async function ofAnother() {
  // a text, its source, a question and the answer
  const ann = await person(1440, 860);
  await ann.goto(at + '/lab/01-initial-boot');
  await ann.locator('.blk.p').first().waitFor();
  await call(ann, 'Ann');
  await ann.locator('.prose a[href*="image.c"]').first().click();
  await line(ann, 1).waitFor();
  await ann.goto(at + '/src/boot/image.c');
  await ann.locator('.dtab[data-key*="at=lab-01"] .lbl').focus();
  await ann.keyboard.press('Delete'); // the link led to the state of lab 1
  await line(ann, 80).waitFor();
  await line(ann, 80).locator('.no').click();
  await ann
    .locator('.write textarea')
    .fill(
      'What does `map()` do if a part of the file is empty? It gets 0 bytes then.',
    );
  await ann.locator('.write .primary').click();
  await ann.locator('.thread.waiting').waitFor();
  const [asked] = JSON.parse(run(['comments', 'list', '--format', 'json']));
  run(
    ['comments', 'reply', asked.id],
    'Nothing: the loop ends before its first step. `map_image()` calls it once for each part, see boot/image.c:112.',
  );
  await ann.getByText('ends before its first step').waitFor();
  await line(ann, 70).evaluate(e => e.scrollIntoView({ block: 'start' }));
  await ann.mouse.move(700, 850);
  await save(ann, 'lab-and-source');

  // a name
  const card = await person(1100, 700);
  await card.goto(at + '/src/boot/image.c#L112');
  await line(card, 112).waitFor();
  await line(card, 110).evaluate(e => e.scrollIntoView({ block: 'start' }));
  await line(card, 112).locator('.nm', { hasText: /^map$/ }).click();
  await card.locator('#card').waitFor();
  await save(card, 'name');

  // two people: one selects, the other sees it
  const bob = await person(900, 700);
  for (const p of [bob, card]) {
    await p.goto(at + '/lab/02-physical-memory');
    await p.locator('.blk.p').first().waitFor();
  }
  await call(bob, 'Bob');
  await call(card, 'Eve');
  const words = bob.locator('.blk.p').first();
  await words.hover();
  await words.locator('.add').click();
  await bob
    .locator('.write textarea')
    .fill('Does the firmware need its memory again later?');
  const ask = bob.locator('.write .ask input');
  if (await ask.isChecked()) await ask.uncheck();
  await bob.locator('.write .primary').click();
  await card.locator('.msg', { hasText: 'Does the firmware' }).waitFor();
  const next = await bob.locator('.blk.p').nth(1).boundingBox();
  await bob.mouse.move(next.x + 40, next.y + 14);
  await bob.mouse.down();
  await bob.mouse.move(next.x + 420, next.y + 14, { steps: 8 });
  await bob.mouse.up();
  await card.locator('.flag').first().waitFor();
  await save(card, 'people');

  // a place in a picture
  const eye = await person(1100, 880);
  await eye.goto(at + '/src/handbook/pictures/09-held.png');
  await eye.locator('.stage img').waitFor();
  await eye.waitForTimeout(300); // the picture has its size
  const frame = await eye.locator('.stage').boundingBox(),
    go = (x, y) =>
      eye.mouse.move(frame.x + frame.width * x, frame.y + frame.height * y, {
        steps: 4,
      });
  await go(0.515, 0.23);
  await eye.mouse.down();
  await go(0.985, 0.375);
  await eye.mouse.up();
  await eye
    .locator('.write textarea')
    .fill('Which of these has called which? The list should say so.');
  await eye.locator('.write .primary').click();
  await eye.locator('.thread.waiting').waitFor();
  await save(eye, 'picture');
}

async function ofOurs() {
  // the parts of the program, and the card of one
  const ann = await person(1100, 700);
  await ann.goto(at + '/doc/README.md#development');
  const box = ann.locator('mermaid-picture a', { hasText: 'names.go' });
  await box.waitFor();
  await ann
    .locator('mermaid-picture')
    .evaluate(e => e.scrollIntoView({ block: 'start' }));
  await ann.waitForTimeout(500);
  const { x, y, width, height } = await box.boundingBox();
  await ann.mouse.move(x + width / 2, y + height / 2, { steps: 4 });
  await ann.locator('#card').waitFor();
  await save(ann, 'diagram');

  await ann.mouse.move(5, 690);
  await ann.keyboard.press('Control+k');
  await ann.keyboard.type('packs');
  await ann.waitForTimeout(900);
  await save(ann, 'search');

  // two comments that are finished and not sent
  const eve = await person(1100, 760);
  await eve.goto(at + '/doc/README.md#privacy-and-the-network');
  const later = async (block, words, text) => {
    const b = eve.locator('.blk.p', { hasText: block }).first();
    await b.evaluate((e, words) => {
      const t = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
      while (t.nextNode()) {
        const i = t.currentNode.data.indexOf(words);
        if (i < 0) continue;
        getSelection().setBaseAndExtent(
          t.currentNode,
          i,
          t.currentNode,
          i + words.length,
        );
        const r = getSelection().getRangeAt(0).getBoundingClientRect(),
          at = { clientX: r.x + 5, clientY: r.y + 5, bubbles: true };
        t.currentNode.parentElement.dispatchEvent(
          new MouseEvent('contextmenu', { ...at, cancelable: true }),
        );
        return;
      }
      throw new Error('not in the text: ' + words);
    }, words);
    await eve
      .locator('.menu button', { hasText: 'Comment on' })
      .first()
      .click();
    await eve.keyboard.type(text);
    await eve.keyboard.press('Control+Shift+Enter');
    await eve.locator('.thread.later', { hasText: text }).waitFor();
  };
  await later(
    'There is no password',
    'other computers',
    'Does this include telephones?',
  );
  await later(
    'Comments and notes are in',
    'the only copy',
    'Then the program should make a backup by itself.',
  );
  await eve
    .locator('.prose h2', { hasText: 'Privacy and the network' })
    .evaluate(e => e.scrollIntoView({ block: 'start' }));
  await eve.locator('.thread.later').first().hover();
  await save(eve, 'later');

  // the work, in the dark
  const dark = await person(1100, 620, { colorScheme: 'dark' });
  await dark.goto(at + '/tickets');
  await dark.locator('.page details summary').first().click();
  const list = dark.locator('#tree [data-part="Tickets"]');
  await list.locator('summary').first().click();
  await list.locator('details summary').first().click();
  await list.locator('[data-ticket]', { hasText: 'MARG-PACKS' }).hover();
  await dark.locator('#card').waitFor();
  await save(dark, 'tickets');
}

await (own ? ofOurs() : ofAnother());
await browser.close();
