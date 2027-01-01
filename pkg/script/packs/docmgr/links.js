// The ID of a ticket in a text. An ID that no ticket has stays a word, and so does "UTF-8"
const NUMBER = /-\d+$/;

export const links = s =>
  s.link('ticket', l =>
    l.match(/\b[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+\b/).to(
      ([id], repo) =>
        repo.ticket(id) ??
        // people write GOJA-036 for GOJA-036-MOVE-JS
        (NUMBER.test(id) ? repo.ticket(t => t.id.startsWith(id + '-')) : null),
    ),
  );
