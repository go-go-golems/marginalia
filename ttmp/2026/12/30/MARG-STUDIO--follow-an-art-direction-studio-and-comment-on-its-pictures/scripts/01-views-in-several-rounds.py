#!/usr/bin/env python3
"""How many pictures show a view that occurs in more than one round? Without sheets and
without the art director's own pictures. Usage: 01-views-in-several-rounds.py STUDIO.DB ..."""
import collections, re, sqlite3, sys

def view(name):
    name = re.sub(r"\.\w+$", "", name)
    m = re.match(r"^r\d+-(.+)$|^round\d+/(.+)$", name)
    return (m[1] or m[2]) if m else name

for f in sys.argv[1:]:
    c = sqlite3.connect(f"file:{f}?mode=ro", uri=True)
    rounds, pictures = collections.defaultdict(set), []
    for person, key, name in c.execute("SELECT person, key, name FROM picture WHERE NOT sheet AND person <> 'director'"):
        v = person, view(name)
        rounds[v].add(key)
        pictures.append(v)
    again = sum(len(rounds[v]) > 1 for v in pictures)
    print(f"{again} of {len(pictures)} pictures, {sum(len(r) > 1 for r in rounds.values())} of {len(rounds)} views")
