#!/bin/sh
# 01-design-review.sh DOCUMENT NAME — DeepSeek reviews a design without other
# knowledge. The answer goes to sources/NAME.txt.
to=$(cd "$(dirname "$0")/../sources" && pwd)/$2.txt
timeout 600 pi -p --model lunaroute/deepseek-4.1-flash --no-session --no-tools \
    --no-context-files \
    'You have no tools and no files. The complete design is above. Review it for an
     experienced Go developer who will build it. List at most 12 points, the most
     important first. For each: quote the sentence, say what goes wrong in which
     concrete case, and what to do instead. Look for: false claims about Go, clang
     or file stamps; races; results that are out of date or wrong after a change;
     patterns that fit too much or too little; comparisons that would not show a
     mistake; steps that cannot be done in this order; behaviour that is not
     decided. Separate what you know from what has to be checked. Do not ask for
     features outside the stated scope. End with the places where you had to guess
     what is meant.' <"$1" >"$to" 2>/dev/null
wc -c "$to"
