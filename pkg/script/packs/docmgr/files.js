// What the list of files at the left calls the texts of a ticket
export const files = s =>
  s.sidebar(b =>
    b
      .file('ttmp/**/{README,index,tasks,changelog}.md', f =>
        f.label(d => d.name.replace('.md', '')),
      )
      .file('ttmp/**/*[dD]iary*.md', f =>
        f.label(d => d.title).side(d => d.front.LastUpdated?.slice(5, 10)),
      )
      .file('ttmp/**/*.md', f => f.label(d => d.title)),
  );
