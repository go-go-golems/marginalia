const { site } = require("marginalia");
const RFC = "https://www.rfc-editor.org/rfc/rfc";

module.exports = site("go-go-goja")
  .link("ticket", l => l
    .match(/\bX?GOJA-\d+\b/)
    .to((m, repo) => repo.ticket(m[0]))
    .hint((m, t) => `${t.title} (${t.status})`)
    .must())
  .link("standard", l => l
    .match(/\bRFC ?(\d{3,5})\b/)
    .to(m => RFC + m[1]))
  .link("pull request", l => l
    .match(/\bPR #(\d+)\b/)
    .to(m => "https://github.com/go-go-golems/go-go-goja/pull/" + m[1]));
