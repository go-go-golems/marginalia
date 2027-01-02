// A server with a repository and an empty database of its own, and a browser
// without a window. Whatever the page complains about makes the test fail.
import { execFile, execFileSync, spawn } from 'node:child_process';
import { rmSync } from 'node:fs';
import { createServer } from 'node:net';
import { join } from 'node:path';
import {
  type Browser,
  type BrowserContextOptions,
  chromium,
  type Page,
} from 'playwright';
import { afterAll, afterEach, beforeAll, expect } from 'vitest';
import { makeRepository, type Own } from './repository.ts';
import { makeStudio } from './studio.ts';

const BIN =
  process.env.MARGINALIA ??
  join(import.meta.dirname, '../../dist/marginalia-test');
const freePort = () =>
  new Promise<number>(go => {
    const s = createServer().listen(0, '127.0.0.1', () => {
      const { port } = s.address() as { port: number };
      s.close(() => go(port));
    });
  });

// REPO names another repository to look at. Its database is used then, so give
// a copy. studio: an art direction studio beside it.
export function useWindow(with_: { studio?: boolean } & Own = {}) {
  const own = process.env.REPO ? null : makeRepository(with_),
    desk = own && with_.studio ? makeStudio(own.top) : null,
    repo = process.env.REPO ?? own!.repo,
    env = own
      ? {
          ...process.env,
          XDG_CACHE_HOME: join(own.top, 'cache'),
          XDG_CONFIG_HOME: join(own.top, 'config'),
          HOME: own.top,
        }
      : process.env,
    complaints: string[] = [];
  let at = '',
    browser: Browser,
    server: ReturnType<typeof spawn>;

  beforeAll(async () => {
    if (own) execFileSync(BIN, ['names', 'allow', '--yes'], { cwd: repo, env });
    const port = await freePort();
    at = 'http://127.0.0.1:' + port;
    server = spawn(BIN, ['serve', '--port', String(port)], {
      cwd: repo,
      env,
      stdio: ['ignore', 'ignore', 'inherit'],
    });
    for (let i = 0; ; i++) {
      const up = await fetch(at + '/api/config').catch(() => null);
      if (up?.ok) break;
      if (i > 100) throw new Error('the server does not start');
      await new Promise(go => setTimeout(go, 100));
    }
    // until clang has read all files, names are guessed
    for (let i = 0; own && i < 100; i++) {
      const n = await fetch(at + '/api/name?id=boot/image.c/map');
      if (((await n.json()) as { how: string }).how === 'clang') break;
      await new Promise(go => setTimeout(go, 50));
    }
    browser = await chromium.launch();
  }, 60_000);
  afterAll(async () => {
    await browser?.close();
    server?.kill();
    desk?.close();
    if (own) rmSync(own.top, { recursive: true, force: true });
  });
  afterEach(() => {
    expect(complaints.splice(0)).toEqual([]);
  });

  const watch = (p: Page) => {
    p.setDefaultTimeout(8000);
    p.on('console', m => {
      if (m.type() === 'error') complaints.push('console: ' + m.text());
    });
    p.on('pageerror', e => complaints.push(String(e.stack).slice(0, 400)));
    p.on('request', r => {
      if (!/^(data|blob):/.test(r.url()) && !r.url().startsWith(at))
        complaints.push('a request to another site: ' + r.url());
    });
    return p;
  };
  const text = (words: string[], input?: string) =>
    execFileSync(BIN, words, { cwd: repo, env, input, encoding: 'utf8' });
  return {
    repo,
    desk: desk!,
    complaints,
    url: (u: string) => at + u,
    // a new person each time, who sees the page for the first time
    async open(u: string, options: BrowserContextOptions = {}) {
      const c = await browser.newContext({
        viewport: { width: 1440, height: 900 },
        ...options,
      });
      const p = watch(await c.newPage());
      await p.goto(at + u);
      return p;
    },
    watch,
    get: async (u: string) => (await fetch(at + u)).json(),
    cli: text,
    // a command that goes on for a while, and what it prints in the end
    start: (words: string[]) =>
      new Promise<string>((done, fail) =>
        execFile(BIN, words, { cwd: repo, env, timeout: 30_000 }, (e, out) =>
          e ? fail(e) : done(out),
        ),
      ),
    // a picture of a page, if PICTURES names a folder
    async picture(p: Page, name: string) {
      if (process.env.PICTURES)
        await p.screenshot({ path: join(process.env.PICTURES, name + '.png') });
    },
  };
}
export const SHOWN = '.dview:not(.off)'; // a view that no other tab covers
export const SOURCE = '.view.file:not(.off)';
