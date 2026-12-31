const { site, tickets } = require("marginalia");

const small = new Set(["and", "for", "from", "into", "the", "with"]);
const words = t => t.title.toLowerCase().match(/[a-z]{3,}/g)
  ?.filter(w => !small.has(w)) ?? [];
const letter = w => w[0].toUpperCase();

module.exports = site("go-go-goja")
  .page("Index", p => p
    .at("/index")
    .about("Every word in the title of a ticket.")
    .folders(tickets(), t => words(t).map(letter), f => f
      .folders((t, [a]) => words(t).filter(w => letter(w) === a))));
