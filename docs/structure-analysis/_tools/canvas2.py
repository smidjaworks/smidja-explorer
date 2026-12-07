import json,subprocess,sys
def load(rev):
    return json.loads(subprocess.check_output(["git","show",rev+":design/canvas/project/canvas.json"]))
base=load(sys.argv[1]); br=load(sys.argv[2]); m=load("main")
print("order type",type(base["order"]).__name__, str(base["order"])[:300])
def od(a,b):
    if isinstance(a,dict):
        for k in set(a)|set(b):
            if a.get(k)!=b.get(k): print("  order key",k,"\n    base",a.get(k),"\n    new ",b.get(k))
    else:
        print("  base",a[-10:] if isinstance(a,list) else a); print("  new ",b[-10:])
print("branch order:");od(base["order"],br["order"])
print("main order:");od(base["order"],m["order"])
# overlap check: branch-added boards against main boards on same page
added=[k for k in br["boards"] if k not in base["boards"]]
for k in added:
    b=br["boards"][k]
    for k2,c in m["boards"].items():
        if k2==k or c.get("page")!=b.get("page"): continue
        if b["x"]<c["x"]+c["w"] and c["x"]<b["x"]+b["w"] and b["y"]<c["y"]+c["h"] and c["y"]<b["y"]+b["h"]:
            print("OVERLAP",k,(b["x"],b["y"]),"with",k2,c["title"],(c["x"],c["y"],c["w"],c["h"]))
    # numbers
mnums=set(str(c.get("title","")).split()[0] for c in m["boards"].values())
for k in added:
    n=str(br["boards"][k]["title"]).split()[0]
    if n in mnums: print("NUMBER COLLISION",k,n)
