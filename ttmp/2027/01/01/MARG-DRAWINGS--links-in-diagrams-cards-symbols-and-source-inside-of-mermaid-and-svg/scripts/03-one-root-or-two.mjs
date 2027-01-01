// Can the style sheet of a drawing leave its frame, with one shadow root and with two?
// Run it in web/: node ../ttmp/…/scripts/03-one-root-or-two.mjs
import { createRequire } from 'node:module';
const { chromium } = createRequire(process.cwd() + '/package.json')('playwright');
const b = await chromium.launch(), p = await b.newPage({ viewport: { width: 800, height: 600 } });
await p.setContent('<p>before</p><x-one></x-one><x-two></x-two>');
console.log(await p.evaluate(() => {
  const sheet = s => { const c = new CSSStyleSheet(); c.replaceSync(s); return c; },
    frame = sheet(':host { all: initial; display: block; contain: content }'),
    hostile = sheet(':host { position: fixed !important; inset: 0 !important; contain: none !important; width: auto !important; height: auto !important }'),
    svg = '<svg viewBox="0 0 100 20" width="100" height="20"><rect width="100" height="20"/></svg>',
    size = e => { const r = e.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round).join(' '); },
    out = {};
  const one = document.querySelector('x-one'), a = one.attachShadow({ mode: 'open' });
  a.innerHTML = svg; a.adoptedStyleSheets = [frame];
  out['one root'] = size(one); a.adoptedStyleSheets = [frame, hostile]; out['one root, hostile'] = size(one);
  a.adoptedStyleSheets = [frame];
  const two = document.querySelector('x-two'), o = two.attachShadow({ mode: 'open' }), d = document.createElement('div'), i = d.attachShadow({ mode: 'open' });
  o.adoptedStyleSheets = [frame]; o.append(d); i.innerHTML = svg;
  out['two roots'] = size(two); i.adoptedStyleSheets = [hostile]; out['two roots, hostile'] = size(two);
  out['the inner element then'] = size(d);
  out['what lies at the top of the page'] = document.elementFromPoint(20, 25).localName;
  return out;
}));
await b.close();
