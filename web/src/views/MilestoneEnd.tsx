// The end of a text that has a milestone: the files it changed, and the way on.
import type { Change, FileAnswer } from '../api/types.ts';
import { Files, plural, Section } from '../pages/parts.tsx';
import { Go } from '../shell/Html.tsx';
import { selectWork, useWorld } from '../state/selectors.ts';
import { useApp } from '../state/store.ts';
import { srcURL } from '../text/world.ts';

export function MilestoneEnd({ f }: { f: FileAnswer }) {
  const world = useWorld(),
    texts =
      useApp(selectWork)?.collections.find(c =>
        c.texts.some(t => t.path === f.path),
      )?.texts ?? [],
    one = (world.texts.get(f.path)?.of.one || 'text').toLowerCase(),
    i = texts.findIndex(t => t.path === f.path),
    list = (cs: Change[]) => (
      <Files
        list={cs.map(([path, added, removed]) => ({
          path,
          added,
          removed,
          to: srcURL(world, path, 0, 0, f.tag),
        }))}
      />
    ),
    near = (j: number, say: string) => {
      const t = texts[j];
      return t ? (
        <Go to={srcURL(world, t.path)}>
          <small>{say}</small>
          {t.n}. {t.title}
        </Go>
      ) : (
        <span />
      );
    };
  return (
    <footer className="end">
      {f.tag ? (
        <Section
          title={i ? `What this ${one} changed` : `The files of this ${one}`}
          more={`as they are in ${f.tag}`}
        >
          {list(f.files!)}
          {!!f.beside?.length && (
            <details>
              <summary>
                {plural(f.beside.length, 'other file')}: documents and tools
              </summary>
              {list(f.beside)}
            </details>
          )}
        </Section>
      ) : (
        <p className="dim">
          This {one} is still being written, so its links lead to the newest
          source.
        </p>
      )}
      <nav className="near">
        {near(i - 1, '‹ Before')}
        {near(i + 1, 'Next ›')}
      </nav>
    </footer>
  );
}
