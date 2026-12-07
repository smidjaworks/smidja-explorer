"""Three-way merge of design/canvas/project/canvas.json by board.
usage: python canvasmerge.py BASE_REV BRANCH_REV [THEIRS_REV=main] > merged.json
Takes THEIRS (main) whole, then applies the branch's own changes: boards added,
boards changed (field by field), boards removed, notes added/changed, order
entries inserted after the same predecessor. Prints conflicts to stderr."""
import json,subprocess,sys
def load(rev): return json.loads(subprocess.check_output(["git","show",rev+":design/canvas/project/canvas.json"]))
base,br=load(sys.argv[1]),load(sys.argv[2]); th=load(sys.argv[3] if len(sys.argv)>3 else "main")
out=json.loads(json.dumps(th))
def merge_map(key):
    b,o,t=base.get(key,{}),br.get(key,{}),out.setdefault(key,{})
    for k,v in o.items():
        if k not in b: 
            if k in t and t[k]!=v: print("CONFLICT add",key,k,file=sys.stderr)
            t[k]=v
        elif v!=b[k]:
            if k not in t: print("CONFLICT changed on branch, removed on main",key,k,file=sys.stderr); continue
            for f in set(v)|set(b[k]):
                if v.get(f)!=b[k].get(f):
                    if t[k].get(f)!=b[k].get(f) and t[k].get(f)!=v.get(f): print("CONFLICT field",key,k,f,file=sys.stderr)
                    if f in v: t[k][f]=v[f]
                    else: t[k].pop(f,None)
    for k in b:
        if k not in o and k in t: del t[k]
merge_map("boards"); merge_map("notes")
for k in br:
    if k not in ("boards","notes","order") and br[k]!=base.get(k):
        if out.get(k)!=base.get(k) and out.get(k)!=br[k]: print("CONFLICT top",k,file=sys.stderr)
        else: out[k]=br[k]
order=list(out["order"]); bo=br["order"]
for i,k in enumerate(bo):
    if k in base["order"] or k in order: continue
    prev=bo[i-1] if i else None
    pos=order.index(prev)+1 if prev in order else len(order)
    order.insert(pos,k)
order=[k for k in order if not (k in base["order"] and k not in bo)]
out["order"]=order
sys.stdout.write(json.dumps(out,ensure_ascii=True))
