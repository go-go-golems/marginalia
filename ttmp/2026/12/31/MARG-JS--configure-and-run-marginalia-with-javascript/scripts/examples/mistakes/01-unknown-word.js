const { site, by } = require("marginalia");

module.exports = site("Shop")
  .tickets(t => t.folder(by.month));
