// What a press, a drag and a resting pointer do on links and names, wherever they
// are. Texts are HTML from strings, so their links have no handlers of their own.
import { useEffect } from 'react';
import { useStore } from 'react-redux';
import { bookmark } from '../comments/actions.ts';
import { drag } from '../dock/drag.ts';
import { dock, kindOf, openKeys } from '../dock/slice.ts';
import {
  labelOf,
  parse,
  pathOf,
  urlOf,
  type Address,
} from '../navigation/address.ts';
import { viewAround } from '../navigation/arrive.ts';
import { labels, open } from '../navigation/open.ts';
import { card, type CardKind } from '../state/card.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Store, Thunk } from '../state/store.ts';
import { isOld, type World } from '../text/world.ts';
import { realTarget as element, up } from './inside.ts';
import { LINK, linkItems } from './linkItems.ts';
import { showMenu } from './overlay.ts';

// in the list of files, tickets and texts have a card, and so has what the search finds
const LISTED = '[data-ticket], [data-card]';
// links with a card. The place above some code has none: the code is there already
const RESTS =
  '[data-id]:is(a, .nm), .reg, a[data-in]:not(.from), a[data-rule], .why, ' +
  LISTED;
const REST = 550, // milliseconds until the card appears
  LEAVE = 350, // and until it goes away again
  ROOM = 300, // pixels for a card beside a list
  WIDE = 1100; // px; there, source opens beside the first text

const inCard = (e: Element) => up(e, '#card');
const addressAt = (e: Element, store: Store) => {
  const w = selectWorld(store.getState()),
    href = up(e, LINK)?.getAttribute('href');
  return w && href && !e.closest('.brand') ? parse(href, w) : null;
};

const KIND: Partial<Record<Address['kind'], CardKind>> = {
  doc: 'text',
  file: 'file',
  ticket: 'ticket',
  commit: 'commit',
};
// what a link is about, or null if there is nothing to say
function aboutOf(link: HTMLElement, w: World, from: Address | null) {
  const { id, reg, rule, doc, ticket } = link.dataset,
    none = { place: '', at: '' };
  if (ticket) return { ...none, kind: 'ticket' as const, id: ticket };
  if (doc) return { ...none, kind: 'doc' as const, id: doc };
  if (reg) return { ...none, kind: 'word' as const, id: reg };
  if (id) {
    const at = link.dataset.at ?? (from && 'at' in from ? from.at : '');
    return { ...none, kind: 'symbol' as const, id, at: isOld(w, id) ? '' : at };
  }
  const a = parse(link.getAttribute('href') ?? '', w),
    kind = a && KIND[a.kind];
  if (!kind) return rule ? { ...none, kind: '' as const, id: '' } : null;
  return {
    kind,
    id: 'path' in a ? a.path : 'id' in a ? a.id : '',
    place: decodeURIComponent(a.hash.slice(1)),
    at: 'at' in a ? a.at : '',
  };
}
const showCard =
  (link: HTMLElement): Thunk =>
  (send, get) => {
    const w = selectWorld(get()),
      view =
        viewAround(link)?.dataset.key ?? inCard(link)?.dataset.view ?? null,
      from = w && view ? parse(view, w) : null,
      about = w && aboutOf(link, w, from),
      { rule, hint = '' } = link.dataset,
      { top, bottom, left } = link.getBoundingClientRect(),
      list = up(link, '#files, .search')?.getBoundingClientRect();
    if (!about || (list && innerWidth - list.right < ROOM)) return;
    send(
      card.shown({
        about,
        by: rule
          ? {
              rule,
              hint,
              word: link.textContent,
              to: link.getAttribute('href') ?? '',
            }
          : undefined,
        view,
        from: pathOf(from) ?? '',
        top,
        bottom,
        left: list ? list.right + 6 : left,
        beside: !!list,
      }),
    );
  };

// A lab that is opened alone gets the first source file that it talks about beside it.
const sourceBeside =
  (key: string): Thunk =>
  (send, get) => {
    if (openKeys(get().dock).some(k => kindOf(k) === 'src')) return;
    const w = selectWorld(get())!,
      view = document.querySelector(`.dview[data-key="${CSS.escape(key)}"]`),
      some = [
        ...(view?.querySelectorAll('.prose :not(pre) > code a[data-in]') ?? []),
      ].filter(
        a =>
          !(a as HTMLElement).dataset.id &&
          parse(a.getAttribute('href')!, w)?.kind === 'file',
      ),
      a =
        some.find(a => /\.(c|h|S|go|ts|tsx|js|py|rs)\b/.test(a.textContent)) ??
        some[0];
    if (!a) return;
    send(open(a.getAttribute('href')!, { from: key, silent: true }));
    send(dock.used(key));
  };
// when its text is there, or not at all
function whenRead(key: string, then: () => void) {
  const view = document.querySelector(`.dview[data-key="${CSS.escape(key)}"]`);
  if (!view) return;
  const done = () => {
      if (!view.querySelector('.prose .blk')) return false;
      eye.disconnect();
      then();
      return true;
    },
    eye = new MutationObserver(done);
  if (!done()) {
    eye.observe(view, { childList: true, subtree: true });
    setTimeout(() => eye.disconnect(), 5000);
  }
}

export function usePointer() {
  const store = useStore() as Store;
  useEffect(() => {
    const send = store.dispatch,
      off = new AbortController(),
      on = { signal: off.signal };
    let timer: ReturnType<typeof setTimeout> | undefined,
      resting = false; // the card came by itself, and goes by itself

    const click = (e: MouseEvent) => {
      const t = element(e),
        special = e.ctrlKey || e.metaKey || e.shiftKey || e.button,
        word = t?.closest<HTMLElement>('.lines :is(.nm, .reg), .why'),
        link = up(t, LINK + ', .nm');
      // who opens one in the list wants to see what is in it
      if (t?.closest(LISTED)) hide();
      if (!t || e.defaultPrevented) return;
      if (!link && !word) {
        if (!inCard(t) && store.getState().card) send(card.hidden());
        return;
      }
      if (special) return;
      e.preventDefault();
      // in source, a name shows its card, and so does the sign for an explanation; in the card, a name leads to its source
      if (word) {
        clearTimeout(timer);
        resting = false;
        if (getSelection()?.isCollapsed !== false) send(showCard(word));
        return;
      }
      const url = link!.getAttribute('href')!,
        w = selectWorld(store.getState())!,
        a = parse(url, w),
        from = viewAround(link)?.dataset.key ?? inCard(link!)?.dataset.view,
        alone = !openKeys(store.getState().dock).some(k => kindOf(k) === 'src');
      send(open(url, { from }));
      if (a?.kind === 'doc' && w.urls.has(a.path) && alone && innerWidth > WIDE)
        whenRead(a.key, () => send(sourceBeside(a.key)));
    };
    const over = (e: PointerEvent) => {
      const t = element(e);
      if (!t) return;
      clearTimeout(timer);
      if (inCard(t)) return;
      const word = up(t, RESTS),
        here = up(word, '.prose, .lines, .why, ' + LISTED);
      if (here && e.pointerType === 'mouse' && !e.buttons)
        timer = setTimeout(() => {
          resting = true;
          if (word!.isConnected) send(showCard(word!));
        }, REST);
      else if (resting && store.getState().card)
        timer = setTimeout(() => send(card.hidden()), LEAVE);
    };
    const press = (e: PointerEvent) => {
      const a = element(e) && addressAt(element(e)!, store);
      if (!a) return;
      const w = selectWorld(store.getState())!;
      drag(
        e,
        {
          key: a.key,
          label: labelOf(a, w).label,
          dock: () => store.getState().dock,
        },
        goal => {
          send(open(urlOf(a)));
          send(dock.moved({ key: a.key, ...goal }));
        },
      );
    };
    // the menu of a text comes first, comments/textMenu.ts
    const menu = (e: MouseEvent) => {
      const t = element(e);
      if (!t || e.defaultPrevented || e.shiftKey) return;
      if (t.closest('textarea, input')) return;
      const s = store.getState(),
        items = send(linkItems(t)),
        key = viewAround(t)?.dataset.key;
      if (!items.length && key && up(t, '.page'))
        items.push({
          text: 'Bookmark this page',
          act: () =>
            send(
              bookmark({
                url: key,
                title: labels(s.dock, selectWorld(s)!)(key).label,
              }),
            ),
        });
      if (!items.length) return;
      e.preventDefault();
      showMenu({ by: { x: e.clientX, y: e.clientY }, items });
    };
    const hide = () => {
      clearTimeout(timer);
      if (store.getState().card) send(card.hidden());
    };
    document.addEventListener('click', click, on);
    document.addEventListener('pointerover', over, on);
    // from one thing in a drawing to another, text/svg.ts
    document.addEventListener(
      'inside',
      e => over((e as CustomEvent<PointerEvent>).detail),
      on,
    );
    document.addEventListener('pointerdown', press, on);
    document.addEventListener('contextmenu', menu, on);
    document.addEventListener(
      'dragstart',
      e => up(element(e), LINK) && e.preventDefault(),
      on,
    );
    document.addEventListener(
      'scroll',
      e => (e.target instanceof Element && inCard(e.target)) || hide(),
      { capture: true, signal: off.signal },
    );
    document.addEventListener('keydown', e => e.key === 'Escape' && hide(), on);
    return () => off.abort();
  }, [store]);
}
