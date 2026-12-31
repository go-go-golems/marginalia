const { site, tickets } = require("marginalia");

module.exports = site("go-go-goja")
  .card("ticket", c => c
    .text(t => `**${t.title}**`)
    .facts({
      Status: t => t.status,
      Begun: t => t.date,
      Topics: t => t.topics.join(", "),
      "Open tasks": t => t.open || null,
    })
    .text((t, { get }) => {
      const same = get(tickets()).filter(x => x.date === t.date);
      return `${same.length - 1} other tickets began on this day.`;
    }))
  .card("text", c => c
    .where(d => d.ticket)
    .own()
    .facts({
      Ticket: d => `${d.ticket.id}, ${d.ticket.title}`,
      Status: d => `${d.ticket.status}, ${d.ticket.open} tasks open`,
    }))
  .card("symbol", c => c
    .where(s => s.path.startsWith("pkg/xgoja/"))
    .own()
    .text("Part of xgoja. See `pkg/xgoja/doc.go`."));
