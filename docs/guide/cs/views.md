---
id: guide.views
title: Zobrazení, řazení a velikost dlaždic
chapter: Procházení
lead: Zobrazte složku jako mřížku, karty, seznam nebo podrobnosti, seřaďte ji až podle tří klíčů, seskupte podle data a zvolte jednu velikost dlaždic pro všechny mřížky. Zužte ji na druh souboru nebo médium.
version: 0.1.0
minutes: 4
screens: [boards 22, 26, 30, 58, 66, 115]
translatedFrom: 51aaf555f68b103ceef1fcf864c53ce43b128631af3533db2259f02b50eef4e7
---

# Zobrazení, řazení a velikost dlaždic

Panel nástrojů nad soubory určuje, jak otevřená složka vypadá: jaké má zobrazení, v jakém pořadí jsou soubory a jak velké jsou obrázky. Každá složka si pamatuje řazení, které jí dáte, a své zobrazení, dokud aplikace běží; složka, kterou jste ještě neotevřeli, dostane zobrazení zvolené naposledy.

## Zvolte zobrazení

V části **Zobrazení** vyberte jedno ze čtyř:

- **Mřížka**: jen obrázky, jako dlaždice.
- **Karty**: větší dlaždice a vedle ní název, velikost a data.
- **Seznam**: jeden řádek na soubor.
- **Podrobnosti**: tabulka se sloupcem pro každý údaj; kliknutím na záhlaví sloupce podle něj seřadíte.

![Zobrazení Karty: u každé dlaždice název souboru, velikost a datum.](../img/cs/cards-view.png)

```keys
Ctrl 1: Mřížka
Ctrl 2: Seznam
Ctrl 3: Podrobnosti
Ctrl 4: Karty
```

## Řaďte podle jednoho klíče nebo několika

1. V části **Řadit podle** stiskněte **Přidáno**, **Změněno**, **Název** nebo **Velikost**. Dalším stisknutím téhož klíče pořadí obrátíte; šipka vedle něj ukazuje směr.
2. Pro více klíčů stiskněte **Další**. Každý řádek má klíč pod **Nejprve** nebo **Potom** a **Směr**.
3. Druhý nebo třetí klíč přidáte tlačítkem **Přidat klíč**, klíč odeberete tlačítkem **Odebrat tento klíč**.

V nabídce **Další** jsou i **Druh**, **Typ souboru** a **Pixely**. V zobrazení **Podrobnosti** přidá <kbd>Shift</kbd> a kliknutí na záhlaví sloupce tento sloupec jako další klíč. **Zpět na jeden klíč** ponechá jen první.

![Řadit podle, otevřené tlačítkem Další: nejprve Přidáno, potom Změněno, obojí od nejnovějšího.](../img/cs/sort-more.png)

## Zachovejte složce vlastní řazení

Dokud složku neseřadíte jinak, řadí se podle nastavení **Výchozí řazení**. Řazení, které ve složce zvolíte, u ní zůstane a příště ji otevřete stejně seřazenou.

1. Řazení, kterým se řídí všechny ostatní složky, změníte v **Nastavení** v části **Soubory**, v oddílu **Výchozí řazení**.
2. Aby se složka znovu řídila výchozím řazením, stiskněte **Další** a zvolte **Použít výchozí řazení**.

## Seskupte podle data

Když je prvním klíčem **Přidáno** nebo **Změněno**, jde v **Možnosti zobrazení** na panelu nástrojů zapnout **Seskupit podle data**. Po zapnutí se soubory rozdělí pod nadpisy jako Dnes, Minulý týden, jednotlivé měsíce tohoto roku a dřívější roky. Klávesy <kbd>Ctrl</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Ctrl</kbd>+<kbd>Šipka dolů</kbd> skočí na první soubor předchozí nebo další skupiny.

## Jedna velikost dlaždic pro všechny mřížky

V zobrazení **Mřížka** a **Karty** posuňte jezdec **Dlaždice** na jednu z šesti velikostí, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>+</kbd> a <kbd>Ctrl</kbd>+<kbd>-</kbd>. Velikost je stejná ve všech mřížkách obrázků v aplikaci, i v Kontrole a v hledání podobných, a zůstane i po dalším spuštění.

## Zobrazte jen některé soubory

- **Filtr** na panelu nástrojů, druh souboru: **Vše**, **Média** (obrázky a videa), **Obrázky**, **Video** nebo **Ostatní**.
- **Médium** v postranním panelu, když je otevřená složka knihovny: **Fotografie**, **Umění**, **Vytvořeno AI** nebo **Snímek obrazovky**. Kliknutím zobrazíte jen tyto soubory; <kbd>Ctrl</kbd> a kliknutí přidá druhé médium.

> **Note**
> Médium navrhuje obrazový model, jak práce na pozadí čte jednotlivé soubory. Do té doby oddíl **Médium** zůstává s počty 0.

## Related

- [Složky, karty a postranní panel](browsing.md)
- [Výběr více položek](selecting.md)
- [Hledání podle slov a štítků](search.md)
