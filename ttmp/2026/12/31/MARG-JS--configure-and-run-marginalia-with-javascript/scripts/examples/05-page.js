const { site, tickets } = require("marginalia");

const security = tickets().where(t => t.topics.includes("security"));

module.exports = site("go-go-goja")
  .page("Security", p => p
    .at("/security")
    .about("What protects a host from the scripts that it runs.")
    .text(c => {
      const all = c.get(security), open = all.filter(t => t.open > 0);
      return `${all.length} tickets, ${open.length} with open tasks.`;
    })
    .section("Newest", s => s.list(security.newest().take(3)))
    .section("Open tasks", s => s.table(
      security.where(t => t.open > 0).newest().take(3),
      { Ticket: t => t.id, Title: t => t.title, Open: t => t.open })));
