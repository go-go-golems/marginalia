const { site } = require("marginalia");

const commit = /\*\*Commit \(code\):\*\* *(.+)/;

module.exports = site("Marginalia")
  .view("Diary", v => v
    .files("ttmp/**/reference/*diary*.md")
    .head(h => h
      .own()
      .facts({
        Steps: d => d.sections.filter(s => /^Step/.test(s.title)).length,
        Words: d => d.sections.filter(s => s.level === 2)
          .reduce((n, s) => n + s.words, 0),
        Changed: d => d.front.LastUpdated?.slice(0, 10),
      }))
    .section(/^Step \d+/, s => s
      .order("newest")
      .about(x => commit.exec(x.text)?.[1] ?? "no commit")
      .fold((x, all) => x !== all.at(-1)))
    .section(/^(Prompt Context|Technical details)$/, s => s.fold()));
