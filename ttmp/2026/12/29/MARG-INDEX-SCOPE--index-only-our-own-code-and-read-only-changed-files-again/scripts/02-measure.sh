#!/bin/sh
# 02-measure.sh PROGRAM REPOSITORY TEXT OTHER-TEXT CODE — how long a page of TEXT takes
# at first, again, after OTHER-TEXT and after CODE have changed. It changes files, so
# REPOSITORY is a copy. XDG_CONFIG_HOME and XDG_CACHE_HOME are folders for this, too.
cd "$2" || exit 1
"$1" serve --port 8771 >/dev/null 2>&1 &
p=$!
trap 'kill $p; git checkout -q -- "$4" "$5"' EXIT
sleep 1.5
t() {
    curl -s -o /dev/null -m 60 -w "$1: %{http_code} %{time_total} s\n" \
        "http://127.0.0.1:8771/api/$2"
}
page="file?path=$3"
t "first" "$page"
t "again" "$page"
t "again" "$page"
for i in 1 2 3; do
    echo "one more line" >>"$4"; sleep 1.2
    t "a text changed" "$page"
    echo "/* x */" >>"$5"; sleep 1.2
    t "code changed" "$page"
done
t "again" "$page"
t "lists and tickets, first" work
t "lists and tickets, again" work
for i in 1 2; do
    echo "one more line" >>"$4"; sleep 1.2
    t "lists and tickets, a text changed" work
done
grep VmHWM /proc/$p/status
