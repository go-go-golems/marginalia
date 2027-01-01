// What can be done with a link to a page of ours, for the menu of the right button.
import { labelOf, parse, urlOf } from '../navigation/address.ts';
import { viewAround } from '../navigation/arrive.ts';
import { openAt } from '../navigation/open.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Thunk } from '../state/store.ts';
import { up } from './inside.ts';
import { copy, type Item } from './overlay.ts';

export const LINK = 'a[data-in]';
export const linkItems =
  (target: Element): Thunk<Item[]> =>
  (send, get) => {
    const link = up(target, LINK),
      w = selectWorld(get()),
      a = link && w && parse(link.getAttribute('href')!, w),
      by = viewAround(target)?.dataset.key ?? get().dock.focus;
    if (!a || !by) return [];
    const at = (text: string, side?: 'right' | 'bottom', about?: string) => ({
      text,
      about,
      act: () => send(openAt(a, by, side)),
    });
    return [
      at('Open on the right', 'right', labelOf(a, w).label),
      at('Open below', 'bottom'),
      at('Open as a tab here'),
      {
        text: 'Copy the link',
        act: () => void copy(location.origin + urlOf(a)),
      },
    ];
  };
