---
id: guide.viewer
title: Prohlížeč
chapter: Procházení
lead: Otevřete obrázek ve velkém, procházejte jeho složku a přibližujte, otáčejte a převracejte ho, aniž by se soubor změnil. Panel vedle ukazuje vše, co o obrázku aplikace ví.
version: 0.1.0
minutes: 6
screens: [boards 3, 31, 35, 57, 79, 81, 88, 102, 149, 256]
translatedFrom: aaadd39c8564a42ff8dbff44d5a5f3f2c2ee9c6d38053d854445cd0cb667ed01
---

# Prohlížeč

Prohlížeč ukáže jeden obrázek tak velký, jak to okno dovolí. Pod ním je pruh se soubory složky a po straně panel. Nic, co v prohlížeči uděláte, nezmění samotný soubor, pokud ho nepřejmenujete nebo nesmažete.

## Otevřete obrázek a procházejte složku

1. Na obrázek dvakrát klikněte, nebo ho vyberte a stiskněte <kbd>Enter</kbd>.
2. Klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd> přejdete na předchozí nebo další obrázek, nebo klikněte na obrázek v pruhu.
3. Klávesou <kbd>Esc</kbd> se vrátíte do složky, a to na obrázek, který jste si prohlíželi.

![Prohlížeč: obrázek, nástroje nad ním a panel po straně.](../img/cs/viewer.png)

<kbd>Home</kbd> a <kbd>End</kbd> skočí na první a poslední soubor. Prohlížeč prochází soubory přesně tak, jak je složka ukazuje, ve stejném pořadí a jen ty, které propustí její hledání nebo filtr.

## Přibližujte, otáčejte a převracejte

Nad obrázkem zvolte **Přizpůsobit**, **Vyplnit** nebo **100 %**, nebo zadejte velikost do pole **Lupa**. Když je obrázek větší než okno, stiskněte <kbd>N</kbd> a ukáže se malý navigátor s celým obrázkem. Přetažením jeho rámečku se po obrázku posunete.

```keys
F: Přizpůsobit
Shift F: Vyplnit plochu
1: Skutečná velikost
+ -: Přiblížit nebo oddálit
.: Otočit doprava
,: Otočit doleva
H: Převrátit zleva doprava
V: Převrátit shora dolů
G: Odstíny šedi
N: Zapnout nebo vypnout navigátor
```

Když podržíte <kbd>Ctrl</kbd> a otočíte kolečkem myši, obrázek se přiblíží kolem ukazatele. Otočení si aplikace u souboru pamatuje a otočená se ukáže i jeho dlaždice v mřížce. Převrácení a **Odstíny šedi** jsou jen dočasné. Zůstanou zapnuté, i když přecházíte z obrázku na obrázek, dokud je znovu nestisknete. Část panelu **Zobrazení** ukazuje, co jste změnili, a **Obnovit zobrazení** vrátí obrázek do podoby, jakou má soubor.

## Přehrání videa

Dvojklikem otevřete video v prohlížeči a pak stiskněte **Přehrát** nebo <kbd>Mezerník</kbd>. Samo od sebe se nic nepřehraje.

```keys
Mezerník: Přehrát nebo pozastavit
Shift / Šipka vlevo: 5 sekund zpět
Shift / Šipka vpravo: 5 sekund vpřed
M: Vypnout nebo zapnout zvuk
C: Vypnout nebo zapnout titulky
```

Lišta pod obrazem ukazuje, kde ve videu jste. Tažením jejího posuvníku se dostanete kamkoli. <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd> dál přecházejí na předchozí a další soubor. Na celé obrazovce se lišta po dvou sekundách schová a vrátí se, když pohnete myší nebo stisknete klávesu.

Když jsou vedle videa titulky, například `film.srt` nebo `film.en.srt` vedle `film.mp4`, má lišta tlačítko **Titulky**. Vyberte v něm jazyk, nebo **Vypnuto**. <kbd>C</kbd> titulky vypne a zase zapne. Aplikace si jazyk pamatuje a další video jím začne, pokud ho má. Čte soubory `.srt`, `.vtt`, `.ass` a `.ssa` a ukazuje jejich text bez zvláštního vzhledu. Titulky uložené uvnitř videa neukáže.

Když video opustíte a znovu otevřete, pokračuje od stejného místa, dokud aplikaci nezavřete nebo ji nenecháte v oznamovací oblasti déle než pět minut.

Aplikace přehraje většinu souborů MP4, MOV, MKV a WebM. U ostatních, třeba AVI a WMV a videí HEVC z mnoha telefonů, prohlížeč napíše **Toto video se tady nepřehraje** a **Otevřít ve výchozím programu** ho otevře ve vašem obvyklém přehrávači. **Otevřít ve výchozím programu** najdete i v nabídce po kliknutí pravým tlačítkem na obrázek nebo video v mřížce.

## Celá obrazovka a prohlížeč jen k prohlížení

V prohlížeči přepnete na celou obrazovku klávesou <kbd>F11</kbd> nebo <kbd>Enter</kbd>. <kbd>Esc</kbd> celou obrazovku ukončí a druhé <kbd>Esc</kbd> vás vrátí do složky.

Když otevřete obrázek z jiné obrazovky, třeba z Kontroly, Duplikátů nebo hledání podobných, otevře se v prohlížeči označeném **Jen prohlížení**. Můžete si ho prohlížet a procházet seznam té obrazovky, ale nic, co tam uděláte, soubor nezmění. Vaše odpovědi zůstávají na původní obrazovce, kromě odpovědí Kontroly k zobrazenému obrázku (viz [Odpovědi na navržené štítky v Kontrole](review.md)). **Otevřít v jeho složce** otevře obrázek v plném prohlížeči na kartě jeho složky.

Když obrázek nejde zobrazit v plné velikosti, plocha vysvětlí proč: soubor už tu není, nešel přečíst, vypadá poškozeně, nebo okno jeho formát neumí zobrazit. Pokud soubor chybí nebo nešel přečíst, **Zkusit znovu** ho zkusí načíst znovu. V ostatních případech ho **Otevřít ve výchozím programu** otevře v programu, který Windows pro tento typ souboru používá. Pruh dál ukazuje jeho náhled.

## Čtěte panel

Panel vedle obrázku je rozdělený na části a každou z nich můžete sbalit:

![Části panelu, sbalené, s otevřenými Štítky.](../img/cs/viewer-panel.png)

- **Soubor**: název, složka, druh, velikost, rozměry a data, s tlačítkem **Otevřít ve výchozím programu**.
- **Zobrazení**: otočení a převrácení, která jste provedli.
- **Metadata**: co je uloženo v souboru, třeba fotoaparát, objektiv a text, který do něj zapsal nějaký program. **Zobrazit vše** vypíše všechna pole a **Kopírovat vše** je zkopíruje.
- **Poloha**: kde byla fotografie pořízena, pokud to soubor uvádí, tedy místo, město a země, souřadnice a nadmořská výška. **Kopírovat souřadnice** je zkopíruje, třeba pro mapu.
- **Barvy**: paleta obrázku. Kliknutím na barvu podle ní hledáte, kliknutím pravým tlačítkem zkopírujete její kód. **Podobná paleta**, nebo <kbd>Shift</kbd>+<kbd>C</kbd>, najde obrázky s podobnými barvami.
- **Soubory v této skupině**, když zobrazený soubor zastupuje několik souborů, například video a jeho titulky. Viz [Soubory, které patří k sobě](file-operations.md#soubory-ktere-patri-k-sobe).
- **Popis**, **Zdroj**, **Sekvence**, **Štítky**, **Obličeje** a **Kolekce**, pokud je aplikace zná, a vaše vlastní **Poznámka**. Poznámka je jen pro vás: hledání ji najde, ale žádný model ji nečte.

Některé části se ukážou jen tehdy, když mají u daného souboru co ukázat, třeba **Poloha** u fotografie, která uvádí, kde byla pořízena.

## Photoshop, Clip Studio Paint, Krita, PureRef a raw z fotoaparátu

U těchto souborů aplikace ukazuje náhled, který do nich uložil program nebo fotoaparát, v mřížce i v prohlížeči. Program k tomu nepotřebujete a štítky, hledání i Najít podobné pracují se stejným náhledem.

```props
Photoshop (.psd, .psb): Celý obrázek, pokud byl uložen s maximální kompatibilitou; jinak malý náhled.
Clip Studio Paint (.clip): Náhled plátna.
Krita (.kra): Celý obrázek se sloučenými vrstvami; u souboru, který ho nemá, malý náhled z Krity.
PureRef (.pur): Náhled nástěnky, široký 256 pixelů.
Raw z fotoaparátu (.cr2, .cr3, .nef, .arw, .dng, .raf a další): Náhled, který vytvořil fotoaparát. Data raw se nedekódují.
```

Řádek **Zobrazeno** v části **Soubor** říká, na který náhled se díváte a jak je velký. Když soubor žádný nemá, prohlížeč ukáže **Žádný vložený náhled**. Obrázky pro další formáty může přidat [rozšíření](extensions.md).

## Zvolte, které části se ukazují

1. Otevřete **Nastavení** v části **Prohlížeč**.
2. V oddílu **Části panelu** přetáhněte části do pořadí, jaké chcete, nebo použijte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>.
3. U každé nastavte **Zpočátku rozbaleno** nebo **Zpočátku sbaleno**, nebo ji skryjte.

Skryté části jsou uvedené pod **Skryté**. Zaškrtnutím část znovu ukážete a zařadí se na konec. Když část sbalíte v prohlížeči, zapamatuje se to i tady. Když nějaká klávesa potřebuje skrytou část, třeba <kbd>T</kbd> část **Štítky**, ukáže se tato část u daného souboru.

## Related

- [Výběr více položek](selecting.md)
- [Hledání podle barvy](search-colour.md)
- [Ruční přidávání štítků](tags-by-hand.md)
