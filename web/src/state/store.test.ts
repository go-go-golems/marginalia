import { afterEach, expect, test, vi } from 'vitest';
import { type Draft, drafts } from './drafts.ts';
import { makeStore } from './store.ts';

// the storage that the windows share, and the message about what another one has written
function shared() {
  const all = new Map<string, string>(),
    written: string[] = [];
  let hear = (_: object) => {};
  vi.stubGlobal(
    'localStorage',
    new Proxy(
      {
        getItem: (k: string) => all.get(k) ?? null,
        setItem: (k: string, v: string) => (written.push(k), all.set(k, v)),
        removeItem: (k: string) => (written.push(k), all.delete(k)),
      },
      {
        ownKeys: () => [...all.keys()],
        getOwnPropertyDescriptor: () => ({
          enumerable: true,
          configurable: true,
        }),
      },
    ),
  );
  vi.stubGlobal('addEventListener', (_: string, f: typeof hear) => (hear = f));
  return {
    written,
    // another window writes, and this one hears of it
    other(d: Draft, gone = false) {
      const key = 'draft:' + d.key,
        oldValue = all.get(key) ?? null;
      if (gone) all.delete(key);
      else all.set(key, JSON.stringify(d));
      hear({ key, oldValue });
    },
  };
}
afterEach(() => vi.unstubAllGlobals());

const d = (text: string, later = true): Draft => ({
  key: 'later:a',
  home: 'line:/src/a.c',
  kind: 'comment',
  on: null,
  text,
  ask: true,
  later,
  when: 1,
});

test('what another window has written is taken over, and not written back', () => {
  const s = shared(),
    store = makeStore(),
    now = () => store.getState().drafts['later:a'];
  s.other(d('one'));
  expect(now()?.text).toBe('one');
  s.other(d('one and', false));
  expect(now()).toMatchObject({ text: 'one and', later: false });
  s.other(d(''), true);
  expect(now()).toBeUndefined();
  // it may have written more by then, and would lose it
  expect(s.written).toEqual([]);

  store.dispatch(drafts.put(d('mine')));
  expect(s.written).toEqual(['draft:later:a']);
});
