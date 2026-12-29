// The two small parts that all pages are made of. Html is the only place where a
// string becomes HTML: it comes from text/, which has escaped it.
import { memo, type ReactNode } from 'react';

export const Html = memo(function Html({
  html,
  as: As = 'span',
  className,
}: {
  html: string;
  as?: 'span' | 'div' | 'p';
  className?: string;
}) {
  return (
    <As className={className} dangerouslySetInnerHTML={{ __html: html }} />
  );
});

// a link to a page of ours: shell/pointer.ts opens it in the dock
export const Go = ({
  to,
  className,
  children,
}: {
  to: string;
  className?: string;
  children: ReactNode;
}) => (
  <a data-in="" href={to} className={className}>
    {children}
  </a>
);
