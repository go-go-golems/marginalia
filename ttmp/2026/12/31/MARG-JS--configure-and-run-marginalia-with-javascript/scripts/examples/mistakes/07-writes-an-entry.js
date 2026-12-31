const { site } = require("marginalia");
module.exports = site("Shop").tickets(t => t.where(x => (x.title = "mine")));
