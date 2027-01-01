export const STEP = /^Step\b/;
const HASH = /\b(?=[a-f]*\d)[0-9a-f]{7,40}\b/g;

// The steps of a diary, the oldest first
export const steps = d => d.sections.filter(x => STEP.test(x.title));

// "Commit `e4bd983`, `658813f`", or "" for a step without one
export const commits = step => {
  const line = /^\*\*Commit[^\n]*?:\*\*(.*)$/m.exec(step.text)?.[1] ?? '',
    all = [...new Set(line.match(HASH))];
  return all.length ? 'Commit ' + all.map(h => `\`${h}\``).join(', ') : '';
};

// The first paragraph of a step, but not what was asked for
export const begins = step =>
  step.text
    .split(/^(?=#)/m)
    .filter(x => !/^#+ Prompt/.test(x))
    .flatMap(x => x.replace(/^#.*/, '').split(/\n\s*\n/))
    .map(x => x.trim())
    .find(x => x && !/^(```|\*\*|[>|])/.test(x)) ?? '';
