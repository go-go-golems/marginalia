// 03-compare-text.mjs — formats every document and source file of Glimmung OS with
// the old text.js and with the new code, and shows where the HTML differs:
//   node scripts/03-compare-text.mjs [GLIMMUNG-OS] [SERVER]
// The new server gives both the same answers, so that only the formatting is compared.
import { homedir } from 'node:os';
import { join } from 'node:path';

const root = process.argv[2] ?? join(homedir(), 'code/wesen/go-go-golems/glimmung-os'),
  AT = process.argv[3] ?? 'http://127.0.0.1:8768',
  src = join(import.meta.dirname, '../../../../../../web/src/text'),
  old = await import(join(root, 'reader/text.js')),
  md = await import(join(src, 'markdown.ts')),
  hl = await import(join(src, 'highlight.ts')),
  { makeWorld, Files } = await import(join(src, 'world.ts'));
const get = u => fetch(AT + u).then(r => r.json());
const [config, state, work, earlier] = await Promise.all(
  ['config', 'state?base=HEAD', 'work', 'old'].map(x => get('/api/' + x)),
);
const tagged = {};
for (const t of state.tags) {
  const files = await get('/api/files?at=' + t);
  old.known.tagged[t] = files;
  tagged[t] = new Files(files);
}
old.known.files = state.files;
old.known.old = earlier;
const world = makeWorld(config, state.files, earlier, work.collections),
  facets = config.facets.map(f => f.id);
let same = 0,
  tOld = 0,
  tNew = 0;
const differ = [],
  timed = f => {
    const t = performance.now();
    return [f(), performance.now() - t];
  };
const some = [
  ...state.files,
  ...earlier.filter(p => !p.includes('/vendor/')),
].filter(p => /\.(md|c|h|S|ld|sh|py|m?js|css|html)$/.test(p));
for (const path of some) {
  const f = await get('/api/file?path=' + encodeURIComponent(path)),
    isDoc = path.endsWith('.md') && !path.startsWith(old.OLD);
  const a = { path, at: isDoc ? f.tag : f.at, meaning: f.meaning, old: f.old, files: isDoc ? tagged[f.tag] : undefined },
    [was, t1] = timed(() =>
      isDoc
        ? old.blocks(f.text).map(b => old.blockHTML(b, a))
        : old.highlight(f.text, old.langOf(path, f.text), a, f),
    ),
    [now, t2] = timed(() =>
      isDoc
        ? md.blocks(f.text, facets).map(b => md.blockHTML(b, { world, ...a }))
        : hl.highlight(f.text, hl.langOf(path, f.text), { world, ...a }, f),
    );
  tOld += t1;
  tNew += t2;
  let n = 0;
  for (let i = 0; i < Math.max(was.length, now.length); i++)
    if (was[i] === now[i]) same++;
    else differ.push([path, i, was[i], now[i]]), n++;
}
for (const [p, i, a = '', b = ''] of differ.slice(0, +(process.env.SHOW ?? 25))) {
  let k = 0;
  while (k < a.length && a[k] === b[k]) k++;
  console.log(`${p} ${i + 1}\n  old ${a.slice(Math.max(0, k - 30), k + 110)}\n  new ${b.slice(Math.max(0, k - 30), k + 110)}`);
}
console.log(
  `${some.length} files, ${same} lines and blocks the same, ${differ.length} differ.` +
    ` Old ${Math.round(tOld)} ms, new ${Math.round(tNew)} ms`,
);
