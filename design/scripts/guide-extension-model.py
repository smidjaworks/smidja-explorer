"""Draws the guide's diagram of how an extension works (board 261), a language each: the SVG into
design/guide-diagrams and the PNG the guide shows, at twice the size, into docs/guide/img. Run from the
repository root; needs Edge and Pillow."""
import os,subprocess,tempfile
from xml.sax.saxutils import escape
S=tempfile.mkdtemp().replace('\\','/'); root=os.getcwd().replace('\\','/')
EN=dict(title="How an extension works",app="The app",appSub="draws, checks and keeps",ext="Your extension",extSub="a program of its own, in any language",
 top=[("Commands, events","a menu, a new file"),("Blocks","drawn by the app"),("Canvas","your page, closed in")],
 core=("The app checks every call","permissions, the schema, size and time; each one is logged"),server=("Your web server","127.0.0.1, and the internet if it needs it"),
 up=["starts a call","press, view","message, reply"],no="no way out")
CS=dict(title="Jak rozšíření funguje",app="Aplikace",appSub="kreslí, ověřuje a ukládá",ext="Vaše rozšíření",extSub="samostatný program v libovolném jazyce",
 top=[("Příkazy, události","nabídka, nový soubor"),("Bloky","kreslí je aplikace"),("Canvas","vaše uzavřená stránka")],
 core=("Aplikace ověří každé volání","oprávnění, schéma, velikost a čas; každé se zapíše"),server=("Váš webový server","127.0.0.1, a internet, když ho potřebuje"),
 up=["spustí volání","stisk, pohled","zpráva, odpověď"],no="tudy ne")
def svg(w):
    o=[]
    T=lambda x,y,t,c,a="middle":o.append(f'<text x="{x:g}" y="{y:g}" class="{c}" text-anchor="{a}">{escape(t)}</text>')
    def box(x,y,ww,h,t):
        o.append(f'<rect x="{x}" y="{y}" width="{ww}" height="{h}" rx="6" class="node"/>');T(x+ww/2,y+h/2-4,t[0],"t");T(x+ww/2,y+h/2+15,t[1],"s")
    def group(y,h,ty,t,s):
        o.append(f'<rect x="10" y="{y}" width="660" height="{h}" rx="10" class="group"/>');T(28,ty,t,"g","start");T(652,ty,s,"s","end")
    group(10,280,35,w['app'],w['appSub']);group(370,120,475,w['ext'],w['extSub'])
    xs=[115,305,495]
    for x,t in zip(xs,w['top']):box(x-85,50,170,66,t)
    box(30,200,550,66,w['core']);box(30,388,550,66,w['server'])
    for i,x in enumerate(xs):
        s=' marker-start="url(#back)"'
        o.append(f'<path d="M{x} 116 V200" class="edge"{s if i else ""} marker-end="url(#to)"/>')
        o.append(f'<path d="M{x} 266 V388" class="edge"{s} marker-end="url(#to)"/>')
        T(x+10,162,w['up'][i],"l","start");T(x+10,334,["files.command","view, action","canvas.call"][i],"m","start")
    o.append('<path d="M580 83 H620 V318" class="edge no" stroke-dasharray="6 4"/>');o.append('<path d="M612 320 L628 336 M628 320 L612 336" class="edge no" style="stroke-width:2.4"/>');T(620,355,w['no'],"n")
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 680 500" width="680" height="500">
<title>{w['title']}</title>
<style>
text{{font-family:Geist,system-ui,"Segoe UI",sans-serif;font-size:13px;fill:#151515}}
.node{{fill:#ffffff;stroke:#151515;stroke-width:1.3}}
.group{{fill:#f2f2f2;stroke:#c4c4c4}}
.edge{{fill:none;stroke:#151515;stroke-width:1.4}}
.edge.no{{stroke:#8a5a00}}
.t{{font-size:14px;font-weight:600}}
.g{{font-size:14px;font-weight:700}}
.s{{fill:#5a5a5a}}
.m{{font-family:"Geist Mono",ui-monospace,Consolas,monospace;font-size:12px}}
.n{{font-size:12px;fill:#8a5a00}}
</style>
<defs><marker id="to" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="8" refX="8.5" refY="4" orient="auto"><path d="M0 0 L9 4 L0 8 z" fill="#151515"/></marker><marker id="back" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="8" refX="0.5" refY="4" orient="auto"><path d="M9 0 L0 4 L9 8 z" fill="#151515"/></marker></defs>
<rect width="680" height="500" fill="#ffffff"/>
'''+'\n'.join(o)+'\n</svg>\n'
for l,w in(('en',EN),('cs',CS)):
    v=svg(w);open(f'design/guide-diagrams/extension-model.{l}.svg','w',encoding='utf-8',newline='\n').write(v)
    f=f'file:///{root}/frontend/src/ui/fonts/'
    open(f'{S}/m-{l}.html','w',encoding='utf-8').write(f'<meta charset=utf-8><style>@font-face{{font-family:Geist;src:url({f}Geist-Variable.woff2);font-weight:100 900}}@font-face{{font-family:"Geist Mono";src:url({f}GeistMono-Variable.woff2);font-weight:100 900}}body{{margin:0}}svg{{display:block}}</style>'+v)
    subprocess.run([r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe","--headless=new","--disable-gpu","--hide-scrollbars","--allow-file-access-from-files",f"--user-data-dir={S}/edge-{l}","--force-device-scale-factor=2","--virtual-time-budget=3000","--window-size=680,500",f"--screenshot={S}/m-{l}.png",f"file:///{S}/m-{l}.html"],capture_output=True,timeout=60)
    from PIL import Image
    i=Image.open(f'{S}/m-{l}.png').convert('RGB');print(i.size)
    i.quantize(64,dither=0).save(f'docs/guide/img/{l}/extension-model.png',optimize=True)
