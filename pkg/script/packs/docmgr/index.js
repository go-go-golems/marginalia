// What makes the tickets of docmgr pleasant to read. Each part can be used alone:
//   import docmgr from "marginalia/docmgr";
//   export default s => s.use(docmgr.cards, docmgr.diary);
import { pack } from 'marginalia';
import { cards } from './cards.js';
import { diary } from './diary.js';
import { files } from './files.js';
import { links } from './links.js';
import { now } from './now.js';
import { records } from './records.js';
import { tickets } from './tickets.js';

export default pack('docmgr', p =>
  p
    .part(
      'tickets',
      'tickets in folders by day, and by month if they are many',
      tickets,
    )
    .part('links', 'the ID of a ticket in a text opens the ticket', links)
    .part('cards', 'cards for tickets and for the texts in them', cards)
    .part('diary', 'diaries begin with the newest step', diary)
    .part('files', 'titles in place of names in the list of files', files)
    .part('now', 'a page "Now": what is not finished', now)
    .part(
      'records',
      'steps and tasks can be found, and texts by type:…',
      records,
    ),
);
