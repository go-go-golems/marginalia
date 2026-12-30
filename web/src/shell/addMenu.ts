// The + of a tile: find a page, a name or a file, and open it there.
import { api } from '../api/client.ts';
import { open } from '../navigation/open.ts';
import { selectWorld } from '../state/selectors.ts';
import type { Thunk } from '../state/store.ts';
import { lastPart } from '../navigation/address.ts';
import { listURL, rawURL, srcURL } from '../text/world.ts';
import { type Item, showMenu } from './overlay.ts';

export const addMenu =
  (into: string, by: HTMLElement): Thunk =>
  (send, get) => {
    const w = selectWorld(get())!,
      item = (text: string, url: string, about?: string): Item => ({
        text,
        about,
        act: () => send(open(url, { into })),
      }),
      home = w.config.collections.find(c => c.home),
      pages = [
        item(home?.name ?? 'Start', '/'),
        ...w.config.collections
          .filter(c => c.about && !c.home)
          .map(c => item(c.name, listURL(c))),
        ...(w.config.studio
          ? [
              item('Studio', '/studio'),
              item('Works of the studio', '/studio/works'),
              item('Plan of the studio', '/studio/plan'),
            ]
          : []),
        item('Tickets', '/tickets'),
        item('Diary', '/diary'),
        item('Commits', '/commits'),
        item('Comments', '/comments'),
        item('My notes', '/notes'),
      ];
    showMenu({
      by,
      hint: 'Find a page, a file or a name',
      find: async words => {
        const some = pages.filter(p => p.text.toLowerCase().includes(words));
        if (!words) return some;
        const { data: names = [] } = await send(
          api.endpoints.find.initiate(words, { subscribe: false }),
        );
        return [
          ...some,
          ...names
            .slice(0, 8)
            .map(n =>
              item(n.name, rawURL(w, n.path, n.line), `${n.path}:${n.line}`),
            ),
          ...[...w.files.all, ...w.old.all]
            .filter(p => p.toLowerCase().includes(words))
            .slice(0, 20)
            .map(p => item(lastPart(p), srcURL(w, p), p)),
        ];
      },
    });
  };
