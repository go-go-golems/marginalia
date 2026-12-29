#!/usr/bin/env python3
"""02-compare-servers.py — asks the reader in Python and marginalia for the same
things and compares the answers.
  02-compare-servers.py [OLD NEW]     default: ports 8767 and 8768
Values are compared, not bytes. Links of a file are compared as places and names,
because their numbers are given in another order.

JavaScript is counted apart: the Python reader made links of words inside strings,
marginalia does not, and finds the code inside `${}`."""

import collections, http.client, json, sys, time
from concurrent.futures import ThreadPoolExecutor
from urllib.parse import quote
import threading

OLD, NEW = (int(x) for x in (sys.argv[1:] or (8767, 8768)))
here = threading.local()


def get(port, path):
    if not hasattr(here, "c"):
        here.c = {}
    for again in (1, 0):
        c = here.c.setdefault(port, http.client.HTTPConnection("127.0.0.1", port, timeout=60))
        try:
            c.request("GET", "/api/" + path)
            r = c.getresponse()
            return r.status, json.loads(r.read())
        except (http.client.HTTPException, OSError):
            c.close()
            del here.c[port]
            if not again:
                raise


def key(x):
    return json.dumps(x, sort_keys=True)


def whole(x):
    """1 and true are the same, in every depth."""
    if isinstance(x, dict):
        return {k: bool(v) if k == "ask" else whole(v) for k, v in x.items()}
    return [whole(v) for v in x] if isinstance(x, list) else x


def plain(path, x):
    """An answer without what may differ."""
    if not isinstance(x, dict):
        return sorted(x, key=key) if path == "old" else x
    x = dict(x)
    if "links" in x:
        ids = [n["id"] for n in x["names"]]
        x["links"] = sorted([l, c, ids[k], h] for l, c, k, h in x["links"])
        x["names"] = sorted(x["names"], key=key)
    if path.startswith("state"):  # the two notice changes in different ways
        for k in ("comments", "app", "watching", "doing", "tree", "me"):
            x.pop(k, None)
    for t in x.get("threads", ()) if isinstance(x.get("threads"), list) else ():
        if t.get("line") is None:
            t.pop("at", None), t.pop("to", None)
    if x.get("files") in ([], None):
        x.pop("files", None), x.pop("beside", None)
    if "error" in x:
        x["error"] = ""
    return x


def differ(a, b, at=""):
    """The first places where two values differ."""
    if isinstance(a, dict) and isinstance(b, dict):
        for k in sorted(set(a) | set(b)):
            if k not in a or k not in b:
                yield f"{at}.{k}: only in the {'old' if k in a else 'new'}: {str((a if k in a else b)[k])[:90]}"
            else:
                yield from differ(a[k], b[k], f"{at}.{k}")
    elif isinstance(a, list) and isinstance(b, list):
        if len(a) != len(b):
            sa, sb = {key(x) for x in a}, {key(x) for x in b}
            yield f"{at}: {len(a)} and {len(b)}; old only {[*(sa - sb)][:2]}, new only {[*(sb - sa)][:2]}"[:500]
        else:
            for i, (x, y) in enumerate(zip(a, b)):
                yield from differ(x, y, f"{at}[{i}]")
    elif a != b or type(a) is not type(b):
        yield f"{at}: {str(a)[:90]!r} and {str(b)[:90]!r}"


def compare(path):
    (c1, a), (c2, b) = get(OLD, path), get(NEW, path)
    if path == "work":  # collections instead of labs and reports
        by = {c["name"]: c["texts"] for c in b.pop("collections")}
        for k, name in (("labs", "Labs"), ("reports", "Reports")):
            b[k] = [{f: t[f] for f in a[k][0]} for t in by[name]]
        a.pop("dirty"), b.pop("dirty")
    out = [] if c1 == c2 else [f": status {c1} and {c2}"]
    return path, out or list(differ(plain(path, whole(a)), plain(path, whole(b))))


state = get(OLD, "state")[1]
paths = ["state", "work", "threads", "old", "files", "find?q=map", "find?q=st", "find?q=Page", "file?path=../x",
         "file?path=nothing", "name?id=nothing", "state?base=lab-03", "commit?id=nothing"]
PICTURE = (".png", ".jpg", ".gif", ".pdf")  # their bytes are no text
paths += [f"file?path={quote(p)}" for p in state["files"] if not p.endswith(PICTURE)]
paths += [f"commit?id={c['id']}" for c in get(OLD, "work")[1]["log"][:15]]
tags = state["tags"]
for t in (tags[0], tags[len(tags) // 2], tags[-1]):
    paths.append(f"files?at={t}")
    paths += [f"file?at={t}&path={quote(p)}" for p in get(OLD, f"files?at={t}")[1] if not p.startswith("ttmp/") and not p.endswith(PICTURE)]
old = get(OLD, "old")[1]
paths += [f"file?path={quote(p)}" for p in old[:: max(1, len(old) // 60)]]
names = set()
for p in state["files"]:
    if p.endswith((".c", ".h", ".S", ".py", ".js", ".sh", ".ld", ".mjs")):
        names |= {n["id"] for n in get(OLD, f"file?path={quote(p)}")[1]["outline"]}
names = sorted(names)
paths += [f"name?id={quote(i)}" for i in names[:: max(1, len(names) // 700)]]
begin, bad = time.time(), collections.Counter()
with ThreadPoolExecutor(3) as pool:
    for path, ds in pool.map(compare, paths):
        if ds and all(".js" in d or ".mjs" in d or d.startswith((".links[", ".names["))
                      for d in (path + d for d in ds)):
            bad["JavaScript"] += 1
        elif ds:
            bad[path.split("?")[0]] += 1
            if bad[path.split("?")[0]] <= 12:
                print(path, *ds[:3], sep="\n    ")
print(f"{len(paths)} questions, {sum(bad.values())} answered differently {dict(bad)}, {time.time() - begin:.0f} s")
