// Short messages in the corner. Each goes away by itself, but not under the pointer.
import { useEffect, useState } from 'react';
import { dismiss, type Toast, useOverlay } from './overlay.ts';

const LONG = 8000; // milliseconds

function One({ id, text, act }: Toast) {
  const [held, hold] = useState(false);
  useEffect(() => {
    if (held) return;
    const t = setTimeout(() => dismiss(id), LONG);
    return () => clearTimeout(t);
  }, [held, id]);
  return (
    <div
      className="toast"
      onMouseEnter={() => hold(true)}
      onMouseLeave={() => hold(false)}
    >
      <span>{text}</span>
      {act && (
        <button
          type="button"
          onClick={() => {
            dismiss(id);
            act.run();
          }}
        >
          {act.name}
        </button>
      )}
      <button
        type="button"
        className="x"
        aria-label="Dismiss"
        onClick={() => dismiss(id)}
      >
        ×
      </button>
    </div>
  );
}
export function Toasts() {
  const { toasts } = useOverlay();
  return (
    <div id="toasts" aria-live="polite">
      {toasts.map(t => (
        <One key={t.id} {...t} />
      ))}
    </div>
  );
}
