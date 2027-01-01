// Does the copy of a drawing look like its image? Opens texts with SVG blocks, and compares
// each drawing that has links with the image below it, without the lines under the links.
// Run it in web/, with a server on a clone of a repository:
//   node ../ttmp/…/scripts/02-copy-and-image.mjs http://127.0.0.1:8795 FOLDER-FOR-PICTURES TEXT…
import { createRequire } from 'node:module';
const { chromium } = createRequire(process.cwd() + '/package.json')('playwright');
const [at, out, ...texts] = process.argv.slice(2),
  b = await chromium.launch(),
  judge = await b.newPage();
const differ = (one, two) =>
  judge.evaluate(
    async ([one, two]) => {
      const read = async s => {
        const i = await createImageBitmap(await (await fetch('data:image/png;base64,' + s)).blob()),
          c = new OffscreenCanvas(i.width, i.height).getContext('2d');
        // the two may lie some tenths of a pixel apart; blurred, only real differences remain
        c.filter = 'blur(2px)';
        c.drawImage(i, 0, 0);
        return c.getImageData(0, 0, i.width, i.height);
      };
      const [x, y] = [await read(one), await read(two)];
      if (x.width !== y.width || x.height !== y.height)
        return `another size: ${x.width}x${x.height}, ${y.width}x${y.height}`;
      let n = 0;
      for (let i = 0; i < x.data.length; i += 4)
        if ([0, 1, 2].some(k => Math.abs(x.data[i + k] - y.data[i + k]) > 48)) n++;
      return n / (x.data.length / 4);
    },
    [one, two],
  );
let drawings = 0, linked = 0, links = 0;
const look = async list => {
  const p = await b.newPage({ viewport: { width: 1400, height: 1400 } });
  for (const t of list) {
    await p.goto(at + '/doc/' + encodeURI(t));
    await p.waitForSelector('.prose .blk');
    await p.waitForTimeout(500);
    const all = p.locator('.prose svg-picture');
    drawings += await all.count();
    for (let i = 0; i < (await all.count()); i++) {
      const e = all.nth(i), n = await e.evaluate(e => e.shadowRoot?.querySelector('div')?.shadowRoot.querySelectorAll('a').length ?? 0);
      if (!n) continue;
      linked++;
      links += n;
      await e.evaluate(e => {
        const s = new CSSStyleSheet(), r = e.shadowRoot.querySelector('div').shadowRoot;
        s.replaceSync('a text, text a { text-decoration: none !important }');
        r.adoptedStyleSheets = [...r.adoptedStyleSheets, s];
      });
      const copy = await e.screenshot();
      await e.evaluate(e => e.shadowRoot.replaceChildren(document.createElement('slot')));
      await p.waitForTimeout(60);
      const image = await e.locator('img').screenshot(),
        d = await differ(copy.toString('base64'), image.toString('base64'));
      if (typeof d === 'string' || d > 0.001) {
        console.log(t, i, d);
        const { writeFileSync } = await import('node:fs');
        writeFileSync(`${out}/${linked}-copy.png`, copy);
        writeFileSync(`${out}/${linked}-image.png`, image);
      }
    }
  }
};
await Promise.all([0, 1, 2, 3].map(k => look(texts.filter((_, i) => i % 4 === k))));
console.log({ texts: texts.length, drawings, linked, links });
await b.close();
