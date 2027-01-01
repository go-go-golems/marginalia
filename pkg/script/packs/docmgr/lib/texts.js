const MANY = 8,
  LONG = 200; // letters

// "1 ticket", "2 tickets"
export const count = (n, what) => `${n} ${what}${n === 1 ? '' : 's'}`;

// the beginning of a paragraph, which ends with a word
export const short = text => {
  const line = text.replace(/\s+/g, ' ');
  return line.length > LONG ? line.slice(0, LONG).replace(/ \S*$/, ' …') : line;
};

// a list in Markdown; of a long one, the beginning
export const bullets = all => {
  const some = all.slice(0, MANY).map(x => `- ${x}`);
  if (all.length > MANY) some.push(`- and ${all.length - MANY} more`);
  return some.join('\n');
};

// What the block at the top of a text calls RelatedFiles: records with a path, or paths.
// Some begin with repo:// or with a folder outside, so only their end is shown. Marginalia
// makes a link of it, if there is one file that it can mean
export const files = d => {
  const all = [d.front.RelatedFiles ?? []]
      .flat()
      .map(x => String(x?.Path ?? x).replace(/^\w+:\/\//, ''))
      .filter(x => /\w$/.test(x)),
    short = [...new Set(all.map(x => x.split('/').slice(-2).join('/')))],
    more = short.length - MANY;
  return (
    short
      .slice(0, MANY)
      .map(x => `\`${x}\``)
      .join(', ') + (more > 0 ? ` and ${more} more` : '')
  );
};
