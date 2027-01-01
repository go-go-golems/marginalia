// What one can search for inside of the texts: the steps of the diaries, and the tasks. And
// the kind of a text, which can be typed as type:design-doc
import { begins, commits, steps } from './lib/steps.js';
import { short } from './lib/texts.js';

const TASK = /^\s*[-*] \[([ xX])\] (.*?)\s*(?:<!--.*)?$/;

const tasks = d =>
  d.text.split('\n').map((line, i) => {
    const [, mark, title] = TASK.exec(line) ?? [];
    return title && { title, to: i + 1, done: mark !== ' ' };
  });

export const records = s =>
  s
    .records('Steps', 'ttmp/**/*[dD]iary*.md', d =>
      steps(d).map(x => ({
        title: x.title,
        to: x,
        about: short(begins(x)),
        commits: commits(x),
      })),
    )
    .records('Tasks', 'ttmp/**/tasks.md', tasks)
    .field('task', 'Tasks', r => (r.done ? 'done' : 'open'))
    .field('type', 'text', d => d.front.DocType)
    // what is still to do comes first
    .search('Tasks', f => f.rank(r => (r.done ? 0.6 : 1)));
