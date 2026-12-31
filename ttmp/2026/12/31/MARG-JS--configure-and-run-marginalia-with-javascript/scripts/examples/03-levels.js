const { site, by } = require("marginalia");

module.exports = site("go-go-goja").tickets(t =>
  t.folders(by.year)
   .folders(by.month, f => f.order("newest").title(m => MONTHS[m - 1]))
   .folders(by.prefix, f => f.above(20).order("size")));

const MONTHS = ["January", "February", "March", "April", "May", "June", "July",
  "August", "September", "October", "November", "December"];
