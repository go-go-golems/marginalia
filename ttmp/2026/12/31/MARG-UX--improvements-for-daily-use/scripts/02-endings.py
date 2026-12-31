# Which words would become links if every ending counted, and the repository has exactly such a file?
# python3 02-endings.py REPOSITORY…   With one repository, it also prints the most frequent of these words.
import re,subprocess,sys,os,collections
OLD=set('c h S ld py sh md mjs js jsx ts tsx css html txt cfg go mod yaml yml json toml sql'.split())
WORD=re.compile(r'(?:[\w.-]+/)*[\w.-]*[\w-]\.([A-Za-z]\w*)\b')
for root in sys.argv[1:]:
    files=[f for f in subprocess.run(['git','-C',root,'ls-files'],capture_output=True,text=True).stdout.split('\n') if f]
    base=collections.defaultdict(list)
    for f in files: base[os.path.basename(f)].append(f)
    new,places,texts,odd=collections.Counter(),0,0,collections.Counter()
    for f in files:
        if not f.endswith('.md'): continue
        try: s=open(os.path.join(root,f)).read()
        except (OSError,UnicodeDecodeError): continue
        texts+=1
        for m in WORD.finditer(s):
            w=m[0]
            if m[1] in OLD: places+=1; continue
            hit=[x for x in base.get(os.path.basename(w),[]) if x==w or x.endswith('/'+w.removeprefix('./'))]
            if len(hit)==1: new[m[1]]+=1; odd[w] += '/' not in w
    print(os.path.basename(root)[-12:],texts,'texts;',places,'places with a known ending; new:',sum(new.values()),dict(new.most_common(14)))
    if len(sys.argv)==2: print([w for w,n in odd.most_common(25)])
