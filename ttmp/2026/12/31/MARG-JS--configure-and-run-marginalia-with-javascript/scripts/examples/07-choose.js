const { site } = require("marginalia");

const ordinary = new Set(["run", "main", "init", "test"]);

module.exports = site("Glimmung OS").source(s => s
  .only("boot", "nucleus")
  .choose((word, all, text) => {
    if (ordinary.has(word)) return null;
    const near = all.find(n => text.includes(n.path.split("/")[0]));
    return near ?? all[0];
  }));
