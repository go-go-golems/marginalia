// A diary has one chapter for each step: "## Step 3: What was done". The last one is what
// a reader wants to see first
import { begins, commits, STEP, steps } from './lib/steps.js';
import { link } from './lib/tickets.js';

// parts of a step that matter for a review, and not for a first reading
const DETAILS =
  /^(Prompt [Cc]ontext|Technical [Dd]etails|Code review instructions.*|What warrants a second pair of eyes)$/;

const changed = d => d.front.LastUpdated?.slice(0, 10);

const head = d => {
  const n = steps(d).length,
    day = changed(d);
  return n < 2
    ? ''
    : `${n} steps, the newest first.` + (day ? ` Last changed on ${day}.` : '');
};

const newest = d => {
  const step = steps(d).at(-1);
  return step
    ? [`**${step.title}**`, begins(step), commits(step)].join('\n\n')
    : d.about;
};

export const diary = s =>
  s
    .view('Diary', v =>
      v
        .files('ttmp/**/*[dD]iary*.md')
        .head(h => h.own().text(head))
        .section(STEP, x =>
          x
            .order('newest')
            .about(commits)
            .fold((step, all) => step !== all.at(-1)),
        )
        .section(DETAILS, x => x.fold()),
    )
    .card('Diary', c =>
      c
        .text(d => `**Diary: ${d.ticket?.title ?? d.title}**`)
        .facts({
          Ticket: d => d.ticket && link(d.ticket),
          Steps: d => steps(d).length || null,
          Changed: changed,
        })
        .text(newest),
    );
