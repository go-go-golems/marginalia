const { site, symbols } = require("marginalia");

const handlers = symbols("pkg/server/*.go")
  .where(s => s.kind === "function" && /^(get|post)[A-Z]/.test(s.name))
  .order((a, b) => (a.name < b.name ? -1 : 1));

module.exports = site("Marginalia")
  .page("Handlers", p => p
    .at("/handlers")
    .text(c => `The server has ${c.get(handlers).length} handlers.`)
    .table(handlers, {
      Handler: s => s.name,
      Place: s => `${s.path}:${s.line}`,
    }));
