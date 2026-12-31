// A button for a Markdown file: its text or its path goes to the clipboard.
import type { FileAnswer } from '../api/types.ts';
import { copy, showMenu } from '../shell/overlay.ts';

export function Copy({ f }: { f: FileAnswer }) {
  if (!f.path.endsWith('.md')) return null;
  const item = (text: string, what: string, about?: string) => ({
    text,
    about,
    act: () => void copy(what),
  });
  return (
    <button
      type="button"
      className="btn"
      aria-haspopup="menu"
      onClick={e =>
        showMenu({
          by: e.currentTarget,
          items: [
            item('Copy the text', f.text, 'Markdown'),
            item('Copy relative path', f.path),
            ...(f.full ? [item('Copy absolute path', f.full)] : []),
          ],
        })
      }
    >
      Copy
    </button>
  );
}
