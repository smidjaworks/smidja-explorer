"""Draws the guide's diagram of how an extension works (board 261), a language each, with guide_diagram.py. Run
from the repository root."""
from guide_diagram import Drawing,write
EN=dict(title="How an extension works",app="The app",appSub="draws, checks and keeps",ext="Your extension",extSub="a program of its own, in any language",
 top=[("Commands, events","a menu, a new file"),("Blocks","drawn by the app"),("Canvas","your page, closed in")],
 core=("The app checks every call","permissions, the schema, size and time; each one is logged"),server=("Your web server","127.0.0.1, and the internet if it needs it"),
 up=["starts a call","press, view","message, reply"],no="no way out")
CS=dict(title="Jak rozšíření funguje",app="Aplikace",appSub="kreslí, ověřuje a ukládá",ext="Vaše rozšíření",extSub="samostatný program v libovolném jazyce",
 top=[("Příkazy, události","nabídka, nový soubor"),("Bloky","kreslí je aplikace"),("Canvas","vaše uzavřená stránka")],
 core=("Aplikace ověří každé volání","oprávnění, schéma, velikost a čas; každé se zapíše"),server=("Váš webový server","127.0.0.1, a internet, když ho potřebuje"),
 up=["spustí volání","stisk, pohled","zpráva, odpověď"],no="tudy ne")
def draw(w):
    d=Drawing(w['title'],500)
    d.group(10,280,35,w['app'],w['appSub']);d.group(370,120,475,w['ext'],w['extSub'])
    xs=[115,305,495]
    for x,t in zip(xs,w['top']):d.box(x-85,50,170,66,*t)
    d.box(30,200,550,66,*w['core']);d.box(30,388,550,66,*w['server'])
    for i,x in enumerate(xs):
        s=' marker-start="url(#back)"'
        d.add(f'<path d="M{x} 116 V200" class="edge"{s if i else ""} marker-end="url(#to)"/>')
        d.add(f'<path d="M{x} 266 V388" class="edge"{s} marker-end="url(#to)"/>')
        d.text(x+10,162,w['up'][i],"l","start");d.text(x+10,334,["files.command","view, action","canvas.call"][i],"m","start")
    d.add('<path d="M580 83 H620 V318" class="edge no" stroke-dasharray="6 4"/>');d.add('<path d="M612 320 L628 336 M628 320 L612 336" class="edge no" style="stroke-width:2.4"/>');d.text(620,355,w['no'],"n")
    return d
if __name__=='__main__':
    for lang,w in(('en',EN),('cs',CS)):write('extension-model',lang,draw(w))
