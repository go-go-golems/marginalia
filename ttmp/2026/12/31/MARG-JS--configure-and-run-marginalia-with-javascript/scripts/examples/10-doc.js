const { site, tickets } = require("marginalia");

module.exports = site("go-go-goja")
  .link("ticket", l => l
    .doc({
      text: "The name of a ticket opens its page.",
      example: "GOJA-069",
      see: "docs/tickets.md",
    })
    .match(/\bX?GOJA-\d+\b/)
    .to((m, repo) => repo.ticket(m[0])))
  .page("Security", p => p
    .doc(c => `Made from ${c.get(tickets()).length} tickets.`)
    .at("/security").text("…"));
