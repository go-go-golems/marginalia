const { site, by } = require("marginalia");

module.exports = site("go-go-goja")
  .tickets(t => t.folders(by.month));
