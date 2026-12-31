// The list of files and what is beside it, and the line between them. The widths of
// this list and of the outlines are numbers for style.css.
import { type CSSProperties, type ReactNode, useEffect } from 'react';
import { flushSync } from 'react-dom';
import { LEAST, prefs, usual } from '../state/prefs.ts';
import { useApp, useSend } from '../state/store.ts';
import { Divider } from './Divider.tsx';

const SHUT = 80, // pixels: who drags the line further to the left shuts the list
  KEY = 16;
const widthOf = (line: HTMLElement) =>
  (line.previousElementSibling as HTMLElement).offsetWidth;

// list and children come from outside: so they are not drawn again for each new width
export function Columns({
  list,
  children,
}: {
  list: ReactNode;
  children: ReactNode;
}) {
  const send = useSend(),
    files = useApp(s => s.prefs.files),
    side = useApp(s => s.prefs.side),
    hidden = useApp(s => s.prefs.hideFiles),
    set = (width: number) => {
      const most = Math.max(usual.files, innerWidth / 2);
      width = Math.round(Math.max(LEAST, Math.min(most, width)));
      send(prefs.set({ files: width }));
    };
  useSlash();
  return (
    <div
      className="cols"
      style={
        { '--files': files + 'px', '--side': side + 'px' } as CSSProperties
      }
    >
      {!hidden && list}
      {!hidden && (
        <Divider
          name="Width of the list of files"
          className="edge"
          now={files}
          start={line => {
            const from = widthOf(line);
            return by =>
              from + by < SHUT
                ? send(prefs.set({ hideFiles: true, files: from }))
                : set(from + by);
          }}
          nudge={(by, line) => set(widthOf(line) + by * KEY)}
          reset={() => set(usual.files)}
        />
      )}
      {children}
    </div>
  );
}

// The key / leads to the field above the list, also while the list is shut
function useSlash() {
  const send = useSend();
  useEffect(() => {
    const slash = (e: globalThis.KeyboardEvent) => {
      if (e.key !== '/' || e.ctrlKey || e.metaKey) return;
      if ((e.target as Element).closest?.('input, textarea, select')) return;
      e.preventDefault();
      // at once: the next letters are typed already
      flushSync(() => void send(prefs.set({ hideFiles: false })));
      document.getElementById('filter')?.focus();
    };
    document.addEventListener('keydown', slash);
    return () => document.removeEventListener('keydown', slash);
  }, [send]);
}
