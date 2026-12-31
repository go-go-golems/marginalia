const { site } = require("marginalia");

module.exports = site("Marginalia")
  .sidebar(b => b
    .file("ttmp/**/{README,index,tasks,changelog}.md", f => f
      .label(d => d.name.replace(".md", "")))
    .file("ttmp/**/*diary*.md", f => f
      .label("Diary")
      .side(d => d.front.LastUpdated?.slice(0, 10)))
    .file("ttmp/**/*.md", f => f
      .label(d => d.title)
      .side(d => d.front.Status)));
