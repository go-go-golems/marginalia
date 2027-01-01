// A drawing with links is apart from the page, in a shadow root: see text/svg.ts. These two
// find the way in and out.

// The element that an event is really for. The page is only told of the drawing.
export const realTarget = (e: Event) => {
  const t = e.composedPath()[0] ?? e.target;
  return t instanceof Element ? t : null;
};
// The nearest element around this one that fits, also outside of the drawing.
export function up<E extends Element = HTMLElement>(
  e: Element | null | undefined,
  selector: string,
): E | null {
  for (let at = e; at;) {
    const found = at.closest<E>(selector),
      root = at.getRootNode();
    if (found) return found;
    at = root instanceof ShadowRoot ? root.host : null;
  }
  return null;
}
