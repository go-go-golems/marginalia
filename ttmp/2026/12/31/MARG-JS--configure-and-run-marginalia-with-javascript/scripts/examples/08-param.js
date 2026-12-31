const { site, tickets, param } = require("marginalia");

const many = param("many", p => p.range(5, 50, 5).label("How many"));
const status = param("status", p => p.choice("any", "active", "complete"));

const wanted = tickets()
  .where((t, { params }) =>
    params.status === "any" || t.status === params.status)
  .newest()
  .take(({ params }) => params.many);

module.exports = site("go-go-goja")
  .page("Recent work", p => p
    .at("/recent").param(many).param(status)
    .list(wanted, t => ({ side: `${t.id} · ${t.status}` })));
