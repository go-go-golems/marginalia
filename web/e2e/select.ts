// Selecting words as a person does, and reading which ones the browser marks.
import type { Locator, Page } from 'playwright';

// Selects the nth place of some words in an element, or from there to the end of other
// words, and opens the menu of the right button on them.
export async function select(
  where: Locator,
  words: string,
  { nth = 1, to = '' } = {},
) {
  await where.first().waitFor();
  await where
    .first()
    .evaluate(e => e.scrollIntoView({ block: 'center', behavior: 'instant' }));
  const at = await where.evaluateAll(
    (all, [words, nth, to]) => {
      const nodes: [Text, number][] = [];
      let text = '';
      for (const e of all) {
        const w = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
        while (w.nextNode()) {
          const t = w.currentNode as Text;
          if (t.parentElement!.closest('button, .thread')) continue;
          nodes.push([t, text.length]);
          text += t.data;
        }
      }
      let from = -1;
      for (let i = 0; i < nth; i++) from = text.indexOf(words, from + 1);
      const end = to ? text.indexOf(to, from) + to.length : from + words.length;
      if (from < 0 || end < from) throw new Error('not there: ' + words);
      const a = nodes.findLast(x => x[1] <= from)!,
        b = nodes.findLast(x => x[1] < end)!;
      getSelection()!.setBaseAndExtent(a[0], from - a[1], b[0], end - b[1]);
      const r = getSelection()!.getRangeAt(0).getClientRects()[0]!;
      return [r.x + r.width / 2, r.y + r.height / 2] as const;
    },
    [words, nth, to] as const,
  );
  await where.page().mouse.click(at[0], at[1], { button: 'right' });
  await where.page().locator('.menu button').first().waitFor();
}
export const choose = (p: Page, name: string) =>
  p.locator('.menu button', { hasText: name }).click();

// the marked words, each with the letters in front of it
export const marks = (p: Page) =>
  p.evaluate(() => {
    const out: string[] = [];
    for (const how of ['said', 'noted', 'near'])
      for (const r of CSS.highlights.get(how) ?? []) {
        const before = document.createRange(),
          e = r.startContainer.parentElement!.closest('.blk, .tx, .cl, .say')!;
        before.setStart(e, 0);
        before.setEnd(r.startContainer, r.startOffset);
        out.push(
          `${how}: ${before.toString().replace(/\s+/g, ' ').slice(-12).trimStart()}[${r.toString().replace(/\s+/g, ' ')}]`,
        );
      }
    return out;
  });
