// A commit: its message, its files, and what it changed.
import type { Commit } from '../api/types.ts';
import { Html } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { rich } from '../text/markdown.ts';
import { srcURL } from '../text/world.ts';
import { Files, Page, plural, Section } from './parts.tsx';

const KIND: Record<string, string> = { '+': 'add', '-': 'del', '@': 'at' };
const NOISE = /^(index |--- |\+\+\+ |new file|deleted file)/;

export function CommitPage({ c }: { c: Commit }) {
  const world = useWorld(),
    text = c.body.replace(/^Co-Authored-By:.*$/gm, '').trim();
  return (
    <Page>
      <p className="eyebrow">
        {c.id} · {c.when.slice(0, 16)}
      </p>
      <h1>{c.subject}</h1>
      <Html as="div" className="prose" html={rich(text, { world })} />
      <Section title={plural(c.files.length, 'file')}>
        <Files
          list={c.files.map(([path, added, removed, here]) => ({
            path,
            added,
            removed,
            to: here ? srcURL(world, path) : undefined,
          }))}
        />
      </Section>
      <Section title="Changes">
        <pre className="diff">
          {c.diff
            .split('\n')
            .filter(l => !NOISE.test(l))
            .map((l, i) => {
              const file = /^diff --git a\/(.*) b\/\1$/.exec(l)?.[1];
              return file ? (
                <b key={i}>{file}</b>
              ) : (
                <span key={i} className={KIND[l[0] ?? '']}>
                  {l || ' '}
                </span>
              );
            })}
        </pre>
        {c.cut && <p className="dim">The rest is too long to show here.</p>}
      </Section>
    </Page>
  );
}
