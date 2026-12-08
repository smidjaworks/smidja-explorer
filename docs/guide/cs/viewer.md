---
id: guide.viewer
title: Prohlížeč
chapter: Procházení
lead: Otevřete obrázek ve velkém, procházejte jeho složku, přibližujte, otáčejte a převracejte ho bez změny souboru a v panelu vedle čtěte vše, co o něm aplikace ví.
version: 0.1.0
minutes: 5
screens: [boards 3, 31, 35, 57, 79, 88, 102, 149]
translatedFrom: 38a391a6a1503fff83ab931cb89abd741b43a43f94fe18774bdc3e6da6be192e
---

# Prohlížeč

Prohlížeč ukáže jeden obrázek tak velký, jak to okno dovolí, pod ním pruh se soubory složky a po straně panel. Nic, co v prohlížeči uděláte, nezmění samotný soubor, pokud ho nepřejmenujete nebo nesmažete.

## Otevřete obrázek a procházejte složku

1. Na obrázek dvakrát klikněte, nebo ho vyberte a stiskněte <kbd>Enter</kbd>.
2. Klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd> přejdete na předchozí nebo další obrázek; můžete také kliknout na obrázek v pruhu.
3. Klávesou <kbd>Esc</kbd> se vrátíte do složky, na obrázek, u kterého jste byli.

![Prohlížeč: obrázek, nástroje nad ním a panel po straně.](../img/cs/viewer.png)

<kbd>Home</kbd> a <kbd>End</kbd> skočí na první a poslední soubor. Prohlížeč prochází soubory tak, jak je složka ukazuje: v jejím pořadí a jen ty, které propustí její hledání nebo filtr.

## Přibližujte, otáčejte a převracejte

Nad obrázkem zvolte **Přizpůsobit**, **Vyplnit** nebo **100 %**, nebo zadejte velikost do pole **Lupa**. Když je obrázek větší než okno, ukáže <kbd>N</kbd> malý navigátor s celým obrázkem; přetažením jeho rámečku posunete pohled.

```keys
F: Přizpůsobit
Shift F: Vyplnit plochu
1: Skutečná velikost
+ -: Přiblížit, oddálit
.: Otočit doprava
,: Otočit doleva
H: Převrátit zleva doprava
V: Převrátit shora dolů
G: Odstíny šedi
N: Zapnout nebo vypnout navigátor
```

<kbd>Ctrl</kbd> a kolečko myši přibližuje kolem ukazatele. Otočení si aplikace u souboru pamatuje a otočeně se vykreslí i jeho dlaždice v mřížce. Převrácení a **Odstíny šedi** platí jen teď: zůstanou zapnuté od obrázku k obrázku, dokud je znovu nestisknete. Část panelu **Zobrazení** říká, co je změněno; **Obnovit zobrazení** vrátí obrázek do podoby, jakou má soubor.

## Celá obrazovka a prohlížeč jen k prohlížení

V prohlížeči přepnete na celou obrazovku klávesou <kbd>F11</kbd> nebo <kbd>Enter</kbd>; <kbd>Esc</kbd> ji ukončí a druhé <kbd>Esc</kbd> vás vrátí do složky.

Obrázek otevřený z jiné obrazovky, třeba z Kontroly, Duplikátů nebo hledání podobných, se otevře v prohlížeči označeném **Jen prohlížení**. Můžete se dívat a procházet seznam té obrazovky, ale nic v něm soubor nezmění; odpovědi zůstávají na původní obrazovce, kromě odpovědí Kontroly pro zobrazený obrázek (viz [Odpovědi na navržené štítky v Kontrole](review.md)). **Otevřít v jeho složce** otevře obrázek na kartě jeho složky v plném prohlížeči.

Když obrázek nejde zobrazit v plné velikosti, plocha řekne proč: soubor už tu není, nešel přečíst, vypadá poškozeně, nebo okno jeho formát nevykreslí. U souboru, který tu není nebo nešel přečíst, ho **Zkusit znovu** načte znovu; u ostatních ho **Otevřít ve výchozím programu** otevře v programu, který má Windows pro jeho typ. Pruh dál ukazuje jeho náhled.

## Čtěte panel

Panel vedle obrázku má části a každou můžete sbalit:

![Části panelu, sbalené, s otevřenými Štítky.](../img/cs/viewer-panel.png)

- **Soubor**: název, složka, druh, velikost, rozměry a data, s tlačítkem **Otevřít ve výchozím programu**.
- **Zobrazení**: otočení a převrácení, která jste udělali.
- **Metadata**: co soubor nese, třeba fotoaparát, objektiv a text, který do něj zapsal program. **Zobrazit vše** vypíše všechna pole, **Kopírovat vše** je zkopíruje.
- **Poloha**: kde byla fotografie pořízena, pokud to soubor uvádí: místo, město a země, souřadnice a nadmořská výška. **Kopírovat souřadnice** je zkopíruje, třeba pro mapu.
- **Barvy**: paleta obrázku. Kliknutím na barvu podle ní hledáte; pravým tlačítkem zkopírujete její kód. **Podobná paleta**, nebo <kbd>Shift</kbd>+<kbd>C</kbd>, najde obrázky s podobnými barvami.
- **Popis**, **Zdroj**, **Sekvence**, **Štítky**, **Obličeje** a **Kolekce**, pokud je aplikace zná, a vaše **Poznámka**: slova jen pro vás, která najde hledání a nečte žádný model.

Některé části se ukážou jen tehdy, když mají k danému souboru co říct, třeba **Poloha** u fotografie, která uvádí, kde byla pořízena.

## Zvolte, které části se ukazují

1. Otevřete **Nastavení** v části **Prohlížeč**.
2. V oddílu **Části panelu** přetáhněte části do svého pořadí, nebo použijte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>.
3. U každé nastavte **Zpočátku rozbaleno** nebo **Zpočátku sbaleno**, nebo ji skryjte.

Skrytá část je uvedená pod **Skryté**; zaškrtnutím ji znovu ukážete, na konci seznamu. Sbalení, které uděláte v prohlížeči, se projeví i tady. Když nějaká klávesa potřebuje skrytou část, třeba <kbd>T</kbd> část **Štítky**, ukáže se tato část u daného souboru.

## Related

- [Výběr více položek](selecting.md)
- [Hledání podle barvy](search-colour.md)
- [Ruční přidávání štítků](tags-by-hand.md)
