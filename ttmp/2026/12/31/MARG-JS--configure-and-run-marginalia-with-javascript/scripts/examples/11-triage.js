const { open } = require("marginalia/live");
const m = open();

m.doing("Answer what waits");
for (const c of m.comments.wait()) {
  console.log(`${c.id} ${c.path}:${c.line} ${c.text}`);
  if (c.line === 2) c.reply("The value 0 says that nothing failed.");
}
console.log(m.comments.waiting().length, "left");
m.doing();
