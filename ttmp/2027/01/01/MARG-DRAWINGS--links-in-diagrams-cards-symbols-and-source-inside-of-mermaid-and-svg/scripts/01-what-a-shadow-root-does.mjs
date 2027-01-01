// Which facts about a shadow root the design depends on. Run it in web/:
//   node ../ttmp/…/scripts/01-what-a-shadow-root-does.mjs
import { createRequire } from 'node:module';
const { chromium } = createRequire(process.cwd() + '/package.json')('playwright');
const b = await chromium.launch(),
  p = await b.newPage({ viewport: { width: 600, height: 400 } });
await p.setContent(`<style>.box { fill: rgb(1, 2, 3) } p { margin: 20px }</style>
<p class="box">text</p><div id="light"></div><x-d id="host" style="--ink: red"></x-d>`);
await p.evaluate(() => {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 60" width="200" height="60">
    <rect class="box" id="r" width="200" height="60"/><a id="a" href="/x"><text x="10" y="30">Draw</text></a>
    <rect class="far" x="0" y="0" width="5" height="5"/></svg>`,
    css = `:root { --own: rgb(0, 128, 0) } .box { fill: var(--own) } p { color: rgb(9, 9, 9) } .far { position: fixed }`;
  document.querySelector('#light').innerHTML = svg.replace('<rect', `<style>${css}</style><rect`);
  const host = document.querySelector('#host'), root = host.attachShadow({ mode: 'open' });
  root.innerHTML = svg;
  const own = new CSSStyleSheet(), page = new CSSStyleSheet();
  own.replaceSync(css.replaceAll(':root', ':host > svg') + '@import url(/other.css);');
  page.replaceSync(':host { all: initial; display: block; contain: content }');
  root.adoptedStyleSheets = [page, own];
  window.seen = [];
  document.addEventListener('pointerover', e => seen.push(['document', e.target.id || e.target.tagName, e.composedPath()[0].id].join(' ')));
  root.addEventListener('pointerover', e => seen.push('root ' + e.target.id));
  document.addEventListener('click', e => { seen.push('click ' + e.composedPath()[0].tagName + ' ' + e.target.id); e.preventDefault(); });
});
const fill = s => p.evaluate(s => getComputedStyle(s()).fill, s),
  get = f => p.evaluate(f);
console.log('a style of the drawing in the page colours the text of the page:', await get(() => getComputedStyle(document.querySelector('p')).color));
console.log('the same drawing in a shadow root has its own colour:', await get(() => getComputedStyle(document.querySelector('#host').shadowRoot.querySelector('#r')).fill));
console.log('ids in the page:', await get(() => document.querySelectorAll('#r').length), '(one is in the light)');
const at = await p.locator('#host').boundingBox();
await p.mouse.move(at.x + 150, at.y + 50); await p.mouse.move(at.x + 20, at.y + 27); await p.mouse.move(at.x + 150, at.y + 50);
await p.mouse.click(at.x + 20, at.y + 27);
console.log((await get(() => seen)).join('\n'));
console.log('address after the click:', p.url());
await b.close();
