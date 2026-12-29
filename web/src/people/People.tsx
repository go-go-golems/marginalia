// A circle for everybody who is here. Mine opens a form for my name and colour.
import { type FormEvent, useRef, useState } from 'react';
import { api, why } from '../api/client.ts';
import type { Person, Place } from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { open } from '../navigation/open.ts';
import { useOutside } from '../shell/Menu.tsx';
import { useServer, useWorld } from '../state/selectors.ts';
import { useApp, useSend } from '../state/store.ts';
import { srcURL } from '../text/world.ts';
import { called, COLOURS } from './flags.ts';

const initial = (p: { name: string }) => [...(p.name || '?')][0]!.toUpperCase();
// somebody can have several windows: one circle, for one that shows a file
function each(others: Place[]) {
  const out = new Map<string, Place>();
  for (const p of others) if (!out.get(p.id)?.path) out.set(p.id, p);
  return [...out.values()];
}

export function People() {
  const { me } = useServer(),
    others = useApp(s => s.people);
  return (
    <span id="people" role="group" aria-label="People">
      {each(others).map(p => (
        <Other key={p.id} p={p} />
      ))}
      {me && <Me me={me} />}
    </span>
  );
}
function Other({ p }: { p: Place }) {
  const send = useSend(),
    world = useWorld(),
    about = `${called(p)} ${p.path ? 'is reading ' + lastPart(p.path) : 'is here'}`,
    line = (p.from ?? p.point)?.[0];
  return (
    <button
      type="button"
      className={'face person-' + p.colour}
      title={about}
      aria-label={about}
      onClick={() => p.path && send(open(srcURL(world, p.path, line, 0, p.at)))}
    >
      {initial(p)}
    </button>
  );
}
function Me({ me }: { me: Person }) {
  const [asking, ask] = useState(false),
    about = me.name ? `You are ${me.name}` : 'Say who you are';
  return (
    <>
      <button
        type="button"
        className={'face me person-' + me.colour}
        title={about}
        aria-label={about}
        onClick={() => ask(true)}
      >
        {initial(me)}
      </button>
      {asking && <WhoAmI me={me} close={() => ask(false)} />}
    </>
  );
}

function WhoAmI({ me, close }: { me: Person; close: () => void }) {
  const [save] = api.useMeMutation(),
    [name, setName] = useState(me.name),
    [colour, setColour] = useState(me.colour),
    [error, setError] = useState(''),
    box = useRef<HTMLFormElement>(null);
  useOutside(box, close);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    try {
      await save({ name, colour }).unwrap();
      close();
    } catch (x) {
      setError(why(x));
    }
  };
  return (
    <form
      className="menu who"
      ref={box}
      onSubmit={submit}
      onKeyDown={e => e.key === 'Escape' && close()}
    >
      <input
        className="field"
        autoFocus
        aria-label="Your name"
        placeholder="Your name"
        maxLength={40}
        value={name}
        onChange={e => setName(e.target.value)}
      />
      <div className="colours" role="group" aria-label="Your colour">
        {COLOURS.map(c => (
          <button
            type="button"
            key={c}
            className={'face person-' + c}
            aria-label={'Colour ' + (c + 1)}
            aria-pressed={c === colour}
            onClick={() => setColour(c)}
          />
        ))}
      </div>
      <p className={error ? 'wait' : 'dim'} role={error ? 'alert' : undefined}>
        {error || 'Others see it at your comments.'}
      </p>
      <button className="btn primary">Save</button>
    </form>
  );
}
