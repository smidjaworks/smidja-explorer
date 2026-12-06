import json,subprocess,sys
def load(rev):
    return json.loads(subprocess.check_output(["git","show",rev+":design/canvas/project/canvas.json"]))
base,ours,theirs=[load(r) for r in sys.argv[1:4]]
def diff(a,b,name):
    print("==",name)
    for k in a:
        if k not in ("boards",) and a[k]!=b.get(k): print(" top-level changed:",k)
    ab,bb=a["boards"],b["boards"]
    for k in bb:
        if k not in ab: print(" + ",k,bb[k].get("title"),bb[k].get("page"),bb[k].get("x"),bb[k].get("y"))
        elif ab[k]!=bb[k]:
            ch={f:(ab[k].get(f),bb[k].get(f)) for f in set(ab[k])|set(bb[k]) if ab[k].get(f)!=bb[k].get(f)}
            print(" ~ ",k,ch)
    for k in ab:
        if k not in bb: print(" - ",k,ab[k].get("title"))
diff(base,ours,"branch")
diff(base,theirs,"main")
