// The ID of a ticket, as a link to its page
export const link = t => `[${t.id}](/ticket/${encodeURIComponent(t.id)})`;

// "5 of 6 done", or nothing for a ticket without tasks
export const done = t => {
  const all = t.open + t.done;
  return all ? `${t.done} of ${all} done` : null;
};
