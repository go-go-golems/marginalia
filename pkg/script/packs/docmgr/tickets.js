// The list of tickets, on its page and in the list of files at the left
import { dayName, monthName } from './lib/days.js';

const MANY = 30, // tickets in one list
  SOME = 3; // titles in one line

const unfinished = (_, tickets) => {
  const n = tickets.filter(t => t.open > 0).length;
  return n ? `${n} with open tasks` : '';
};

// what is in a folder that is closed
const titles = (_, tickets) => {
  const more = tickets.length - SOME;
  return (
    tickets
      .slice(0, SOME)
      .map(t => t.title)
      .join('; ') + (more > 0 ? `; and ${more} more` : '')
  );
};

export const tickets = s =>
  s.tickets(t =>
    t
      .order('newest')
      .folders(
        x => x.date.slice(0, 7),
        f => f.above(MANY).title(monthName).about(unfinished).order('newest'),
      )
      .folders(
        x => x.date,
        f => f.title(dayName).about(titles).order('newest'),
      ),
  );
