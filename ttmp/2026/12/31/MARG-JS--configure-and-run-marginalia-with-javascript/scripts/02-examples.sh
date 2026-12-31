#!/bin/sh
# Runs all examples: 02-examples.sh OUT REPOSITORY
# OUT is that of 01-build.sh. The repository needs tickets, and it is only read.
here=$(cd "$(dirname "$0")" && pwd)
run=$(cd "$1" && pwd)/run-spike
repo=$2
cd "$here/examples" || exit 1
show() { echo; echo "== $*"; timeout 20 "$run" "$@" 2>&1 | cut -c1-600; }
for f in 01-*.js 07-*.js 10-*.js; do show "$f"; done
for f in 02-*.js 03-*.js 04-*.js 09-*.js; do show "$f" "$repo" folders; done
show 05-page.js "$repo" page Security
show 08-param.js "$repo" page "Recent work" '{"many":5,"status":"active"}'
text=$(mktemp)
printf 'See GOJA-068 and GOJA-9999, RFC 9110 and RFC9110.\nPR #106 did it, issue #12 not.\n' > "$text"
show 06-links.js "$repo" links "$text"
show 12-word-index.js "$repo" page Index
show 13-symbols.js "$(git rev-parse --show-toplevel)" page Handlers
show 14-cards.js "$repo" card ticket GOJA-068
show 14-cards.js "$repo" card ticket GOJA-9999
show 14-cards.js "$repo" card text "$(cd "$repo" && ls ttmp/*/*/*/GOJA-068*/design*/*.md | head -1)"
show 15-diary.js "$(git rev-parse --show-toplevel)" view "$(cd "$(git rev-parse --show-toplevel)" && ls ttmp/2026/12/30/MARG-STUDIO*/reference/*diary*.md)"
show 16-folder/.marginalia.d "$repo" folders
show 16-folder/.marginalia.d "$repo" page "Open security"
show 17-sidebar.js "$(git rev-parse --show-toplevel)" labels
for f in mistakes/0[12568]*.js; do show "$f"; done
for f in mistakes/0[347]*.js; do show "$f" "$repo" folders; done
show mistakes/09-*.js "$repo" links "$text"
rm "$text"
echo 'while (true) {}' > "$1/loop.js"
show "$1/loop.js"
echo; echo "== times, with the tickets once, 14 times and 68 times"
for n in 1 14 68; do "$run" 03-levels.js "$repo" times $n; done
