import { describe, expect, it } from 'vitest';
import type { Brief, Config, TextList } from '../api/types.ts';
import { labelRefs } from './drawing.ts';
import { highlight } from './highlight.ts';
import { blockHTML, blocks, oneLine, rich } from './markdown.ts';
import references from './references.json';
import { slug } from './html.ts';
import { FILE, pick, spelled } from './links.ts';
import { target } from './target.ts';
import { type Context, makeWorld, srcURL } from './world.ts';

const manual = (about: string, more = {}) => ({
  url: 'https://manual.example/' + about,
  about,
  from: 'Manual',
  ...more,
});
const config = {
  title: 'T',
  lead: '',
  guide: '',
  source: { first: [], apart: [] },
  facets: [{ id: 'arm', label: 'Arm' }],
  earlier: { name: 'devloop' },
  milestone: 'lab-',
  collections: [],
  studio: false,
  pages: [],
  cards: [],
  docs: [],
  problems: [],
  glossary: {
    CR2: manual('cr2'),
    CR3: manual('cr3'),
    EFER: manual('efer'),
    ESR_EL1: manual('esr', { also: ['esr_el1', 'ESR'] }),
    TTBR1_EL1: manual('ttbr1', { also: ['ttbr1_el1', 'TTBR1'] }),
    VBAR_EL1: manual('vbar', { also: ['vbar_el1', 'VBAR'] }),
    cli: manual('cli', { instruction: true }),
    hlt: manual('hlt', { instruction: true }),
  },
} satisfies Config;
const text = (path: string, n: number) => ({
  slug: path.split('/').pop()!.replace(/\.md$/, ''),
  n,
  path,
  title: path,
  about: '',
  date: '',
  tag: '',
  words: 0,
});
const list = {
  files: '',
  about: '',
  facet: '',
  home: false,
  address: '',
  below: '',
};
const lists: TextList[] = [
  {
    ...list,
    name: 'Labs',
    one: 'Lab',
    milestone: 'lab-',
    texts: [text('handbook/01-one.md', 1)],
  },
  {
    ...list,
    name: 'Reports',
    one: 'Report',
    milestone: '',
    texts: [text('reports/02-a-kernel-stops.md', 2)],
  },
];
const world = makeWorld(
  config,
  [
    'boot/image.c',
    'boot/image.h',
    'boot/uefi/main.c',
    'nucleus/main.c',
    'handbook/README.md',
    'handbook/01-one.md',
    'reports/02-a-kernel-stops.md',
    'docs/a.png',
    'tools/ask-qemu',
    'README.md',
  ],
  ['devloop/loader.c', 'devloop/kernel/main.c', 'devloop/build.sh'],
  lists,
);
type More = Omit<Context, 'world'>;
const one = (s: string, more: More = {}) =>
  blocks(s, ['arm'])
    .map(b => blockHTML(b, { world, ...more }))
    .join('');
const to = (s: string, more: More) =>
  [...one(s, more).matchAll(/href="([^"]*)"[^>]*>([^<]*)/g)]
    .map(m => m[2] + ' ' + m[1])
    .join(' | ');
const regs = (h: string) =>
  [...h.matchAll(/data-reg="(\w+)"/g)].map(m => m[1]).join(' ');
const regsIn = (s: string, lang: string) =>
  regs(highlight(s, lang, { world, path: 'boot/image.c' }).join(''));

describe('where references lead, as pkg/links says it too', () => {
  const all = references,
    w = makeWorld(
      { ...config, earlier: { name: all.earlier.name } },
      all.files,
      all.earlier.files,
      [],
    ),
    said = (x: object) => JSON.stringify(x);
  it.each(all.pick.map(x => [said(x), x] as const))('%s', (_, x) => {
    expect(pick(x.written, { world: w, path: x.in }, !!x.old)).toBe(x.leads);
  });
  it.each(all.words.map(x => [said(x), x] as const))('%s', (_, x) => {
    const ctx = { world: w, path: x.in };
    expect(
      [...x.written.matchAll(FILE)]
        .map(m => pick(m[1]!, ctx, false))
        .filter(Boolean)
        .join(' '),
    ).toBe(x.leads);
  });
  it.each(all.target.map(x => [said(x), x] as const))('%s', (_, x) => {
    const [p = '', hash] = x.leads.split('#');
    expect(target(x.written, { world: w, path: x.in })).toEqual(
      p ? { in: srcURL(w, p) + (hash ? '#' + hash : '') } : null,
    );
  });
  it('makes places of headings', () => {
    for (const x of all.slug) expect(slug(x.written)).toBe(x.leads);
    for (const x of all.spelled) {
      const own = Object.fromEntries(
        x.in.split('|').flatMap(w => (w ? [[w, { to: '/x', rule: 'x' }]] : [])),
      );
      expect(
        [...x.written.matchAll(spelled(own))].join('|'),
        JSON.stringify(x),
      ).toBe(x.leads);
    }
  });
});

describe('HTML that the server has written', () => {
  const html = (s: string, kind: 'p' | 'h1' = 'p') =>
    blockHTML(
      { kind, a: 1, b: 1, text: '', html: s },
      { world, path: 'README.md' },
    );
  it('keeps its elements and gets our links', () => {
    expect(html('<p>a &lt;b&gt; <code>boot/image.c:8</code></p>')).toMatch(
      /^<p>a &lt;b&gt; <code><a [^>]*href="\/src\/boot\/image\.c[^"]*"[^>]*>boot\/image\.c:8<\/a><\/code><\/p>$/,
    );
    expect(html('Page <i>tables</i>', 'h1')).toBe(
      '<h1>Page <i>tables</i></h1>',
    );
  });
  it('has no link in a link, and none to a script', () => {
    expect(
      html('<p><a href="https://a.example/?a=1&amp;b">boot/image.c</a></p>'),
    ).toMatch(
      /^<p><a [^>]*href="https:\/\/a\.example\/\?a=1&amp;b"[^>]*>boot\/image\.c<\/a><\/p>$/,
    );
    expect(html('<p><a href="javascript:x()">y</a></p>')).toBe('<p>y</p>');
  });
  it('looks for names in the code of a formula only', () => {
    const math = (s: string) => html(`<p><math><mtext>${s}</mtext></math></p>`);
    expect(math('boot/image.c')).toBe(
      '<p><math><mtext>boot/image.c</mtext></math></p>',
    );
    expect(math('<code>boot/image.c</code>')).toContain('<code><a ');
    expect(html('<p><math><mi>x</mi></math> boot/image.c</p>')).toContain(
      '<a ',
    );
  });
  it('shows pictures of the repository and drawings only', () => {
    expect(
      html('<p><img src="https://a.example/x.png" alt="a &#34;b&#34;"></p>'),
    ).not.toContain('<img');
    expect(
      html(
        '<figure><img src="data:image/svg+xml,%3Csvg/%3E" alt="A"></figure>',
      ),
    ).toBe(
      '<figure><svg-picture><img src="data:image/svg+xml,%3Csvg/%3E" alt="A"></svg-picture></figure>',
    );
  });
});

describe('labels of a diagram', () => {
  const name = (w: string): Brief => ({
      id: 'boot/image.c/' + w,
      name: w,
      kind: 'function',
      path: 'boot/image.c',
      line: 3,
    }),
    words = ['map_image', 'showCard', 'start', 'Start', 'IO'],
    meaning = Object.fromEntries(words.map(w => [w, name(w)])),
    linked = (s: string, own?: Context['own']) =>
      labelRefs(s, { world, meaning, own }, false).map(r =>
        s.slice(r.from, r.to),
      );
  it('are read as a sentence, or as a name if they can be nothing else', () => {
    expect(linked('map_image')).toEqual(['map_image']);
    expect(linked('  showCard\n')).toEqual(['showCard']);
    for (const s of ['start', 'Start', 'IO', 'the map_image of a page'])
      expect(linked(s)).toEqual([]);
    expect(linked('Start(), then showCard()')).toEqual(['Start', 'showCard']);
    expect(linked('reads boot/image.c:3')).toEqual(['boot/image.c:3']);
  });
  it('have the links of a script', () => {
    const own = { 'GOJA-7': { to: '/ticket/GOJA-7', rule: 'ticket' } };
    expect(linked('as in GOJA-7', own)).toEqual(['GOJA-7']);
  });
});

describe('Markdown', () => {
  it('has one link where a rule of the script covers several others', () => {
    const own = { 'see boot/image.c or boot/image.h': { to: '/x', rule: 'x' } };
    expect(
      to('Now see boot/image.c or boot/image.h and README.md', { own }),
    ).toBe('see boot/image.c or boot/image.h /x | README.md /doc/README.md');
  });
  it('has callouts and quotes', () => {
    expect(one('> [!summary]\n> a')).toBe(
      '<details class="callout" open><summary>Summary</summary><p>a</p></details>',
    );
    expect(one('> a')).toBe('<blockquote><p>a</p></blockquote>');
  });
  it('has bold, italics and code in a line', () => {
    expect(one('a **b `c` d** and *it* 2*3*4')).toBe(
      '<p>a <b>b <code>c</code> d</b> and <i>it</i> 2*3*4</p>',
    );
    expect(oneLine('1. A *b*', { world })).toBe('1. A <i>b</i>');
  });
  it('shows pictures and drawings', () => {
    expect(one('![A page, `ec`](docs/a.png)', { path: 'README.md' })).toBe(
      '<figure><a href="/src/docs/a.png" data-in><img src="/picture/docs/a.png" alt="A page, `ec`" loading="lazy"></a><figcaption>A page, <code>ec</code></figcaption></figure>',
    );
    expect(one('```mermaid Who asks *whom*\nA->>B: <b>\n```')).toBe(
      '<figure class="drawn"><mermaid-picture><pre>A-&gt;&gt;B: &lt;b&gt;</pre></mermaid-picture><figcaption>Who asks <i>whom</i></figcaption></figure>',
    );
    expect(
      one('```svg\n<svg xmlns="http://www.w3.org/2000/svg" onload="x"/>\n```'),
    ).toBe(
      '<figure class="drawn"><svg-picture><img src="data:image/svg+xml,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20onload%3D%22x%22%2F%3E" alt="A drawing"></svg-picture></figure>',
    );
  });
  it('says what an image needs, if the drawing does not', () => {
    const drawn = (s: string) =>
      decodeURIComponent(
        /svg\+xml,([^"]*)/.exec(one('```svg\n' + s + '\n```'))![1]!,
      );
    expect(drawn('<svg viewBox="0 0 9 9"><a xlink:href="x"/></svg>')).toBe(
      '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 9 9"><a xlink:href="x"/></svg>',
    );
    const whole =
      '<svg\n xmlns="http://www.w3.org/2000/svg"><use href="#a"/></svg>';
    expect(drawn(whole)).toBe(whole);
  });
  it('shows code with a ` in it, if there are more around it', () => {
    const code = (x: string) => `<p>a <code>${x}</code> b</p>`;
    expect(one('a ```` ```svg ```` b')).toBe(code('```svg'));
    expect(one('a `` ` `` b')).toBe(code('`'));
    expect(one('a ``[x](`y`)`` b')).toBe(code('[x](`y`)'));
    expect(one('a `![x](y)` b')).toBe(code('![x](y)'));
    expect(one('a `` b')).toBe('<p>a `` b</p>');
  });
  it('shows a block of code with a block in it', () => {
    expect(one('````md\n```c\nx\n```\n````')).toBe(
      '<pre><code>```c\nx\n```</code></pre>',
    );
  });
  it('has lists in lists, and tasks', () => {
    expect(one('- a\n  - b\n  - c\n- [x] d <!-- t:1 -->\n\n3. z')).toBe(
      '<ul><li>a<ul><li>b</li><li>c</li></ul></li><li class="task done">d</li></ul><ol start="3"><li>z</li></ol>',
    );
    expect(one('Together\n571. It fits.')).toBe(
      '<p>Together 571. It fits.</p>',
    );
  });
  it('has tables', () => {
    expect(one('| a | b |\n|---|---:|\n| `x|y` | 2 |')).toBe(
      '<div class="tw"><table><thead><tr><th>a</th><th class="num">b</th></tr></thead><tbody><tr><td><code>x|y</code></td><td class="num">2</td></tr></tbody></table></div>',
    );
  });
  it('knows the lines of a block, and its facet', () => {
    expect(blocks('---\nA: b\n---\n\n# T', [])[0]!.a).toBe(5);
    expect(
      blocks('a\n\n<!-- arm -->\n\nb\n\n```\nc\n```\n\n<!-- both -->\nd', [
        'arm',
      ])
        .map(b => b.kind + (b.only ? ':' + b.only : ''))
        .join(' '),
    ).toBe('p p:arm code:arm p');
  });
  it('keeps the lines of a comment', () => {
    expect(
      rich('a\nb:\n| x | y |\n|---|---|\n| **1** | 2 |\nc\n1. d\n2. e', {
        world,
      }),
    ).toBe(
      '<p>a\nb:</p><div class="tw"><table><thead><tr><th>x</th><th>y</th></tr></thead><tbody><tr><td><b>1</b></td><td>2</td></tr></tbody></table></div><p>c</p><ol><li>d</li><li>e</li></ol>',
    );
  });
});

describe('nothing in a text becomes HTML or a script', () => {
  it.each([
    ['[x](javascript:alert)', '<p>x</p>'],
    ['[x](JavaScript:alert)', '<p>x</p>'],
    ['[x](data:text/html,a)', '<p>x</p>'],
    ['[x](//a.b/c)', '<p>x</p>'],
    ['[x](/\\a.b/c)', '<p>x</p>'],
    [
      '<img src=x onerror=alert(1)> [<b>](https://a.b/"onx="1)',
      '<p>&lt;img src=x onerror=alert(1)&gt; <a href="https://a.b/&quot;onx=&quot;1" target="_blank" rel="noopener noreferrer">&lt;b&gt;</a></p>',
    ],
    [
      '[x](/a"onmouseover="b)',
      '<p><a href="/a&quot;onmouseover=&quot;b" data-in>x</a></p>',
    ],
    ['\u00010\u0002 `<i>`', '<p>0 <code>&lt;i&gt;</code></p>'],
  ])('%s', (text, html) => expect(one(text)).toBe(html));
  it('in a comment of a source file', () => {
    expect(highlight('/* </span><script> */', 'c', { world })[0]).toBe(
      '<span class="c">/* &lt;/span&gt;&lt;script&gt; */</span>',
    );
  });
});

describe('the colours of source', () => {
  // each piece with its class before it: k:const s:"a"
  const colours = (s: string, lang: string) =>
    highlight(s, lang, { world })
      .join('\n')
      .match(/<span class="\w">.*?<\/span>/g)!
      .map(x => x.replace(/<span class="(\w)">(.*)<\/span>/, '$1:$2'))
      .join(' ')
      .replaceAll('&quot;', '"')
      .replaceAll('&#39;', "'")
      .replaceAll('&amp;', '&');
  it('a pattern with quotes in it', () => {
    expect(colours('const m = /^[`"\'/]+$/i.exec(a);\nreturn "b"', 'ts')).toBe(
      'k:const s:/^[`"\'/]+$/i k:return s:"b"',
    );
  });
  it.each([
    ['a / b / c', 'k:if'],
    ['f(a) / 2 / n[0] / 3', 'k:if n:2 n:0 n:3'],
    ['i++ / 2 / 3', 'k:if n:2 n:3'],
    ['"a" / 2 / 3', 'k:if s:"a" n:2 n:3'],
    ['x => /a/', 'k:if s:/a/'],
    ['typeof /a/g', 'k:if k:typeof s:/a/g'],
    ['a = 1 // b/c', 'k:if n:1 c:// b/c'],
  ])('/ divides or begins a pattern: %s', (s, is) =>
    expect(colours('if ' + s, 'js')).toBe(is),
  );
  it('code in a template, and a template in that', () => {
    expect(colours('`a ${f({ b: `c ${1} d` })} \\` $ e` + "g"', 'ts')).toBe(
      's:`a ${ s:`c ${ n:1 s:} d` s:} \\` $ e` s:"g"',
    );
  });
  it('a template over several lines, and one without an end', () => {
    expect(colours('`a\nb ${1}\nc`; 2', 'js')).toBe(
      's:`a s:b ${ n:1 s:} s:c` n:2',
    );
    expect(colours('1; `a ${', 'js')).toBe('n:1 s:`a ${');
    expect(colours('1; `a \\', 'js')).toBe('n:1 s:`a \\');
  });
  it('C++', () => {
    expect(
      colours(
        '#include <map>\nconstexpr auto n = 1\'000; // a\nR"x(a")" )x" "b"',
        'cpp',
      ),
    ).toBe(
      'p:#include &lt;map&gt; k:constexpr t:auto n:1\'000 c:// a s:R"x(a")" )x" s:"b"',
    );
  });
  it.each([
    ['(define (f-1 x) 1/2) ; a "b"', 'k:define n:1/2 c:; a "b"'],
    ["(for/list ([x '(a 'b)]) (1+ -3.5))", "k:for/list s:'b n:-3.5"],
    ['#| a #| b |# c |# 1 #| d', 'c:#| a #| b |# c |# n:1 c:#| d'],
    [
      '#lang racket\n(f #:key #t #\\( #rx"(" x.1)',
      'p:#lang racket p:#:key n:#t s:#\\( s:#rx"("',
    ],
    ['(let-values (if? not-if) "a\n")', 'k:let-values s:"a s:"'],
  ])('Racket: %s', (s, is) => expect(colours(s, 'racket')).toBe(is));
});

const map: Brief = {
    id: 'boot/image.c/map',
    name: 'map',
    path: 'boot/image.c',
    line: 91,
    kind: 'function',
  },
  info: Brief = {
    id: 'boot/image.h/info',
    name: 'info',
    path: 'boot/image.h',
    line: 5,
    kind: 'type',
  },
  lab = { path: 'handbook/01-one.md', at: 'lab-01', meaning: { map, info } };
describe('files, lines and names become links', () => {
  it('lines', () => {
    expect(to('in `boot/image.c:90–95,99`.', { path: 'x.md' })).toBe(
      'boot/image.c:90–95 /src/boot/image.c#L90-95 | 99 /src/boot/image.c#L99',
    );
  });
  it('names, as of the milestone', () => {
    expect(to('`map()` or `map`, a map, map() and struct info', lab)).toBe(
      [
        'map /src/boot/image.c?at=lab-01#L91',
        'map /src/boot/image.c?at=lab-01#L91',
        'map /src/boot/image.c?at=lab-01#L91',
        'struct info /src/boot/image.h?at=lab-01#L5',
      ].join(' | '),
    );
  });
  it('links that a text has itself', () => {
    expect(
      to(
        'see [one](01-one.md#a-part), [two](../README.md) and `tools/ask-qemu`',
        {
          path: 'handbook/README.md',
        },
      ),
    ).toBe(
      'one /lab/01-one#a-part | two /doc/README.md | tools/ask-qemu /src/tools/ask-qemu',
    );
    expect(one('at http://a.b/c. So')).toBe(
      '<p>at <a href="http://a.b/c" target="_blank" rel="noopener noreferrer">http://a.b/c</a>. So</p>',
    );
    expect(to('http://127.0.0.1:8767/lab/01-one', {})).toContain(
      ' /lab/01-one',
    );
    expect(to('http://localhost:3000/a', {})).toContain(
      'http://localhost:3000/a',
    );
  });
  it('notes of Obsidian', () => {
    expect(
      one(
        '[[REPORT - X - A kernel stops]], [[A kernel stops|this *one*]], [[B|b]]',
      ),
    ).toBe(
      '<p><a href="/doc/reports/02-a-kernel-stops.md" data-in>A kernel stops</a>, <a href="/doc/reports/02-a-kernel-stops.md" data-in>this *one*</a>, b</p>',
    );
  });
  it('code in a text, with the place that it is from', () => {
    expect(to('```c boot/image.h:5\nmap(1);\n```', lab)).toBe(
      'boot/image.h:5 /src/boot/image.h?at=lab-01#L5 | map /src/boot/image.c?at=lab-01#L91',
    );
  });
  it('names of Racket, which have most signs in them', () => {
    const rkt = (name: string, kind: Brief['kind']): Brief => ({
        ...map,
        id: 'a.rkt/' + name,
        path: 'a.rkt',
        name,
        kind,
      }),
      meaning = {
        map,
        'map-all': rkt('map-all', 'function'),
        map_two: rkt('map-two', 'function'),
        'empty?': rkt('empty?', 'variable'),
        cart: rkt('cart', 'variable'),
      },
      names = (s: string) =>
        to(s, { ...lab, meaning })
          .split(' | ')
          .map(x => x.split(' ')[0]);
    expect(names('`(map-all (map_two x) cart)` and `map-all`')).toEqual([
      'map-all',
      'map_two',
      'map-all',
    ]);
    // a word alone, a name in C that is not called there, and no code at all
    expect(names('`cart`, `empty?`, `(map x)`, (map-all x)')).toEqual(['']);
    expect(
      names('```racket\n(map-all map_two x-map-all)\n(cart)\n```'),
    ).toEqual(['map-all', 'map_two', 'cart']);
  });
  it('a name that is a part of a word in Racket', () => {
    const h = (lang: string) =>
      highlight(
        '(c:map 1 x)',
        lang,
        { world, path: 'a.rkt' },
        { links: [[1, 4, 0, 0]], names: [map] },
      )[0]!.replace(/<a [^>]*>/g, '<a>');
    expect(h('racket')).toBe('(<a>c:map</a> <span class="n">1</span> x)');
    expect(h('c')).toContain('c:<a>map</a>');
  });
  it('the earlier project, if the text speaks of it', () => {
    // two of our files are called main.c: then no guess, but devloop has only one
    expect(to('`main.c:3`', { path: 'x.md' })).toBe('');
    expect(
      to("devloop's `main.c:3`, `loader.c:329–433`", { path: 'x.md' }),
    ).toBe(
      'main.c:3 /src/devloop/kernel/main.c#L3 | loader.c:329–433 /src/devloop/loader.c#L329-433',
    );
    expect(to('`book/kern/devloop/build.sh:70`', { path: 'x.md' })).toBe(
      'book/kern/devloop/build.sh:70 /src/devloop/build.sh#L70',
    );
  });
  it('in source, where the server says', () => {
    const h = highlight(
      '#include "image.h"\nint map(int a);',
      'c',
      { world, path: 'boot/a.c' },
      { links: [[2, 5, 0, 1]], names: [map] },
    );
    expect(h[0]).toBe(
      '<span class="p">#include</span> <span class="s"><a data-in href="/src/boot/image.h">&quot;image.h&quot;</a></span>',
    );
    expect(h[1]).toContain(
      '<a class="nm function def" data-id="boot/image.c/map" href="/src/boot/image.c#L91">map</a>',
    );
  });
});

describe('words of the glossary lead to a manual', () => {
  it('in a text', () => {
    expect(regs(one('CR3, TTBR1, `cli; hlt`, hlt, `EFER`'))).toBe(
      'CR3 TTBR1_EL1 cli hlt EFER',
    );
    expect(regs(one('[CR3](https://example.org) and XCR3, `at`'))).toBe('');
  });
  it('in source', () => {
    expect(regsIn('a:\tcli\n\tmov %rax, %cr3\n\tmsr vbar_el1, x0', 'asm')).toBe(
      'cli CR3 VBAR_EL1',
    );
    expect(
      regsIn(
        '__asm__ volatile("mov %0, %%cr2; hlt"); f("cli"); READ(esr_el1, x);',
        'c',
      ),
    ).toBe('CR2 hlt ESR_EL1');
  });
});
