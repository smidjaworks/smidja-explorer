---
id: guide.finding-sequences
title: Hledání sekvencí
chapter: Třídění
lead: Aplikace najde obrázky, které jsou kroky jedné kresby, třeba skica, linie a hotové dílo. Ty, které jimi opravdu jsou, potvrdíte a pak je projdete v prohlížeči.
version: 0.1.0
minutes: 4
screens: [boards 117, 124, 125]
translatedFrom: 09fcb87e4efca0bd4ad96ab2e8c682208f0896a600945589bb50d2e83a888c7f
---

# Hledání sekvencí

Mnoho referencí jsou kroky jedné kresby: skica, linie, základní barvy, stínování a hotové dílo. Umělci je zveřejňují jako jeden příspěvek o několika stránkách, nebo je ukládáte jako `knight_01.png` až `knight_05.png`. Aplikace je hledá ve složkách knihovny a navrhuje je. Dokud to neřeknete, nic se sekvencí nestane.

## Kde návrhy najdete

Když aplikace nějaké najde, ukáže se v postranním panelu pod **K roztřídění** položka **Možná jde o sekvenci** s jejich počtem. Stisknutím otevřete kartu **Sekvence**.

![Karta Sekvence: návrhy vlevo, vybraný návrh vpravo.](../img/cs/sequences-tab.png)

1. Návrhy, nejjistější nahoře. U každého řádku je název sekvence, její složka, počet kroků a jak moc si je aplikace jistá.
2. Kroky vybraného návrhu v jejich pořadí, každý se svou rolí, například Skica nebo Finální.
3. Vaše odpovědi.

Aplikace navrhuje jen obrázky, kterými si je téměř jistá. **Téměř jistě** a **Pravděpodobně** říkají, jak moc; podívat se vyplatí na obojí.

> **Note**
> Sekvence se hledají jen ve složkách knihovny, a to jen mezi obrázky jedné složky. Když se složka změní, aplikace hledá znovu.

## Odpovězte na návrh

1. V seznamu vyberte sekvenci. Seznamem se pohybujete klávesami <kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>.
2. Vpravo si prohlédněte její kroky. Krok vyberete klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd>.
3. Když do ní některý obrázek nepatří, stiskněte × v jeho rohu, nebo u vybraného kroku <kbd>N</kbd>.
4. Stiskněte **Potvrdit sekvenci**, nebo <kbd>A</kbd>. Pokud obrázky vůbec nejsou kroky jedné kresby, stiskněte **Není sekvence**, nebo <kbd>R</kbd>.

Pak se vybere další návrh, takže seznam projdete jen klávesnicí.

> **Caution: odpovědi si aplikace pamatuje**
> Po **Není sekvence** se tyto obrázky už nikdy nenavrhnou spolu. Pokud jste odpověděli omylem, stiskněte hned <kbd>Ctrl</kbd>+<kbd>Z</kbd>: každá odpověď je jeden krok zpět.

## Prohlédněte si ji jako film

Kroky jeden po druhém v plné velikosti uvidíte po stisknutí **Otevřít jako film**, nebo <kbd>Enter</kbd>. Kroky procházíte klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd>. Odpovídat můžete i z filmu a **Přidat obrázek…** přidá na konec další obrázek ze stejné složky. <kbd>Esc</kbd> vás vrátí na kartu Sekvence.

## Projděte sekvenci v prohlížeči

Když je sekvence potvrzená, ukážou se její kroky jako pruh nad pruhem složky, kdykoli otevřete některý z jejích obrázků.

```keys
Šipka nahoru / Šipka dolů: Předchozí nebo další krok této sekvence
Šipka vlevo / Šipka vpravo: Předchozí nebo další obrázek ve složce
```

V mřížce má každý krok v rohu své místo, například **2 / 5**. Chcete-li tam vidět i navržené kroky, zapněte v **Možnosti zobrazení** na panelu nástrojů **Zobrazit navržené sekvence**.

> **Tip**
> Pořadí změníte v panelu prohlížeče v části **Sekvence**: kroky přetáhněte, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>. Nabídka každého kroku nastaví jeho roli.

## Vytvořte ji sami

1. Ve složce vyberte dva nebo více obrázků: <kbd>Ctrl</kbd> a kliknutí přidá jeden, <kbd>Shift</kbd> a kliknutí celou řadu.
2. Klikněte na jeden z nich pravým tlačítkem a zvolte **Vytvořit sekvenci z vybraných (4)**, nebo totéž tlačítko na liště dole.

Sekvence, kterou vytvoříte, je hned potvrzená, v pořadí mřížky. Role kroků se vezmou z názvů souborů, pokud je názvy říkají.

## Related

- [Skupiny podobných obrázků](look-alikes.md): obrázky, které vypadají podobně, napříč všemi složkami.
- [Soubory metadat vedle obrázků](metadata-files.md): zapište sekvenci do souboru, který přečtou i jiné programy.
- [Vrátit zpět a znovu](undo.md)
