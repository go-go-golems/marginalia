// Whether an editor with the output of "marginalia types" accepts the examples of the
// help page, and marks what is wrong. pkg/script/types_test.go keeps the file up to date.
import { execFileSync } from 'node:child_process';
import {
  copyFileSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterAll, beforeAll, expect, test } from 'vitest';

const pkg = join(import.meta.dirname, '../../pkg');
let folder = '';
beforeAll(() => {
  folder = mkdtempSync(join(tmpdir(), 'marginalia-types-'));
  copyFileSync(
    join(pkg, 'script/testdata/marginalia.d.ts'),
    join(folder, 'marginalia.d.ts'),
  );
});
afterAll(() => rmSync(folder, { recursive: true }));

// what TypeScript says about scripts, each as "number of the script:line: message"
function check(scripts: string[]): string[] {
  const names = scripts.map((s, i) => {
    writeFileSync(
      join(folder, `${i}.js`),
      `// @ts-check\n/// <reference path="./marginalia.d.ts" />\n${s}`,
    );
    return `${i}.js`;
  });
  try {
    execFileSync(
      join(import.meta.dirname, '../node_modules/.bin/tsc'),
      // as VS Code does it for a file without a project
      ['--noEmit', '--allowJs', '--strict', '--noImplicitAny', 'false']
        .concat(['--ignoreConfig', '--types', ''])
        .concat(['--target', 'esnext', '--module', 'preserve'])
        .concat(names),
      { cwd: folder, encoding: 'utf8' },
    );
    return [];
  } catch (e) {
    return (e as { stdout: string }).stdout
      .split('\n')
      .filter(l => /^\S/.test(l))
      .map(l =>
        l.replace(
          /^(\d+)\.js\((\d+),\d+\): error TS\d+/,
          (_, n: string, line: string) => `${n}:${+line - 2}`,
        ),
      );
  }
}

test('the examples of the help pages', () => {
  const page = ['javascript', 'live']
      .map(p => readFileSync(join(pkg, `doc/${p}.md`), 'utf8'))
      .join('\n'),
    // those that begin with a file name belong together, and import each other
    all = [...page.matchAll(/```js\n(.*?)```/gs)]
      .map(m => m[1]!)
      .filter(s => !/^\/\/ \S+\.js\n/.test(s));
  expect(all.length).toBeGreaterThan(14);
  // it cannot know the words of a fragment
  expect(check(all)).toEqual([
    expect.stringMatching(/Property 'byDate' does not exist on type 'Tickets/),
  ]);
});

test('mistakes', () => {
  const begin = `const { site, tickets, symbols } = require("marginalia");\n`;
  expect(
    check([
      begin + `module.exports = site("x").ticket(t => t);`,
      begin +
        `module.exports = site("x").page("P", p => p.at("/p").list(tickets(), t => ({ side: t.topic })));`,
      begin +
        `module.exports = site("x").tickets(t => t.order("newst").folders(x => x.date, { above: "3" }));`,
      begin +
        `module.exports = site("x").card("file", c => c.text(f => f.nme)).card("my link", c => c.text(l => l.word));`,
      begin +
        `symbols("*.go").where(s => s.line > 3).order((a, b) => a.line - b.lines);`,
      begin +
        `module.exports = site("x").search("ticket", f => f.rank(t => t.opn)).search("Mine", f => f.entry("A", { tu: "/a" }));`,
      begin +
        `module.exports = site("x").field("a", "ticket", t => t.opn).field("b", "text", d => d.ticket).records("R", "*.md", d => [{ titel: d.title }]);`,
      `const { open } = require("marginalia/live");\nfor (const c of open().comments.wait({ second: 3 })) c.repli(c.txt);`,
    ]),
  ).toEqual([
    "0:2: Property 'ticket' does not exist on type 'SiteBuilder'. Did you mean 'tickets'?",
    "1:2: Property 'topic' does not exist on type 'Ticket'. Did you mean 'topics'?",
    expect.stringMatching(/^2:2: Argument of type '"newst"' is not assignable/),
    "2:2: Type 'string' is not assignable to type 'number'.",
    "3:2: Property 'nme' does not exist on type 'File'. Did you mean 'name'?",
    "4:2: Property 'lines' does not exist on type 'SourceSymbol'. Did you mean 'line'?",
    "5:2: Property 'opn' does not exist on type 'Ticket'. Did you mean 'open'?",
    expect.stringMatching(/^5:2: .*'tu' does not exist in type/),
    "6:2: Property 'opn' does not exist on type 'Ticket'. Did you mean 'open'?",
    "6:2: Property 'ticket' does not exist on type 'Alone'.",
    expect.stringMatching(/^6:2: Type '{ titel: string; }' is not assignable/),
    expect.stringMatching(/^7:2: .*'second' does not exist in type/),
    "7:2: Property 'repli' does not exist on type 'Comment'. Did you mean 'reply'?",
    "7:2: Property 'txt' does not exist on type 'Comment'. Did you mean 'text'?",
  ]);
});
