import json,subprocess,sys,difflib
def load(rev):
    return json.loads(subprocess.check_output(["git","show",rev+":design/canvas/project/canvas.json"]))
base=load(sys.argv[1]); br=load(sys.argv[2]); m=load("main")
for name,x in (("branch",br),("main",m)):
    print(name)
    for l in difflib.unified_diff(base["order"],x["order"],n=1,lineterm=""): 
        if not l.startswith(("---","+++")): print("  ",l)
    for k in ("notes","designSystems","pages","launch","title"):
        if base.get(k)!=x.get(k): print("  changed",k, str(x.get(k))[:400] if k!="notes" else "")
