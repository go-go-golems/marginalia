const { site } = require("marginalia");

module.exports = site("go-go-goja").tickets(t => t
  .where(x => x.status !== "draft")
  .order("newest")
  .folders(x => x.topics, f => f
    .title(topic => topic[0].toUpperCase() + topic.slice(1))
    .about((topic, some) => {
      const open = some.filter(x => x.status === "active").length;
      return `${open} of ${some.length} are still active.`;
    })
    .order("size")
    .rest("Without a topic")));
