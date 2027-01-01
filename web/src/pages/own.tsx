// A page that a script describes, and the controls for what a reader can set on it.
import { useEffect, useMemo, useRef, useState } from 'react';
import type { OwnPage as Answer, Param } from '../api/types.ts';
import { params } from '../state/params.ts';
import { useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import type { Context } from '../text/world.ts';
import { Failed } from '../views/Failed.tsx';
import { Blocks } from './blocks.tsx';
import { Line, Page, Why } from './parts.tsx';

const LATER = 150; // milliseconds after the last move, the server is asked
const asText = (x: Param['value']) =>
  typeof x === 'boolean' ? (x ? '1' : '0') : String(x);

// A control moves at once, and the page follows. moved: what the reader has set and the
// server has not answered yet.
function useParams(page: string, p: Answer, answered: boolean) {
  const send = useSend(),
    set = useApp(s => s.params[page] ?? ''),
    [moved, setMoved] = useState<Record<string, string>>({}),
    timer = useRef(0);
  useEffect(() => () => clearTimeout(timer.current), []);
  useEffect(() => {
    if (answered && !timer.current) setMoved({});
  }, [answered, p]);
  return {
    value: (x: Param) => moved[x.name] ?? asText(x.value),
    move(name: string, to: string) {
      const all = { ...moved, [name]: to };
      setMoved(all);
      clearTimeout(timer.current);
      timer.current = window.setTimeout(() => {
        timer.current = 0;
        const next = new URLSearchParams(set);
        // what is as at the start does not stand in the address
        for (const x of p.params) {
          const v = all[x.name] ?? asText(x.value);
          if (v === asText(x.start)) next.delete(x.name);
          else next.set(x.name, v);
        }
        send(params.set({ page, set: next.toString() }));
      }, LATER);
    },
  };
}

function Control({
  x,
  value,
  move,
}: {
  x: Param;
  value: string;
  move: (to: string) => void;
}) {
  if (x.range) {
    const [min, max, step] = x.range;
    return (
      <label>
        {x.label}
        <input
          type="range"
          min={min}
          max={max}
          step={step}
          value={value}
          onChange={e => move(e.target.value)}
        />
        <output>{value}</output>
      </label>
    );
  }
  if (x.choice)
    return (
      <label>
        {x.label}
        <select
          className="btn"
          value={value}
          onChange={e => move(e.target.value)}
        >
          {x.choice.map(c => (
            <option key={c} value={c}>
              {c || 'all'}
            </option>
          ))}
        </select>
      </label>
    );
  return (
    <label>
      <input
        type="checkbox"
        checked={value === '1'}
        onChange={e => move(e.target.checked ? '1' : '0')}
      />
      {x.label}
    </label>
  );
}

export function OwnPage({
  page,
  p,
  answered,
  error,
}: {
  page: string; // its address
  p: Answer;
  answered: boolean; // p is for what is set now
  error?: unknown;
}) {
  const world = useWorld(),
    ctx = useMemo<Context>(
      () => ({ world, meaning: p.meaning, own: p.own }),
      [world, p.meaning, p.own],
    ),
    { value, move } = useParams(page, p, answered);
  return (
    <Page className="own">
      <h1>
        {p.title} <Why of={`page ${p.title}`} />
      </h1>
      {p.about && (
        <p className="lead">
          <Line text={p.about} />
        </p>
      )}
      {!!p.params.length && (
        <form className="params" onSubmit={e => e.preventDefault()}>
          {p.params.map(x => (
            <span key={x.name}>
              <Control x={x} value={value(x)} move={to => move(x.name, to)} />
              <Why of={`param ${p.title}/${x.name}`} />
            </span>
          ))}
        </form>
      )}
      {error ? <Failed error={error} /> : <Blocks list={p.blocks} ctx={ctx} />}
    </Page>
  );
}
