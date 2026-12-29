// What I tell the others: which text I read, where I point, and what I select.
import type { Spot } from '../api/types.ts';
import { parse, pathOf } from '../navigation/address.ts';
import { viewAround, viewElement } from '../navigation/arrive.ts';
import { selectState, selectWorld } from '../state/selectors.ts';
import type { Store } from '../state/store.ts';
import { spotAt } from './spots.ts';

const SOON = 80, // milliseconds between two places
  ALIVE = 5000; // the same place again, as a sign of life

const post = (body: unknown) =>
  fetch('/api/here', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

export function tellOthers(store: Store) {
  const mine = [...crypto.getRandomValues(new Uint8Array(4))]
    .map(x => x.toString(16).padStart(2, '0'))
    .join('');
  let point: { view: HTMLElement; spot: Spot } | null = null,
    told = '',
    last = 0,
    busy = false,
    timer: ReturnType<typeof setTimeout> | undefined;

  function place() {
    const s = store.getState(),
      w = selectWorld(s),
      view =
        point?.view.isConnected && !point.view.matches('.off')
          ? point.view
          : s.dock.focus && viewElement(s.dock.focus),
      a = view && w ? parse(view.dataset.key!, w) : null,
      path = pathOf(a);
    if (!view || !a || !path) return {};
    const sel = getSelection(),
      r = sel?.rangeCount && !sel.isCollapsed ? sel.getRangeAt(0) : null,
      chosen = r && viewAround(r.startContainer.parentElement) === view;
    return {
      path,
      at: 'at' in a ? a.at : '',
      point: point?.view === view ? point.spot : undefined,
      from: chosen ? spotAt(r.startContainer, r.startOffset) : undefined,
      to: chosen ? spotAt(r.endContainer, r.endOffset) : undefined,
    };
  }
  async function tell() {
    timer = undefined;
    if (document.hidden || !selectState(store.getState())?.me) return;
    if (busy) return soon(); // the last place counts, so it is sent afterwards
    const body = { window: mine, ...place() },
      now = JSON.stringify(body);
    if (now === told && Date.now() - last < ALIVE) return;
    told = now;
    last = Date.now();
    busy = true;
    await post(body).catch(() => (told = '')); // again with the next movement
    busy = false;
  }
  function soon() {
    timer ??= setTimeout(tell, SOON);
  }
  function pointed(e: PointerEvent) {
    const view = e.target instanceof Element ? viewAround(e.target) : null,
      c = view && document.caretPositionFromPoint?.(e.clientX, e.clientY),
      spot = c && spotAt(c.offsetNode, c.offset);
    if (!spot) return;
    point = { view, spot };
    soon();
  }
  const leave = () => {
    told = '';
    navigator.sendBeacon(
      '/api/here',
      new Blob([JSON.stringify({ window: mine, gone: true })], {
        type: 'application/json',
      }),
    );
  };
  addEventListener('pointermove', pointed, { passive: true });
  addEventListener('pointerdown', pointed, { passive: true });
  document.addEventListener('selectionchange', soon);
  addEventListener('pagehide', leave);
  document.addEventListener('visibilitychange', () =>
    document.hidden ? leave() : void tell(),
  );
  setInterval(tell, 1000); // another view, and the sign of life
}
