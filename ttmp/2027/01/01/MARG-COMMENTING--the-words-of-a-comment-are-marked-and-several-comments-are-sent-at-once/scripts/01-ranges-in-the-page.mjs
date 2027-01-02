// What a selection over two paragraphs gives today, whether a Range on some words survives
// what the page does to its text, and whether the browser draws a highlight on words that
// go through links and code. Run it in web/, with a program that has the page inside:
//   MARGINALIA=…/marginalia node ../ttmp/…/scripts/01-ranges-in-the-page.mjs
import { execFileSync, spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
const { chromium } = createRequire(process.cwd() + '/package.json')('playwright');

const top = mkdtempSync(join(tmpdir(), 'ranges-')), repo = join(top, 'repo'),
  env = { ...process.env, HOME: top, XDG_CACHE_HOME: join(top, 'c'), XDG_CONFIG_HOME: join(top, 'f') },
  git = (...a) => execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...a], { cwd: repo }),
  text = `# A text

The reader and the writer. Here the reader waits for \`start()\` in [the file](../a.py), and the reader goes on.

A second paragraph with the reader.

\`\`\`py
x = start()
y = start()
\`\`\`
`;
mkdirSync(join(repo, 'docs'), { recursive: true });
writeFileSync(join(repo, 'docs/a.md'), text);
writeFileSync(join(repo, 'a.py'), 'def start():\n    """Begins."""\n    return start, start\n');
git('init', '-q', '.'); git('add', '.'); git('commit', '-qm', 'one');
const port = 20000 + (process.pid % 20000), at = `http://127.0.0.1:${port}`,
  server = spawn(process.env.MARGINALIA, ['serve', '--port', String(port)], { cwd: repo, env, stdio: 'ignore' });
for (let i = 0; i < 100 && !(await fetch(at + '/api/config').catch(() => null))?.ok; i++) await new Promise(f => setTimeout(f, 100));
const b = await chromium.launch(), p = await b.newPage({ viewport: { width: 1200, height: 800 } });
await p.goto(at + '/doc/docs/a.md');
await p.locator('.blk.p').nth(1).waitFor();

// 1: two paragraphs, as textMenu.ts takes them
console.log('1 two paragraphs:', JSON.stringify(await p.evaluate(() => {
  const [a, b] = document.querySelectorAll('.blk.p'), r = document.createRange();
  r.selectNodeContents(a); const from = r.toString().slice(-12);
  r.selectNodeContents(b); return [from, r.toString().slice(0, 20)];
})));

// 2: a range that lives through changes
const mark = () => p.evaluate(() => {
  const w = document.createTreeWalker(document.querySelector('.blk.p'), NodeFilter.SHOW_TEXT);
  let n = w.nextNode(); while (!n.data.includes('The reader')) n = w.nextNode();
  const r = (window.r = document.createRange()); r.setStart(n, 4); r.setEnd(n, 10); window.node = n;
});
const now = what => p.evaluate(what => [what, JSON.stringify(String(window.r)), 'the same text node: ' + window.node.isConnected].join(' | '), what).then(s => console.log('2', s));
await mark(); await now('before');
await p.locator('.blk.p').first().locator('.add').click({ force: true });
await p.keyboard.type('Why?'); await now('while a comment is written');
await p.keyboard.press('Control+Enter'); await p.locator('.thread.waiting').waitFor(); await now('after it was sent');
await p.locator('.thread summary').click(); await now('after the comment was folded');
await p.locator('h1, .blk.h1').first().click(); await now('after a press on the heading');
writeFileSync(join(repo, 'docs/a.md'), text.replace('A second paragraph', 'Another paragraph'));
await p.getByText('Another paragraph').waitFor(); await now('after another paragraph has changed');
writeFileSync(join(repo, 'a.py'), 'def start():\n    """Begins it."""\n    return start, start\n');
await p.waitForTimeout(2500); await now('after a name has changed');
writeFileSync(join(repo, 'docs/a.md'), text.replace('goes on', 'goes away'));
await p.getByText('goes away').waitFor(); await now('after its own paragraph has changed');

// 3: a highlight through a link and code, and how many boxes the range has
await p.addStyleTag({ content: '::highlight(try) { background: rgb(255, 0, 255); }' });
await p.evaluate(() => {
  const e = document.querySelector('.blk.p'), t = [], w = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
  while (w.nextNode()) if (!w.currentNode.parentElement.closest('.add')) t.push(w.currentNode);
  const r = document.createRange(); r.setStart(t[0], 30); r.setEnd(t.at(-1), 8);
  CSS.highlights.set('try', new Highlight(r));
});
const shot = await p.locator('.blk.p').first().screenshot({ path: process.env.PICTURE });
console.log('3 the picture has', shot.length, 'bytes; words in the code and in the link are in the range:', await p.evaluate(() => { const r = [...CSS.highlights.get('try')][0]; return String(r); }));
await b.close(); server.kill(); rmSync(top, { recursive: true, force: true });
