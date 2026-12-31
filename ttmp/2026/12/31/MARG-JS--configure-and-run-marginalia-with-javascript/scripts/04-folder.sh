#!/bin/sh
# Mistakes that a folder .marginalia.d makes possible, and two details of keys and numbers.
# 04-folder.sh OUT REPOSITORY, after 01-build.sh OUT. The repository is only read.
run=$(cd "$1" && pwd)/run-spike
repo=$2
top=$(mktemp -d)
trap 'rm -r "$top"' EXIT
cd "$top" || exit 1
file() { mkdir -p "$(dirname "$1")"; cat > "$1"; }
show() { echo; echo "== $1"; shift; timeout 20 "$run" "$@" 2>&1 | cut -c1-400; }

echo 'import { site } from "marginalia"; export default site("A");' | file sites/.marginalia.d/10-a.js
echo 'import { site } from "marginalia"; export default site("B");' | file sites/.marginalia.d/20-b.js
show "two files give a site" sites/.marginalia.d

echo 'export const months = ["January"];' | file part/.marginalia.d/months.js
show "a file that is no part" part/.marginalia.d

file twice/.marginalia.d/20-tickets.js <<'X'
import { by } from "marginalia";
export default s => s
  .tickets(t => t.folders(by.year));
X
file twice/.marginalia.d/40-more.js <<'X'
import { by } from "marginalia";
export default s => s.tickets(t => t.folders(by.month));
X
show "tickets in two files" twice/.marginalia.d

file pages/.marginalia.d/10-a.js <<'X'
export default s => s.page("A", p => p.at("/a").text("a"));
X
file pages/.marginalia.d/20-b.js <<'X'
export default s => s.page("B", p => p.at("/a").text("b"));
X
show "two pages with one address" pages/.marginalia.d

echo 'export const monthName = m => m;' | file name/.marginalia.d/lib/months.js
file name/.marginalia.d/10-a.js <<'X'
import { by } from "marginalia";
import { monthNam } from "./lib/months.js";

export default s => s.tickets(t => t.folders(by.month, f => f.title(monthNam)));
X
show "a name that the other file does not export" name/.marginalia.d

echo 'import { x } from "./lib/moths.js"; export default s => s.lead(x);' | file missing/.marginalia.d/10-a.js
show "a file that does not exist" missing/.marginalia.d

echo '{ "secret": 1 }' | file outside/secret.json
echo 'import x from "../../secret.json"; export default s => s.lead(x);' | file outside/repo/.marginalia.d/10-a.js
show "a file outside of the repository" outside/repo/.marginalia.d
ln -s ../../../secret.json outside/repo/.marginalia.d/link.json
echo 'import x from "./link.json"; export default s => s.lead(x);' | file outside/repo/.marginalia.d/10-a.js
show "the same through a symbolic link" outside/repo/.marginalia.d
echo "import x from \"$top/outside/secret.json\"; export default s => s.lead(x);" | file outside/repo/.marginalia.d/10-a.js
show "the same with its full path" outside/repo/.marginalia.d

echo 'import _ from "lodash"; export default s => s.lead("x");' | file package/.marginalia.d/10-a.js
show "a package" package/.marginalia.d

file circle/.marginalia.d/lib/a.js <<'X'
import { b } from "./b.js";
export const a = b + 1;
X
file circle/.marginalia.d/lib/b.js <<'X'
import { a } from "./a.js";
export const b = a + 1;
X
echo 'import { a } from "./lib/a.js"; export default s => s.lead(String(a));' | file circle/.marginalia.d/10-a.js
show "two files that need each other" circle/.marginalia.d

printf 'export default s => s\n  .lead("x"\n  .guide("y");\n' | file syntax/.marginalia.d/10-a.js
show "a bracket is missing" syntax/.marginalia.d

file rule/.marginalia.d/lib/month.js <<'X'
// the third line is wrong

export const month = x => x.dat.slice(5, 7);
X
file rule/.marginalia.d/10-a.js <<'X'
import { month } from "./lib/month.js";
export default s => s.tickets(t => t.folders(month));
X
show "a rule in another file fails later" rule/.marginalia.d "$repo" folders

echo 'const { by } = require("marginalia"); module.exports = s => s.tickets(t => t.folders(by.status));' | file old/.marginalia.d/10-a.js
show "require and module.exports, without a site" old/.marginalia.d

file keys/.marginalia.js <<'X'
const { site } = require("marginalia");
const KEYS = [".", "..", "-", "~a", "a/b", null];
let n = 0;
module.exports = site("x").tickets(t => t.where(() => n < 6).folders(() => KEYS[n++]));
X
echo; echo "== addresses of odd keys"
"$run" keys/.marginalia.js "$repo" folders 2>/dev/null | grep -o '"key":[^,]*\|"to":"[^"]*"' | paste - -
file zero/.marginalia.js <<'X'
const { site, tickets } = require("marginalia");
module.exports = site("x").page("P", p => p.at("/p").list(tickets().take(0)));
X
show "take(0) gives nothing" zero/.marginalia.js "$repo" page P
