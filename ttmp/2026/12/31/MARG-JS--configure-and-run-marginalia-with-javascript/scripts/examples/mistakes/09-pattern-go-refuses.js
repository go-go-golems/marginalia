const { site } = require("marginalia");
module.exports = site("Shop").link("a", l => l.match(/(?<=PR )#\d+/).to(() => "/"));
