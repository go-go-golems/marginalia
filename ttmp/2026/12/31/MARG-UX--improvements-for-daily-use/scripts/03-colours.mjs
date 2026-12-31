// Compares the colours of web/src/text/highlight.ts with TypeScript's own parser, for each token:
//   TS=…/node_modules/typescript/lib/typescript.js node 03-colours.mjs FOLDER…
// The version in web/ has no parser for scripts any more, so TS names one of version 5.
import { createRequire } from 'node:module';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
const top = fileURLToPath(new URL('../../../../../../web/src/text/', import.meta.url));
const { highlight } = await import(top + 'highlight.ts'), { makeWorld } = await import(top + 'world.ts');
const ts = createRequire(import.meta.url)(process.env.TS), K = ts.SyntaxKind;
const world = makeWorld({ milestone: '', glossary: {}, earlier: null, collections: [], facets: [] }, [], [], []);
const CHARS = { '&lt;': '<', '&gt;': '>', '&amp;': '&', '&quot;': '"', '&#39;': "'" };
// the class of each character
const classes = (text, lang) => {
  const out = []; let now = '';
  for (const m of highlight(text, lang, { world }).join('\n').matchAll(/<span class="(\w)">|<\/span>|<[^>]*>|&[#\w]+;|[\s\S]/g))
    if (m[1]) now = m[1];
    else if (m[0] === '</span>') now = '';
    else if (m[0].length > 1 && !CHARS[m[0]]) continue;
    else out.push(now);
  return out;
};
const text = new Set([K.StringLiteral, K.RegularExpressionLiteral, K.NoSubstitutionTemplateLiteral, K.TemplateHead, K.TemplateMiddle, K.TemplateTail]);
let files = 0, tokens = 0, wrong = 0, ms = 0; const some = [];
for (const dir of process.argv.slice(2)) for (const f of readdirSync(dir, { recursive: true })) {
  if (!/\.(m?js|tsx?)$/.test(f) || /node_modules|\.min\.|(^|\/)(dist|vendor)\//.test(f)) continue;
  const s = readFileSync(dir + '/' + f, 'utf8'), from = performance.now();
  const is = classes(s, /tsx?$/.test(f) ? 'ts' : 'js'); ms += performance.now() - from; files++;
  if (is.length !== s.length) throw new Error(`${f}: ${is.length} characters instead of ${s.length}`);
  const src = ts.createSourceFile(f, s, ts.ScriptTarget.Latest, true, f.endsWith('ts') ? ts.ScriptKind.TS : ts.ScriptKind.TSX);
  const walk = n => {
    if (n.kind === K.JsxText) return;
    if (n.getChildCount()) return n.getChildren().forEach(walk);
    const a = n.getStart(), b = n.getEnd(); if (a === b) return;
    tokens++;
    const want = text.has(n.kind), got = is.slice(a, b);
    if (want ? got.some(c => c !== 's' && c !== '') || !got.includes('s') : got.includes('s')) {
      wrong++; some.push(`${f}:${src.getLineAndCharacterOfPosition(a).line + 1} ${s.slice(a, b).slice(0, 50).split('\n')[0]}`);
    }
  };
  walk(src);
}
console.log({ files, tokens, 'with a wrong colour': wrong, 'milliseconds': Math.round(ms) });
console.log(some.slice(0, 8).join('\n'));
