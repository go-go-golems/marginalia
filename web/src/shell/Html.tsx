// The small parts that all pages are made of. Html is the only place where a
// string becomes HTML: it comes from text/, which has escaped it.
import { memo, type ReactNode, type Ref, useLayoutEffect, useRef } from 'react';
import { type Drawing, DRAWINGS } from '../text/drawing.ts';
import { rich } from '../text/markdown.ts';
import type { Context } from '../text/world.ts';

export const Html = memo(function Html({
  html,
  as: As = 'span',
  className,
  ctx,
}: {
  html: string;
  as?: 'span' | 'div' | 'p';
  className?: string;
  ctx?: Context; // what words in a diagram mean: it is drawn later, and then needs it
}) {
  const box = useRef<HTMLElement>(null);
  useLayoutEffect(() => {
    if (!ctx) return;
    for (const e of box.current!.querySelectorAll<Drawing>(DRAWINGS))
      e.context = ctx;
  }, [html, ctx]);
  return (
    <As
      ref={box as Ref<never>}
      className={className}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
});

// Markdown that is no document: a comment, or the message of a commit
export const Rich = ({
  text,
  ctx,
  className,
}: {
  text: string;
  ctx: Context;
  className?: string;
}) => <Html as="div" className={className} html={rich(text, ctx)} ctx={ctx} />;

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
