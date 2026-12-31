const { site, by } = require("marginalia");
const { open } = require("marginalia/live");

const m = open(".", site("Shop").tickets(t => t.folders(by.topic)));

m.on("comment", c => {
  if (/\btypo\b/i.test(c.text)) m.doing(`Typo in ${c.path}:${c.line}`);
});
m.serve({ port: 8767 });
