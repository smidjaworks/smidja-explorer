import subprocess,re,sys
base,tip=sys.argv[1],sys.argv[2]
st=subprocess.check_output(["git","show","main:frontend/src/state.ts"]).decode()
exports=set(re.findall(r'^export (?:const|function|interface|type|let)\s+(\w+)',st,re.M))
exports|=set(re.findall(r'^export \{([^}]*)\}',st,re.M) and [] )
files=subprocess.check_output(["git","diff","--name-only",base,tip,"--","frontend/src"]).decode().split()
for f in files:
    try: main=subprocess.check_output(["git","show","main:"+f],stderr=subprocess.DEVNULL).decode()
    except: main=""
    try: tipsrc=subprocess.check_output(["git","show",tip+":"+f]).decode()
    except: continue
    m=re.search(r'import \* as (\w+) from "\.\.?/state"',tipsrc)
    diff=subprocess.check_output(["git","diff","-U0",base,tip,"--",f]).decode()
    ln=0
    for l in diff.splitlines():
        h=re.match(r'@@ -\S+ \+(\d+)',l)
        if h: ln=int(h.group(1)); continue
        if l.startswith("+") and not l.startswith("+++"):
            if m:
                for x in re.findall(r'\b'+m.group(1)+r'\.(\w+)',l):
                    if x not in exports: print(f"{f}:{ln}: {m.group(1)}.{x} not exported by main's state.ts")
            ln+=1
    # named imports from state in tip
    for nm in re.findall(r'import \{([^}]*)\} from "\.\.?/state"',tipsrc):
        for x in [y.strip().split(" as ")[0] for y in nm.split(",") if y.strip()]:
            if x.startswith("type "): x=x[5:]
            if x not in exports: print(f"{f}: named import {x} from state not on main")
