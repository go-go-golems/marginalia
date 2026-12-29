#!/bin/sh
# 01-design-review.sh DOCUMENT NAME — DeepSeek reviews a design without other
# knowledge. The answer goes to sources/NAME.txt.
to=$(cd "$(dirname "$0")/../sources" && pwd)/$2.txt
timeout 600 pi -p --model lunaroute/deepseek-4.1-flash --no-session --no-tools \
    --no-context-files \
    'You have no tools and no files. The complete design is above. Review it for an
     experienced Go and React developer who will build it. List at most 15 points,
     the most important first. For each: quote the sentence, say what goes wrong in
     which concrete case, and what to do instead. Look for: claims about browsers,
     HTTP, SQLite, git, clang, Go, React or Redux that are false; steps that cannot be
     done in this order; behaviour that is not decided; things that will be lost from
     the present program. Separate what you know from what has to be checked. Do not
     ask for features outside the stated scope. End with the places where you had to
     guess what is meant.' <"$1" >"$to" 2>/dev/null
wc -c "$to"
