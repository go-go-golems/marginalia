// A name of the source: what it is, who uses it, who explains it. The card beside a
// word shows the beginning of the same.
import type { ReactNode } from 'react';
import type { Brief, Detail } from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { Go, Html } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { rich } from '../text/markdown.ts';
import { nameURL, srcURL } from '../text/world.ts';
import { Page, plural, Section } from './parts.tsx';

const Times = ({ n }: { n: number }) => (n > 1 ? <small> ×{n}</small> : null);
const NameLink = ({
  n,
  at,
  times = 1,
}: {
  n: Brief;
  at: string;
  times?: number;
}) => (
  <span>
    <a
      className="nm"
      data-id={n.id}
      data-at={at}
      href={srcURL(useWorld(), n.path, n.line, 0, at)}
    >
      {n.name}
    </a>
    <Times n={times} />
  </span>
);

function byFile(uses: Detail['uses']) {
  const out = new Map<string, Detail['uses']>();
  for (const u of uses) out.set(u[0], [...(out.get(u[0]) ?? []), u]);
  return [...out];
}

// all: everything, for the page. Otherwise the first few of each, for the card
export function NameDetails({ n, all }: { n: Detail; all?: boolean }) {
  const world = useWorld(),
    { at } = n,
    page = nameURL(world, n, at),
    // one line of the list
    part = (title: string, list: ReactNode[], most: number) => {
      const some = all ? list : list.slice(0, most),
        more = list.length - some.length;
      return (
        list.length > 0 && (
          <>
            <dt>{title}</dt>
            <dd>
              {some}
              {more > 0 && (
                <Go to={page} className="dim">
                  and {more} more
                </Go>
              )}
            </dd>
          </>
        )
      );
    };
  return (
    <>
      <span className="what">
        {n.kind}
        {n.of && ' of ' + n.of}
      </span>
      <h3>{all ? n.name : <Go to={page}>{n.name}</Go>}</h3>
      {n.comments.map(([text], i) => (
        <Html key={i} as="div" className="note" html={rich(text, { world })} />
      ))}
      <pre className="code-of">{n.code}</pre>
      <dl>
        {part(
          'Defined in',
          [
            <Go key="" to={srcURL(world, n.path, n.line, 0, at)}>
              {n.path}:{n.line}
            </Go>,
            ...n.also.map(([p, l]) => (
              <span key={p + l}>
                <span className="dim">declared in </span>
                <Go to={srcURL(world, p, l, 0, at)}>
                  {lastPart(p)}:{l}
                </Go>
              </span>
            )),
          ],
          3,
        )}
        {part(
          'Called by',
          n.callers.map(([c, ls]) => (
            <NameLink key={c.id} n={c} at={at} times={ls.length} />
          )),
          8,
        )}
        {part(
          'Calls',
          n.calls.map(c => <NameLink key={c.id} n={c} at={at} />),
          10,
        )}
        {!all &&
          part(
            'Used in',
            byFile(n.uses).map(([p, us]) => (
              <Go key={p} to={srcURL(world, p, us[0]![1], 0, at)}>
                {lastPart(p)}
                <Times n={us.length} />
              </Go>
            )),
            6,
          )}
        {part(
          'Explained in',
          n.mentions.map(([p, title, ls]) => (
            <span key={p}>
              <Go to={srcURL(world, p, ls[0])}>{title}</Go>
              {(all ? ls.slice(1, 12) : []).map(l => (
                <span key={l}>
                  {' '}
                  <Go to={srcURL(world, p, l)} className="dim">
                    {l}
                  </Go>
                </span>
              ))}
            </span>
          )),
          4,
        )}
      </dl>
      {n.how === 'text' && (
        <p className="dim">Found by searching the text, without a compiler.</p>
      )}
    </>
  );
}

export function NamePage({ n }: { n: Detail }) {
  const world = useWorld();
  return (
    <Page className="name">
      <NameDetails n={n} all />
      <Section title="Every use" more={plural(n.uses.length, 'place')}>
        {byFile(n.uses).map(([p, us]) => (
          <div key={p}>
            <h4>
              <Go to={srcURL(world, p, us[0]![1], 0, n.at)}>{p}</Go>
            </h4>
            <table className="uses">
              <tbody>
                {us.map(([, l, text, , by], i) => (
                  <tr key={i}>
                    <td>
                      <Go to={srcURL(world, p, l, 0, n.at)}>{l}</Go>
                    </td>
                    <td>
                      <code>{text}</code>
                    </td>
                    <td>{by && by + '()'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ))}
      </Section>
    </Page>
  );
}
