// Makes a small repository that has one of everything: texts with a milestone, two
// facets, C that clang can read, a ticket with a diary, and an earlier project.
import { execFileSync } from 'node:child_process';
import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { png } from './png.ts';

const settings = `title: Sample
lead: A small kernel, in three steps.
guide: docs/README.md
collections:
  - {name: Labs, one: Lab, files: "labs/[0-9][0-9]-*.md", milestone: lab-, home: true}
  - {name: Additional documents, files: "docs/**/*.md"}
  - {name: Labs on Arm, files: "arm/*.md", facet: arm}
  - {name: Book, files: "book/*.html", about: Chapters in HTML., style: book/book.css}
  - {name: Reports, one: Report, files: "reports/*.md", about: What the work has shown.}
facets: [{id: x86, label: x86}, {id: arm, label: Arm}]
source: {first: [boot]}
earlier: {name: before, path: ../before}
glossary: glossary.yaml
compile_commands: compile_commands.json
names:
  - {files: "**/*.c", use: clang}
  - {files: "**/*.moo", command: [tools/moo-names]}
`;
// "to add" defines, any other "add" uses. It waits for a file, so that a test can see
// the page before and after.
const mooNames = `#!/usr/bin/env python3
import json, os, re, sys, time
paths = sys.stdin.read().split()
while not os.path.exists(".git/moo-may-go"):
    time.sleep(0.02)
for path in paths:
    for n, line in enumerate(open(path), 1):
        for m in re.finditer(r"(to )?\\b(add)\\b", line):
            place = {"path": path, "line": n, "col": m.start(2) + 1}
            what = {"def": "add", "name": "add", "kind": "function"} if m[1] else {"use": "add"}
            print(json.dumps(what | place))
`;
// a chapter that also tries to run something: any of it would be a complaint
const chapter2 = `<article id="ch2">
<h1>Page tables</h1>
<p onclick="console.error('ran')">A loader calls <code>map_image()</code>, see
<a href="#s2-2">faults</a>, <a href="#ch10">chapter 10</a> and <a href="javascript:console.error(1)">nothing</a>.</p>
<script>console.error('ran')</script>
<img src="x.png" onerror="console.error('ran')" alt="no such picture">
<h2 id="s2-1">Entries</h2>
<table><tr><th>Bit</th><th>Name</th></tr><tr><td>0</td><td>present &lt;b&gt;</td></tr></table>
<figure id="f2-1"><svg viewBox="0 0 90 60" aria-label="A box" onload="console.error('ran')"><script>console.error('ran')</script>
<rect class="ink" width="90" height="60"/></svg><figcaption>One box.</figcaption></figure>
${Array.from({ length: 30 }, (_, i) => `<p>Paragraph ${i}.</p>`).join('\n')}
<h2 id="s2-2">Faults</h2>
<pre><code class="language-c">map_image(&amp;image);</code></pre>
</article>
`;
// a chapter of a book for two processors
const chapter3 = `<article id="ch3">
<h1>Registers</h1>
<p>A program has to keep its values somewhere. A register holds one of
<math><msup><mn>2</mn><mn>64</mn></msup></math> values.</p>
<math display="block"><mtable>
<mtr><mtd style="text-align: left"><mi mathcolor="gray">e</mi></mtd><mtd><mo>=</mo></mtd>
<mtd style="text-align: left"><mtext><code>map_image()</code></mtext><mspace width="1em"></mspace><mtext>in kernel_main()</mtext></mtd></mtr>
<mtr><mtd style="text-align: left"><mi>program</mi></mtd><mtd><mo>=</mo></mtd><mtd style="text-align: left"><mi>e</mi></mtd></mtr>
</mtable></math>
<p><math><mpadded voffset="150px" height="0px"><mi>far away</mi></mpadded></math></p>
<h2 id="s3-1">Where the result is</h2>
<!-- x86 -->
<p>On x86 it is in <code>rax</code>.</p>
<!-- arm -->
<p>On Arm it is in <code>x0</code>.</p>
<!-- both -->
<p>It is a number.</p>
<h2 id="s3-2">The first program</h2>
<figure id="f3-1"><pre><code class="language-c">long start(void) {
    /* the sum
       of two */
    long sum = 10 + 32;

    return sum;
}</code></pre><figcaption>Figure 3.1. It calls <code>map_image()</code> later.</figcaption></figure>
<dl><dt><code>(calling-convention of-the-machine)</code></dt>
<dd>says <em>where</em> it is, on machine 2 x86.</dd></dl>
<p>Look at <a href="#s3-1">the result</a> again.</p>
</article>
`;
const imageH = `/* image.h: puts a program's file into memory. */
#pragma once

struct image { const void *file; unsigned long bytes; };
int map(struct image *image, unsigned long at);
int map_image(struct image *image);
`;
const imageC = `/* image.c: see image.h */
#include "image.h"

/* Maps one page. */
int map(struct image *image, unsigned long at) {
    return image->bytes > at;
}
int map_image(struct image *image) {
    int n = 0;
    for (unsigned long at = 0; at < image->bytes; at += 4096)
        n += map(image, at);
    return n;
}
${Array.from({ length: 120 }, (_, i) => `/* line ${i}, so that the file is longer than a window */`).join('\n')}
int last(void) { return 0; }
`;
const mainC = `#include "../boot/image.h"

void kernel_main(void) {
    struct image image = { 0, 8192 };
    map_image(&image);
}
`;
const lab1 = `# Lab 1: Initial boot

In this lab you write a loader. It ends in \`map_image()\`, see \`boot/image.c:8\`.

## Background

The processor reads the first table from \`CR3\`.

<!-- x86 -->

On x86, the firmware has made tables already.

They are kept until \`map()\` replaces them.

<!-- arm -->

On Arm there are two tables.

<!-- both -->

### Address

An address has parts.

### TLB

The TLB keeps translations. ${'It is not told when a table changes. '.repeat(40)}

## Implementation

\`\`\`c
int map(struct image *image, unsigned long at);
\`\`\`

\`\`\`mermaid
graph LR
  loader --> kernel
\`\`\`

### Steps

1. Read the file.
2. Map its pages.
`;
const lab2 = `# Lab 2: Physical memory

A kernel needs memory all the time. It has to pick pages that nobody else uses. If
it picks wrongly, nothing happens at first.

Two owners write into the same page, and the fault appears much later, in a place
that has nothing to do with it.

## Free pages

A list has every free page.
`;
const files: Record<string, string | Buffer> = {
  'repo/.marginalia.yaml': settings,
  'repo/glossary.yaml': `CR3:
  url: "https://example.com/manual.pdf#page=3219"
  from: Sample manual, page 3219
  about: The physical address of the first page table.
`,
  'repo/labs/01-initial-boot.md': lab1,
  'repo/boot/image.h': imageH,
  'repo/boot/image.c': imageC,
  'repo/tools/moo-names': mooNames,
  'repo/farm/sum.moo': 'to add x y\n',
  'repo/farm/main.moo': 'say add 1 2\n',
  'repo/docs/README.md':
    '# How to work\n\nRead the labs in order.\n\nThen build.\n\n## With foo--bar\n\nOne.\n\n## This & that\n\nTwo.\n',
  'repo/docs/pictures.md':
    '# Pictures\n\n![A box on a wall](box.png)\n\nBefore ![small](box.png) and after.\n',
  'repo/docs/box.png': png([600, 400], [40, 60, 110], [150, 100, 120, 80]),
  'repo/docs/line.svg':
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 90 60" width="90" height="60">\n<path d="M0 0L90 60" stroke="red"/>\n</svg>\n',
  'repo/arm/01-start.md': '# Start on Arm\n\nIt begins in EL2.\n',
  'repo/reports/01-first.md': '# The first report\n\nIt worked.\n',
  'repo/book/ch2.html': chapter2,
  'repo/book/ch3.html': chapter3,
  'repo/book/ch10.html':
    '<article id="ch10"><h1>Memory</h1>\n<p>The last chapter.</p>\n<p>It begins like <a href="#f3-1">figure 3.1</a>.</p></article>\n',
  'repo/book/book.css': '.ink { fill: #3366cc }\n',
  'before/loop.c': 'int old_loop(void) {\n    return 1;\n}\n',
};
const TICKET = 'repo/ttmp/2026/01/02/SAMPLE-ONE--a-first-ticket/',
  later: Record<string, string> = {
    'repo/labs/02-physical-memory.md': lab2,
    'repo/nucleus/main.c': mainC,
    [TICKET + 'index.md']:
      '---\nTitle: A first ticket\nTicket: SAMPLE-ONE\nStatus: active\nDocType: index\n' +
      'RelatedFiles:\n  - Path: boot/image.c\n    Note: maps pages\n---\n\n# A first ticket\n',
    [TICKET + 'tasks.md']: '# Tasks\n\n- [x] Begin\n- [ ] Map the `CR3` page\n',
    [TICKET + 'reference/01-diary.md']:
      '---\nTitle: Diary\nTicket: SAMPLE-ONE\nDocType: reference\n---\n\n# Diary\n\n' +
      '## Step 1: Begin\n\nIt was begun.\n\n## Step 2: Map\n\nThis failed at first.\n',
  };

const git = (dir: string, ...words: string[]) =>
  execFileSync(
    'git',
    [
      '-C',
      dir,
      '-c',
      'user.name=T',
      '-c',
      'user.email=t@example.com',
      ...words,
    ],
    { env: { ...process.env, GIT_CONFIG_GLOBAL: '/dev/null' } },
  );
// own: more files, and a script in place of the settings in YAML
export interface Own {
  script?: string;
  files?: Record<string, string>;
}
export function makeRepository({ script, files: more = {} }: Own = {}) {
  const top = mkdtempSync(join(tmpdir(), 'marginalia-')),
    repo = join(top, 'repo'),
    write = (some: Record<string, string | Buffer>) => {
      for (const [p, text] of Object.entries(some)) {
        mkdirSync(dirname(join(top, p)), { recursive: true });
        writeFileSync(join(top, p), text);
      }
    },
    commit = (dir: string, say: string) => {
      git(dir, 'add', '.');
      git(dir, 'commit', '-qm', say);
    };
  write(files);
  if (script) {
    rmSync(join(repo, '.marginalia.yaml'));
    write({ 'repo/.marginalia.js': script });
  }
  chmodSync(join(repo, 'tools/moo-names'), 0o755);
  for (const d of ['before', 'repo']) {
    git(join(top, d), 'init', '-q', '-b', 'main');
    commit(join(top, d), 'Lab 1');
  }
  git(repo, 'tag', 'lab-01');
  write(later);
  write(more);
  write({
    'repo/compile_commands.json': JSON.stringify(
      ['boot/image.c', 'nucleus/main.c'].map(file => ({
        directory: repo,
        file,
        arguments: ['clang', '-std=c11', '-c', file],
      })),
    ),
  });
  commit(repo, 'Lab 2');
  return { top, repo };
}
