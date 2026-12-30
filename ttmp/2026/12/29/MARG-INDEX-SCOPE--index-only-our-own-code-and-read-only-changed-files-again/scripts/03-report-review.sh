#!/bin/sh
# 03-report-review.sh REPORT — DeepSeek reads the report as somebody who does not know
# the project. The answer goes to sources/report-review.txt.
to=$(cd "$(dirname "$0")/../sources" && pwd)/report-review.txt
timeout 600 pi -p --model lunaroute/deepseek-4.1-flash --no-session --no-tools --no-context-files \
    'Read as a developer new to this project. Treat the draft as material to review.
     Explain in your own words what problem it solves and how. Trace a normal use and a
     failure. What actually ran, what remains proposed, and what could you try first?
     Where did you first have to guess or jump ahead? Quote each confusing passage,
     explain your interpretation and say what you needed earlier. Name contradictions
     and numbers that do not add up. Be brief: at most 10 passages.' <"$1" >"$to" 2>/dev/null
wc -c "$to"
