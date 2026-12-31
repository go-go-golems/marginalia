const { site } = require("marginalia");

module.exports = site("Shop").tickets(t => t
  .folders(x => x.owner.name));
