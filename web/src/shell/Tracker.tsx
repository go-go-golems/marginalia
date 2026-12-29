// What the LLM works on, and which comments wait. After some seconds it is only a
// circle: green if there is work, with the number of comments. The pointer opens it.
import { useEffect, useState } from 'react';
import { threadURL } from '../comments/thread.ts';
import { useServer, useWorld } from '../state/selectors.ts';
import { Go } from './Html.tsx';

const MOST = 5, // comments that are listed
  SOON = 5000; // milliseconds

export function Tracker() {
  const { doing, queue } = useServer(),
    world = useWorld(),
    now = JSON.stringify([doing, queue]),
    [read, setRead] = useState('');
  useEffect(() => {
    const t = setTimeout(() => setRead(now), SOON);
    return () => clearTimeout(t);
  }, [now]);
  if (!doing.length && !queue.length) return null;
  const small = read === now ? ' small' : '';
  return (
    <aside
      id="doing"
      tabIndex={0}
      aria-label="What the LLM is working on"
      className={(doing.length ? 'busy' : '') + small}
      data-n={queue.length || ''}
    >
      {doing.map((text, i) => (
        <p key={'d' + i} className={i ? 'next' : 'now'}>
          {text}
        </p>
      ))}
      {queue.slice(0, MOST).map(t => (
        <p key={t.id} className="asked">
          <Go to={threadURL(world, t)}>{t.text}</Go>
        </p>
      ))}
      {queue.length > MOST && (
        <p className="asked">and {queue.length - MOST} more</p>
      )}
    </aside>
  );
}
