const { site } = require("marginalia");

module.exports = site("Shop")
  .collection("Labs", c => c.one("Lab"))
  .link("ticket", l => l.match(/SHOP-\d+/));
