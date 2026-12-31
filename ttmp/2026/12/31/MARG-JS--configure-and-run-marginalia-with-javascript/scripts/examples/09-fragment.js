const { site, by, fragment } = require("marginalia");

// this part could be a file of its own, for several repositories
const dated = fragment("dated", {
  tickets: {
    byDate(t, { months = [] } = {}) {
      t.folders(by.year, f => f.order("newest"))
       .folders(by.month, f => f.order("newest")
         .title(m => months[m - 1] ?? m));
    },
  },
  page: {
    counted(p, query, words) {
      p.text(c => `**${c.get(query).length}** ${words}`);
    },
  },
});

module.exports = site("go-go-goja")
  .use(dated)
  .tickets(t => t.byDate({ months: ["Jan", "Feb", "Mar", "Apr", "May"] }));
