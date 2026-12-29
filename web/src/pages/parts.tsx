// The parts that every page about the work is made of.
import type { ReactNode } from 'react';
import type { Count } from '../api/types.ts';
import { Go, Html } from '../shell/Html.tsx';
import { useWorld } from '../state/selectors.ts';
import { noLinks } from '../text/html.ts';
import { oneLine } from '../text/markdown.ts';

export const plural = (n: number, one: string, many = one + 's') =>
  `${n.toLocaleString('en')} ${n === 1 ? one : many}`;
export const minutes = (words: number) =>
  plural(Math.max(1, Math.round(words / 200)), 'minute') + ' to read';
// "+3 −1", or "binary"
export const added = (a: Count, r: Count) =>
  a === '-'
    ? 'binary'
    : [+a && '+' + a, +r && '−' + r].filter(Boolean).join(' ');
export const shorten = (s: string, n: number) =>
  s.length > n ? s.slice(0, n).replace(/\s\S*$/, '') + ' …' : s;

export const Page = ({
  className = '',
  children,
}: {
  className?: string;
  children: ReactNode;
}) => <div className={'page ' + className}>{children}</div>;

// one line of Markdown. In a link, there can be no other link
export const Line = ({ text, inLink }: { text: string; inLink?: boolean }) => {
  const html = oneLine(text, { world: useWorld() });
  return <Html html={inLink ? noLinks(html) : html} />;
};

// a part of a page; without content nothing is shown, not even its title
export function Section({
  title,
  more,
  children,
}: {
  title: ReactNode;
  more?: ReactNode;
  children: ReactNode;
}) {
  if (!children || (Array.isArray(children) && !children.flat().length))
    return null;
  return (
    <section>
      <h2>
        {title} {more && <small>{more}</small>}
      </h2>
      {children}
    </section>
  );
}

// a line to press: a title, something at its right end, and a text below
export const Row = ({
  to,
  title,
  side,
  about,
}: {
  to: string;
  title: ReactNode;
  side?: ReactNode;
  about?: string;
}) => (
  <Go to={to} className="row">
    <b>{title}</b>
    {side && <i>{side}</i>}
    {about && (
      <span>
        <Line text={shorten(about, 230)} inLink />
      </span>
    )}
  </Go>
);

// files that a commit or a lab changed; without "to" one is gone
export const Files = ({
  list,
}: {
  list: { path: string; to?: string; added: Count; removed: Count }[];
}) => (
  <ul className="touched">
    {list.map(f => (
      <li key={f.path}>
        {f.to ? <Go to={f.to}>{f.path}</Go> : f.path}{' '}
        <small>{added(f.added, f.removed)}</small>
      </li>
    ))}
  </ul>
);
