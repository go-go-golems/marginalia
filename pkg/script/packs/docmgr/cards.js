// What a card says when the pointer rests on a ticket, or on a text of a ticket. All other
// texts have the card of Marginalia
import { bullets, files } from './lib/texts.js';
import { done, link } from './lib/tickets.js';

const chapters = d => d.sections.filter(x => x.level === 2);

// of: gives the ticket of what the pointer rests on
const ticket = of => c =>
  c
    .text(x => `**${of(x).title}**`)
    .text(x => of(x).about)
    .facts({
      Ticket: x => link(of(x)),
      Status: x => of(x).status,
      Tasks: x => done(of(x)),
      Topics: x => of(x).topics.join(', '),
      Begun: x => of(x).date,
    })
    .facts(x => of(x).fields); // what the repository adds with .field(…)

const TASK = /^\s*- \[ \] (.*?)\s*(?:<!--.*)?$/gm;
const open = d =>
  [...(d.sections[0]?.text ?? '').matchAll(TASK)].map(([, task]) => task);

const last = changelog => {
  const entry = chapters(changelog).at(-1);
  return entry
    ? `**${entry.title}**\n\n${entry.text.split(/^### Related/m)[0].trim()}`
    : '';
};

const called = name => d => d.ticket && d.name === name;

export const cards = s =>
  s
    .card(
      'ticket',
      ticket(t => t),
    )
    // index.md is what a ticket says about itself
    .card('text', c =>
      c.where(d => d.path === d.ticket?.path).use(ticket(d => d.ticket)),
    )
    .card('text', c =>
      c
        .where(called('tasks.md'))
        .text(d => `**Tasks: ${d.ticket.title}**`)
        .facts({ Ticket: d => link(d.ticket), Tasks: d => done(d.ticket) })
        .text(d => bullets(open(d))),
    )
    .card('text', c =>
      c
        .where(called('changelog.md'))
        .text(d => `**Changes: ${d.ticket.title}**`)
        .facts({
          Ticket: d => link(d.ticket),
          Entries: d => chapters(d).length,
        })
        .text(last),
    )
    // guides, references and so on
    .card('text', c =>
      c
        .where(d => d.ticket && d.front.DocType)
        .text(d => `**${d.title}**`)
        .text(d => d.front.Summary || d.about)
        .facts({
          Ticket: d => link(d.ticket),
          Kind: d => d.front.DocType,
          Changed: d => d.front.LastUpdated?.slice(0, 10),
          Words: d => d.words,
          'What for': d => d.front.WhatFor,
          'When to read': d => d.front.WhenToUse,
          Files: files,
        })
        .text(d => bullets(chapters(d).map(x => x.title))),
    );
