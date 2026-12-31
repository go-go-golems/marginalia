// Compares a rule for the highlighter with TypeScript's own parser:
//   TS=…/node_modules/typescript/lib/typescript.js node 01-regular-expressions.mjs FOLDER…
// The version in web/ has no parser for scripts any more, so TS names one of version 5.
import { createRequire } from 'node:module';
import { readFileSync, readdirSync } from 'node:fs';
const ts = createRequire(import.meta.url)(process.env.TS);
const NUM = /\b0[xX][0-9a-fA-F]+\b|\b\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?\b/y, ID = /[A-Za-z_$][\w$]*/y,
  STR = /"(?:\\[\s\S]|[^"\\\n])*"|'(?:\\[\s\S]|[^'\\\n])*'/y, COMMENT = /\/\*[\s\S]*?(?:\*\/|$)|\/\/[^\n]*/y,
  TPL = /`(?:\\[\s\S]|[^`\\])*`/y,
  RE = /(?<=(?:^|[=(,:;!&|?{[+*%~^-]|=>|\b(?:return|typeof|case|in|of|delete|void|throw|else|do|await|yield))\s*)\/(?![*/])(?:\\.|\[(?:\\.|[^\]\\\n])*\]|[^/\\\n[])+\/[a-z]*/y;
const scan = (s, rules) => {
  const out = []; let i = 0;
  while (i < s.length) {
    let hit;
    for (const [k, r] of rules) { r.lastIndex = i; const m = r.exec(s); if (m) { hit = [k, i, m[0]]; break; } }
    if (hit) { out.push(hit); i += hit[2].length; } else i++;
  }
  return out;
};
const old = [['c', COMMENT], ['s', TPL], ['s', STR], ['n', NUM], ['i', ID]], now = [['c', COMMENT], ['r', RE], ...old.slice(1)];
let files = 0, real = 0, found = 0, wrong = 0, before = 0, after = 0, nested = 0; const missed = [], bad = [];
for (const dir of process.argv.slice(2)) for (const f of readdirSync(dir, { recursive: true })) {
  if (!/\.(m?js|tsx?)$/.test(f) || /node_modules|\.min\./.test(f)) continue;
  const text = readFileSync(dir + '/' + f, 'utf8'); files++;
  const src = ts.createSourceFile(f, text, ts.ScriptTarget.Latest, true, f.endsWith('x') ? ts.ScriptKind.TSX : f.endsWith('ts') ? ts.ScriptKind.TS : ts.ScriptKind.JS);
  const res = new Set(), strs = new Set();
  let deep = 0;
  const walk = n => {
    if (n.kind === ts.SyntaxKind.RegularExpressionLiteral) res.add(n.getStart());
    if (ts.isStringLiteral(n)) strs.add(n.getStart());
    const t = ts.isTemplateExpression(n);
    if (t && deep) nested++;
    deep += t; ts.forEachChild(n, walk); deep -= t;
  };
  walk(src);
  const a = scan(text, old), b = scan(text, now), isIn = (l, k) => new Set(l.filter(x => x[0] === k).map(x => x[1]));
  const r = isIn(b, 'r'); real += res.size;
  for (const p of res) r.has(p) ? found++ : missed.push(f + ':' + text.slice(p, p + 40).split('\n')[0]);
  for (const p of r) if (!res.has(p)) { wrong++; bad.push(f + ':' + text.slice(p, p + 40).split('\n')[0]); }
  const broken = l => { const s = isIn(l, 's'); let n = 0; for (const p of strs) if (!s.has(p)) n++; return n; };
  before += broken(a); after += broken(b);
}
console.log({ files, 'regular expressions': real, found, 'wrongly taken for one': wrong, 'strings not seen, today': before, 'and with the rule': after, 'templates in templates': nested });
console.log('missed', missed.slice(0, 6), 'wrong', bad.slice(0, 6));
const line = "const m = /^([\\w!#$%&'*+.^`|~-]+): (.*)$/.exec(l);\nif (!m) throw new Error(\"none\");";
for (const [n, l] of [['today', scan(line, old)], ['with the rule', scan(line, now)]]) console.log(n, l.filter(x => x[0] !== 'i').map(x => x[0] + ' ' + JSON.stringify(x[2].slice(0, 44))));
