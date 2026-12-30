#!/usr/bin/env python3
"""How long is an artist silent? A sign is a new round or a new picture in studio.db, or
the beginning or the end of the work. Pauses under 5 seconds are left out: these are the
pictures of one round. Usage: 02-pauses-between-signs.py STUDIO.DB ..."""
import sqlite3, statistics as st, sys

for f in sys.argv[1:]:
    c = sqlite3.connect(f"file:{f}?mode=ro", uri=True)
    pauses, longest = [], []
    for p, s, e in c.execute("SELECT id, started, ended FROM person WHERE id <> 'director' AND started > 0 AND ended > 0"):
        t = [s, e]
        for table in ("round", "picture"):
            t += [r[0] for r in c.execute(f"SELECT at FROM {table} WHERE person = ? AND at BETWEEN ? AND ?", (p, s, e))]
        t.sort()
        mine = [(b - a) / 60000 for a, b in zip(t, t[1:]) if b - a > 5000]
        pauses += mine
        longest.append(max(mine))
    pauses.sort()
    print(f"{len(longest)} works, {len(pauses)} pauses: 95 % under {pauses[int(len(pauses) * .95)]:.1f} min, "
          f"the longest of a work: median {st.median(longest):.1f} min")
    for limit in (10, 15, 20):
        print(f"  over {limit} min: {sum(x > limit for x in pauses)} pauses, in {sum(x > limit for x in longest)} works")
