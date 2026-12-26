"""The pieces the guide's diagrams are drawn from (docs/guide/style.md, Pictures): boxes, groups and arrows at
the article's 680 px in the Paper theme's colours, and the writing of one, a language each: the SVG into
design/guide-diagrams and the PNG the guide shows, at twice the size, into docs/guide/img. Run the scripts that
use it from the repository root; the PNGs need Edge and Pillow."""
import os,subprocess,tempfile
from xml.sax.saxutils import escape
WIDTH=680
EDGE=r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
STYLE='''text{font-family:Geist,system-ui,"Segoe UI",sans-serif;font-size:13px;fill:#151515}
.node{fill:#ffffff;stroke:#151515;stroke-width:1.3}
.group{fill:#f2f2f2;stroke:#c4c4c4}
.edge{fill:none;stroke:#151515;stroke-width:1.4}
.edge.no{stroke:#8a5a00}
.t{font-size:14px;font-weight:600}
.g{font-size:14px;font-weight:700}
.s{fill:#5a5a5a}
.m{font-family:"Geist Mono",ui-monospace,Consolas,monospace;font-size:12px}
.n{font-size:12px;fill:#8a5a00}'''
HEADS='<marker id="to" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="8" refX="8.5" refY="4" orient="auto"><path d="M0 0 L9 4 L0 8 z" fill="#151515"/></marker><marker id="back" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="8" refX="0.5" refY="4" orient="auto"><path d="M9 0 L0 4 L9 8 z" fill="#151515"/></marker>'
LEARN='<marker id="learn" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="8" refX="8.5" refY="4" orient="auto"><path d="M0 0 L9 4 L0 8 z" fill="#8a5a00"/></marker>'
class Drawing:
    """One diagram: its parts in the order they are drawn."""
    def __init__(self,title,height,heads=HEADS):self.title,self.height,self.heads,self.parts=title,height,heads,[]
    def add(self,part):self.parts.append(part)
    def text(self,x,y,t,c,a="middle"):self.add(f'<text x="{x:g}" y="{y:g}" class="{c}" text-anchor="{a}">{escape(t)}</text>')
    def box(self,x,y,w,h,title,*subs):
        """A box with its title and the lines under it, together in its middle."""
        self.add(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" class="node"/>')
        top=y+h/2-4-(len(subs)-1)*8.5
        self.text(x+w/2,top,title,"t")
        for i,s in enumerate(subs):self.text(x+w/2,top+19+i*17,s,"s")
    def group(self,y,h,ty,title,sub):
        self.add(f'<rect x="10" y="{y}" width="660" height="{h}" rx="10" class="group"/>');self.text(28,ty,title,"g","start");self.text(652,ty,sub,"s","end")
    def arrow(self,path):self.add(f'<path d="{path}" class="edge" marker-end="url(#to)"/>')
    def line(self,path):self.add(f'<path d="{path}" class="edge"/>')
    def learn(self,path):self.add(f'<path d="{path}" class="edge no" stroke-dasharray="6 4" marker-end="url(#learn)"/>')
    def svg(self):
        return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {WIDTH} {self.height}" width="{WIDTH}" height="{self.height}">
<title>{self.title}</title>
<style>
{STYLE}
</style>
<defs>{self.heads}</defs>
<rect width="{WIDTH}" height="{self.height}" fill="#ffffff"/>
'''+'\n'.join(self.parts)+'\n</svg>\n'
def write(name,lang,drawing,pictures=True):
    """The SVG of a diagram, and the PNG the guide shows."""
    v=drawing.svg();open(f'design/guide-diagrams/{name}.{lang}.svg','w',encoding='utf-8',newline='\n').write(v)
    if pictures:picture(name,lang,v,drawing.height)
def picture(name,lang,v,height):
    from PIL import Image
    s=tempfile.mkdtemp().replace('\\','/');f=f'file:///{os.getcwd()}/frontend/src/ui/fonts/'.replace('\\','/')
    open(f'{s}/m.html','w',encoding='utf-8').write(f'<meta charset=utf-8><style>@font-face{{font-family:Geist;src:url({f}Geist-Variable.woff2);font-weight:100 900}}@font-face{{font-family:"Geist Mono";src:url({f}GeistMono-Variable.woff2);font-weight:100 900}}body{{margin:0}}svg{{display:block}}</style>'+v)
    subprocess.run([EDGE,"--headless=new","--disable-gpu","--hide-scrollbars","--allow-file-access-from-files",f"--user-data-dir={s}/edge","--force-device-scale-factor=2","--virtual-time-budget=3000",f"--window-size={WIDTH},{height}",f"--screenshot={s}/m.png",f"file:///{s}/m.html"],capture_output=True,timeout=60)
    i=Image.open(f'{s}/m.png').convert('RGB');print(name,lang,i.size)
    i.quantize(64,dither=0).save(f'docs/guide/img/{lang}/{name}.png',optimize=True)
