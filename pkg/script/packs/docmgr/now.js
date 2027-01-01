// The page "Now": what is not finished
import { tickets } from 'marginalia';
import { count } from './lib/texts.js';

const MANY = 30;
const active = tickets()
    .where(t => t.status === 'active')
    .newest(),
  open = active.where(t => t.open),
  finished = active.where(t => !t.open && t.done);

const first = (all, what) =>
  `${count(all.length, 'active ticket')} ${what}.` +
  (all.length > MANY ? ` These are the newest ${MANY}.` : '');

export const now = s =>
  s.page('Now', p =>
    p
      .at('/now')
      .about('What is not finished.')
      .section('Open tasks', x =>
        x
          .text(c => first(c.get(open), 'with open tasks'))
          .list(open.take(MANY), t => ({
            side: `${t.id} · ${t.open} open, ${t.done} done`,
          })),
      )
      .section('Nothing left to do', x =>
        x
          .text(c => first(c.get(finished), 'where all tasks are done'))
          .list(finished.take(MANY), t => ({ side: t.id })),
      ),
  );
