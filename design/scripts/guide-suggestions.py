"""Draws the two diagrams of the guide's article How the app works out its suggestions (board 264), where a
suggested tag comes from and how a person is recognised, a language each, with guide_diagram.py. The README's
plain-tags.svg and plain-faces.svg say the same wider. Run from the repository root."""
from guide_diagram import Drawing,HEADS,LEARN,write
EN=dict(here=("On your computer","no picture is sent anywhere"),learn="your answers become examples",
 tags=dict(title="Where a suggested tag comes from",
  found=[("Beside and in the file","sidecar, keywords, file name, download"),("What the picture shows","the Art tagger and the Photo tagger"),
   ("A person's face","only people you switch it on for"),("Your earlier answers","from five confirmed pictures"),("The picture's description","words that match a tag")],
  weighed=("Weighed together","each source by how far it's trusted"),maybe="suggested, or not sure",
  review=("Review","you confirm or reject;","a no isn't asked again for that file"),yes="you confirm",
  yours=("Your tags","added or confirmed by you,","or put on by your rule")),
 faces=dict(title="How a person is recognised",photo=("Your photo","in a library folder;","drawings are left out"),
  finds=("Finds the faces","a box around each one;","tiny ones aren't read"),reads=("Reads each face","as a row of numbers;","alike faces, alike numbers"),
  compares=("Compares","with the person's faces,","at least five clear ones"),review=("Review","you confirm or reject;","Why shows the face"),
  tag=("Your tag","the person's name","on the photo"),other="no match",people=("People","faces without a name,","in groups you can name"),learn="confirmed faces become examples"))
CS=dict(here=("Ve vašem počítači","žádný obrázek se nikam neposílá"),learn="vaše odpovědi slouží jako příklady",
 tags=dict(title="Odkud se bere navržený štítek",
  found=[("U souboru a v něm","doprovodný soubor, klíčová slova, název"),("Co je na obrázku","štítkovací modely umění a fotografií"),
   ("Obličej osoby","jen u osob, u kterých to zapnete"),("Vaše dřívější odpovědi","od pěti potvrzených obrázků"),("Popis obrázku","slova, která odpovídají štítku")],
  weighed=("Zváží se dohromady","každý zdroj podle důvěryhodnosti"),maybe="navržené, nebo nejisté",
  review=("Kontrola","potvrdíte, nebo odmítnete;","odmítnutý se znovu nenavrhne"),yes="potvrdíte",
  yours=("Vaše štítky","přidané či potvrzené vámi,","nebo přidané vaším pravidlem")),
 faces=dict(title="Jak se rozpozná osoba",photo=("Vaše fotografie","ve složce knihovny;","kresby se vynechávají"),
  finds=("Najde obličeje","každý v rámečku;","příliš malé se nečtou"),reads=("Přečte každý obličej","jako řadu čísel;","podobné mají podobná"),
  compares=("Porovná","s obličeji té osoby,","aspoň s pěti jasnými"),review=("Kontrola","potvrdíte, nebo odmítnete;","Proč ukáže obličej"),
  tag=("Váš štítek","jméno osoby","u fotografie"),other="neshoduje se",people=("Lidé","obličeje beze jména,","ve skupinách k pojmenování"),learn="potvrzené obličeje slouží jako příklady"))
def tags(w):
    t=w['tags'];d=Drawing(t['title'],440,HEADS+LEARN)
    d.group(10,420,35,*w['here'])
    rows=[52+68*i for i in range(5)]
    for y,b in zip(rows,t['found']):d.box(40,y,280,56,*b)
    d.line(f'M320 {rows[4]+28} H344 V80')
    for y in rows[1:4]:d.line(f'M320 {y+28} H344')
    d.arrow('M320 80 H390')
    d.box(390,52,260,56,*t['weighed']);d.arrow('M480 108 V174');d.text(490,146,t['maybe'],"l","start")
    d.box(390,174,260,74,*t['review']);d.arrow('M545 248 V306');d.text(555,282,t['yes'],"l","start")
    d.box(440,306,210,74,*t['yours'])
    d.learn('M415 248 V398 H24 V284 H40');d.text(220,417,w['learn'],"n")
    return d
def faces(w):
    f=w['faces'];d=Drawing(f['title'],394,HEADS+LEARN)
    d.group(10,374,35,*w['here'])
    d.box(30,50,184,74,*f['photo']);d.box(248,50,184,74,*f['finds']);d.box(466,50,184,74,*f['reads'])
    d.arrow('M214 87 H248');d.arrow('M432 87 H466');d.arrow('M558 124 V170')
    d.box(466,170,184,74,*f['compares']);d.box(248,170,184,74,*f['review']);d.box(30,170,184,74,*f['tag'])
    d.arrow('M466 207 H432');d.arrow('M248 207 H214')
    d.arrow('M540 244 V296');d.text(550,274,f['other'],"l","start");d.box(466,296,184,74,*f['people'])
    d.learn('M340 244 V272 H500 V244');d.text(446,291,f['learn'],"n","end")
    return d
if __name__=='__main__':
    for lang,w in(('en',EN),('cs',CS)):
        write('suggestions-tags',lang,tags(w));write('suggestions-faces',lang,faces(w))
