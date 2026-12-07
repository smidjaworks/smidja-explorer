"""Check UiStartHere.dc.html: each page's note equals its rows, every board of canvas.json (not explore) is listed once.
usage: python starthere.py [REV]  (default: the working tree, run from the repo root)"""
import json,re,sys,subprocess
def src(path):
    if len(sys.argv)>1: return subprocess.check_output(["git","show",sys.argv[1]+":"+path]).decode()
    return open(path,encoding="utf-8").read()
h=src("design/canvas/project/UiStartHere.dc.html")
m=re.search(r'const pages = (\[.*?\n\]);',h,re.S)
pages=json.loads(m.group(1))
canvas=json.loads(src("design/canvas/project/canvas.json"))
listed={}
for p in pages:
    n=sum(len(f["rows"]) for f in p["flows"])
    flag="" if str(n)==p.get("note") else f"  <-- note says {p.get('note')}"
    print(f'{p["title"]}: {n} rows{flag}')
    for f in p["flows"]:
        for r in f["rows"]: listed[r["key"]]=listed.get(r["key"],0)+1
for k,b in canvas["boards"].items():
    stem=k.replace(".dc.html","")
    if b.get("page") in ("explore",) or stem=="UiStartHere": continue
    if listed.get(stem,0)!=1: print("board",stem,b.get("title"),"page",b.get("page"),"listed",listed.get(stem,0))
for k in listed:
    if k+".dc.html" not in canvas["boards"]: print("listed but no board:",k)
