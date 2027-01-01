// Racket: a name can have most signs in it, and a call is (f x).
import { expect, test } from 'vitest';
import { useWindow } from './window.ts';

const w = useWindow({
  files: {
    'repo/shop/cart.rkt': `#lang racket
;; What the whole cart costs.
(define (total-of cart)
  (apply + (map item-price cart)))
#| (define (gone) 1) |#
(struct item (price))
`,
    'repo/shop/main.rkt':
      '#lang racket\n(require "cart.rkt")\n(total-of (list (item 3)))\n',
    'repo/book/shop.html':
      '<h1>Carts</h1>\n<p>See <code>total_of</code> or <code>total-of</code>.</p>\n',
    'repo/docs/shop.md': `# The shop

In both languages it is \`total_of\`, and \`empty?\` is nothing of ours.

\`\`\`racket
(define (twice c) ; of a cart
  (total-of (append c c)))
\`\`\`
`,
  },
});

test('from a sentence to the definition, and to its callers', async () => {
  const p = await w.open('/doc/docs/shop.md'),
    link = p.locator('.prose p a', { hasText: 'total_of' });
  await link.waitFor();
  expect(await p.locator('.prose a[data-id]').allTextContents()).toEqual([
    'total_of',
    'total-of',
  ]);
  expect(await p.locator('.prose pre .k').allTextContents()).toEqual([
    'define',
  ]);
  expect(await p.locator('.prose pre .c').allTextContents()).toEqual([
    '; of a cart',
  ]);
  await link.hover();
  const card = p.locator('#card');
  await card.getByText('What the whole cart costs.').waitFor();
  expect(await card.innerText()).toMatch(
    /Defined in\s+shop\/cart.rkt:3\s+Used in\s+main.rkt/,
  );
  await w.picture(p, 'racket');
  await link.click();
  await p.locator('.ln.flash[data-n="3"]').waitFor();
  await p.goto(w.url('/name/shop/cart.rkt/total-of'));
  await p.locator('.name .uses tr').first().waitFor();
  expect(await p.locator('.name .uses').innerText()).toContain(
    '(total-of (list (item 3)))',
  );
  // and back, also from where the text writes it with _. The title leads to the first line
  expect(await p.locator('.page.name').innerText()).toMatch(
    /Explained in\s+The shop 7\s+Carts\s+Found by/,
  );
  // -> and != stay two signs, wherever there is code
  expect(
    await p.locator('#app *, main *').evaluateAll(all =>
      all
        .filter(e => {
          const c = getComputedStyle(e);
          return (
            /^"?Berkeley/.test(c.fontFamily) &&
            c.fontVariantLigatures !== 'none'
          );
        })
        .map(e => e.tagName + '.' + e.className),
    ),
  ).toEqual([]);
});

test('a text in HTML', async () => {
  const p = await w.open('/doc/book/shop.html');
  await p.locator('.prose a[data-id]').first().waitFor();
  expect(await p.locator('.prose a[data-id]').allTextContents()).toEqual([
    'total_of',
    'total-of',
  ]);
});

test('a file', async () => {
  const p = await w.open('/src/shop/cart.rkt');
  await p.locator('a.nm.def', { hasText: 'total-of' }).waitFor();
  expect(await p.locator('.ln .c').allTextContents()).toEqual([
    ';; What the whole cart costs.',
    '#| (define (gone) 1) |#',
  ]);
  expect(await p.locator('a.nm').allTextContents()).toEqual([
    'total-of',
    'item',
  ]);
});
