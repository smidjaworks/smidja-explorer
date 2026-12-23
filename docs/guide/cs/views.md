---
id: guide.views
title: Zobrazení, řazení a velikost dlaždic
chapter: Procházení
lead: Zobrazte složku jako mřížku, karty, seznam nebo podrobnosti, seřaďte ji až podle tří klíčů, seskupte podle data a zvolte jednu velikost dlaždic pro všechny mřížky. Můžete ji také zúžit na jeden druh souboru nebo médium.
version: 0.1.0
minutes: 4
screens: [boards 22, 26, 30, 58, 66, 115]
translatedFrom: 56f2e5e97bbcd56429616d52ab2a2e3ce10b2545d5bee8661cb3df86d55f6fc4
---

# Zobrazení, řazení a velikost dlaždic

Panel nástrojů nad soubory určuje, jak otevřená složka vypadá: jaké má zobrazení, v jakém pořadí jsou soubory a jak velké jsou obrázky. Každá složka si pamatuje řazení, které jí dáte, a své zobrazení, dokud aplikace běží. Složka, kterou jste ještě neotevřeli, použije zobrazení, které jste zvolili naposledy.

## Zvolte zobrazení

V části **Zobrazení** vyberte jedno ze čtyř:

- **Mřížka**: jen obrázky, jako dlaždice.
- **Karty**: větší dlaždice a pod obrázkem název, velikost a datum.
- **Seznam**: jeden řádek na soubor.
- **Podrobnosti**: tabulka se sloupcem pro každý údaj. Kliknutím na záhlaví sloupce podle něj seřadíte.

![Zobrazení Karty: u každé dlaždice název souboru, velikost a datum.](../img/cs/cards-view.png)

```keys
Ctrl 1: Mřížka
Ctrl 2: Seznam
Ctrl 3: Podrobnosti
Ctrl 4: Karty
```

## Řaďte podle jednoho klíče nebo několika

1. V části **Řadit podle** stiskněte **Přidáno**, **Změněno**, **Název** nebo **Velikost**. Dalším stisknutím pořadí obrátíte; šipka vedle ukazuje, kterým směrem jde.
2. Chcete-li řadit podle více klíčů, stiskněte **Další**. Každý řádek má klíč pod **Nejprve** nebo **Potom** a **Směr**.
3. Druhý nebo třetí klíč přidáte tlačítkem **Přidat klíč**, klíč odeberete tlačítkem **Odebrat tento klíč**.

V nabídce **Další** jsou i **Druh**, **Typ souboru** a **Pixely**. V zobrazení **Podrobnosti** podržte <kbd>Shift</kbd> a klikněte na záhlaví sloupce, a sloupec se přidá jako další klíč. **Zpět na jeden klíč** ponechá jen první.

![Řadit podle, otevřené tlačítkem Další: nejprve Přidáno, potom Změněno, obojí od nejnovějšího.](../img/cs/sort-more.png)

## Zachovejte složce vlastní řazení

Dokud složku neseřadíte jinak, řadí se podle nastavení **Výchozí řazení**. Jakmile ve složce zvolíte řazení, zůstane u ní a příště ji otevřete stejně seřazenou.

1. Řazení, kterým se řídí všechny ostatní složky, změníte v **Nastavení** v části **Procházení**, v oddílu **Výchozí řazení**.
2. Aby se složka znovu řídila výchozím řazením, stiskněte **Další** a zvolte **Použít výchozí řazení**.

## Seskupte podle data

Když je prvním klíčem **Přidáno** nebo **Změněno**, můžete v **Možnosti zobrazení** na panelu nástrojů zapnout **Seskupit podle data**. Soubory se pak rozdělí pod nadpisy jako Dnes a Minulý týden, jeden pro každý měsíc tohoto roku a jeden pro každý dřívější rok. Klávesy <kbd>Ctrl</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Ctrl</kbd>+<kbd>Šipka dolů</kbd> skočí na první soubor předchozí nebo další skupiny.

## Jedna velikost dlaždic pro všechny mřížky

V zobrazení **Mřížka** a **Karty** posuňte jezdec **Dlaždice** na jednu z šesti velikostí, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>+</kbd> a <kbd>Ctrl</kbd>+<kbd>-</kbd>. Velikost platí pro všechny mřížky obrázků v aplikaci, včetně Kontroly a hledání podobných, a zůstane i po dalším spuštění.

## Zobrazte jen některé soubory

- **Filtr** na panelu nástrojů vybírá druh souboru: **Vše**, **Média** (obrázky a videa), **Obrázky**, **Video** nebo **Ostatní**.
- **Médium** v postranním panelu, když je otevřená složka knihovny, nabízí **Fotografie**, **Umění**, **Vytvořeno AI**, **Snímek obrazovky** a **Video**. Kliknutím zobrazíte jen tyto soubory, <kbd>Ctrl</kbd> a kliknutí přidá druhé médium.

> **Note**
> Médium každého obrázku navrhuje obrazový model, jak soubory na pozadí čte. Do té doby oddíl **Médium** zůstává na místě, s těmito počty 0. **Video** model nepotřebuje: určuje to soubor sám, takže video nemůže mít jiné médium.

## Related

- [Složky, karty a postranní panel](browsing.md)
- [Výběr více položek](selecting.md)
- [Hledání podle slov a štítků](search.md)
