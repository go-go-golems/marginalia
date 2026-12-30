// Keeping up: the server says that something changed, and the page asks what.
import { api } from '../api/client.ts';
import type { State } from '../api/types.ts';
import { threadURL } from '../comments/thread.ts';
import { lastPart } from '../navigation/address.ts';
import { open } from '../navigation/open.ts';
import { toast } from '../shell/overlay.ts';
import { arrived } from '../state/people.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Store } from '../state/store.ts';

const SLOW = 5000, // milliseconds between two questions of a hidden window
  AGAIN = 3000; // until the next attempt to connect

export function keepUp(store: Store) {
  let running = false,
    again = false,
    was: State | undefined,
    stream: EventSource | null = null,
    timer: ReturnType<typeof setInterval> | undefined;

  // what appears before the reader's eyes needs no message
  const tell = (answers: State['answers']) =>
    setTimeout(() => {
      const s = store.getState(),
        w = selectWorld(s);
      for (const a of answers)
        if (w && !s.seen[a.id])
          toast(
            `The LLM answered on ${a.path ? lastPart(a.path) : (a.title ?? 'your question')}`,
            {
              name: 'Open',
              run: () =>
                store.dispatch(open(threadURL(w, { ...a, id: a.thread }))),
            },
          );
    }, 600);

  async function once() {
    const base = store.getState().prefs.base;
    // The page has loaded its state before it began to listen. What changed between is
    // news, too
    was ??= api.endpoints.state.select(base)(store.getState()).data;
    const { data: now } = await store.dispatch(
      api.endpoints.state.initiate(base, {
        forceRefetch: true,
        subscribe: false,
      }),
    );
    if (!now) return;
    if (was) {
      const known = new Set(was.answers.map(a => a.id)),
        tags = [
          was.tree !== now.tree && 'Tree',
          was.comments !== now.comments && 'Talk',
          was.names !== now.names && 'Names',
          was.studio !== now.studio && 'Studio',
        ] as const;
      store.dispatch(api.util.invalidateTags(tags.filter(t => t !== false)));
      tell(now.answers.filter(a => !known.has(a.id)));
    }
    was = now;
  }
  async function refresh() {
    again = true;
    if (running) return;
    running = true;
    while (again) {
      again = false;
      await once();
    }
    running = false;
  }

  // A hidden window has no stream: a browser allows only a few open connections to
  // one server
  function listen() {
    stream?.close();
    stream = null;
    clearInterval(timer);
    if (document.hidden) {
      timer = setInterval(refresh, SLOW);
      return;
    }
    stream = new EventSource('/api/events');
    stream.onmessage = refresh;
    stream.addEventListener('people', e =>
      store.dispatch(arrived(JSON.parse(e.data))),
    );
    stream.onerror = () => {
      void refresh(); // it fails, and the bar says so
      if (stream?.readyState === EventSource.CLOSED)
        timer = setTimeout(listen, AGAIN);
    };
  }
  document.addEventListener('visibilitychange', listen);
  listen();
}
