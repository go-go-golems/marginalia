// Draws what a script describes: a page consists of blocks. They are data, and their
// texts are Markdown, so that no script gives HTML to the browser.
import type { ReactNode } from 'react';
import type { Group, Line, PageBlock, Shelf } from '../api/types.ts';
import { Html } from '../shell/Html.tsx';
import { blockHTML, headingHTML, oneLine, rich } from '../text/markdown.ts';
import type { Context } from '../text/world.ts';
import { Row } from './parts.tsx';

const Cell = ({ text, ctx }: { text: string; ctx: Context }) => (
  <Html html={oneLine(text, ctx)} />
);
const Lines = ({ rows }: { rows: Line[] }) =>
  // two entries can have the same address and the same title
  rows.map((r, i) => <Row key={i} {...r} />);

// Folders on a page have no address: only the browser opens and closes them.
const Part = ({ g, ctx }: { g: Group; ctx: Context }) => (
  <details className="folder">
    <summary>
      <b>{g.title}</b>
      <i>{g.n}</i>
      {g.about && (
        <span>
          <Cell text={g.about} ctx={ctx} />
        </span>
      )}
    </summary>
    <Inside s={g} ctx={ctx} />
  </details>
);
const Inside = ({ s, ctx }: { s: Shelf; ctx: Context }) => (
  <>
    {s.folders?.map(g => (
      <Part key={g.title} g={g} ctx={ctx} />
    ))}
    {s.rows && <Lines rows={s.rows} />}
  </>
);

interface Drawn {
  ctx: Context;
  deep?: number; // sections in sections
  own?: ReactNode; // what stands in the place of a block "own"
}
function One({ b, ctx, deep = 0, own }: Drawn & { b: PageBlock }) {
  const nothing = <p className="dim">There is nothing in it.</p>;
  switch (b.kind) {
    case 'text':
      return <Html as="div" className="prose" html={rich(b.text ?? '', ctx)} />;
    case 'list':
    case 'folders':
      return b.rows?.length || b.folders?.length ? (
        <Inside s={b} ctx={ctx} />
      ) : (
        nothing
      );
    case 'table':
      return b.body?.length ? (
        <div className="prose tw">
          <table>
            <thead>
              <tr>
                {b.head?.map((h, i) => (
                  <th key={i}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {b.body.map((row, i) => (
                <tr key={i}>
                  {row.map((text, j) => (
                    <td key={j}>
                      <Cell text={text} ctx={ctx} />
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        nothing
      );
    case 'facts':
      return (
        <dl className="facts">
          {b.facts?.map(([name, value]) => (
            <Pair key={name} name={name}>
              <Cell text={value} ctx={ctx} />
            </Pair>
          ))}
        </dl>
      );
    case 'section': {
      const Title = deep ? 'h3' : 'h2';
      return (
        <section>
          <Title>{b.title}</Title>
          <Blocks list={b.blocks} ctx={ctx} deep={deep + 1} />
        </section>
      );
    }
    case 'own':
      return own;
    case 'part':
      return (
        <div className="prose">
          {b.parts?.map((x, i) =>
            /^h\d$/.test(x.kind) ? (
              <p key={i}>
                <b>
                  <Html html={headingHTML(x, ctx)} />
                </b>
              </p>
            ) : (
              <Html key={i} as="div" html={blockHTML(x, ctx)} />
            ),
          )}
        </div>
      );
    case 'mistake':
      return (
        <div className="mistake">
          <p>There is a mistake in the script:</p>
          <pre>{b.text}</pre>
        </div>
      );
  }
}
const Pair = ({ name, children }: { name: string; children: ReactNode }) => (
  <>
    <dt>{name}</dt>
    <dd>{children}</dd>
  </>
);

export const Blocks = ({
  list,
  ...how
}: Drawn & { list: PageBlock[] | undefined }) =>
  list?.map((b, i) => <One key={i} b={b} {...how} />);
