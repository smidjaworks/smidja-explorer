import subprocess,re,sys
base,tip=sys.argv[1],sys.argv[2]
def keys(rev,f):
    try: s=subprocess.check_output(["git","show",f"{rev}:frontend/src/i18n/{f}"]).decode()
    except: return set()
    return set(re.findall(r'^\s+"([\w.\-]+)":',s,re.M))
be,me,te=keys(base,"en.ts"),keys("main","en.ts"),keys(tip,"en.ts")
bc,mc,tc=keys(base,"cs.ts"),keys("main","cs.ts"),keys(tip,"cs.ts")
added=te-be; removed_by_branch=be-te
print("branch adds en keys:",len(added),"; missing in branch cs:",sorted(added-tc))
print("branch removes en keys:",sorted(removed_by_branch)[:40])
print("main removed keys:",len(be-me))
diff=subprocess.check_output(["git","diff","-U0",base,tip,"--","frontend/src"]).decode()
cur=None; used=set()
for l in diff.splitlines():
    if l.startswith("+++ "): cur=l[6:]; continue
    if l.startswith("+") and "/i18n/" not in (cur or ""):
        for k in re.findall(r'\bt\(\s*"([\w.\-]+)"',l)+re.findall(r'label:\s*"([\w.\-]+)"',l)+re.findall(r'hint:\s*t\("([\w.\-]+)"',l): used.add((k,cur))
for k,f in sorted(used):
    if k in be and k not in me: print("USES KEY MAIN REMOVED:",k,"in",f)
    elif k not in te and k not in me: print("USES UNKNOWN KEY:",k,"in",f)
# branch removed keys still used on main?
for k in sorted(removed_by_branch):
    out=subprocess.run(["git","grep","-l",'"'+k+'"',"main","--","frontend/src"],capture_output=True,text=True).stdout
    out=[x for x in out.split() if "/i18n/" not in x]
    if out: print("BRANCH REMOVES KEY STILL USED ON MAIN:",k,out)
