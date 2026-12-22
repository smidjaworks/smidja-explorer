---
id: guide.finding-sequences
title: Hledání sekvencí
chapter: Třídění
lead: Aplikace najde obrázky, které jsou kroky jedné kresby, třeba skica, linie a hotové dílo. Ty skutečné potvrdíte a pak je projdete v prohlížeči.
version: 0.1.0
minutes: 4
screens: [boards 117, 124, 125, 126, 127, 128]
translatedFrom: 3504496e13b7ef694ba51182f14996d412f12663be2f3022717a749506fa5adf
---

# Hledání sekvencí

Mnoho referencí jsou kroky jedné kresby: skica, linie, základní barvy, stínování a hotové dílo. Umělci je často zveřejňují společně jako jeden příspěvek o několika stránkách, nebo si je uložíte jako `knight_01.png` až `knight_05.png`. Aplikace je ve složkách knihovny hledá a navrhuje, ale sekvencí se nic nestane, dokud to neřeknete.

## Kde návrhy najdete

Když aplikace nějaké najde, objeví se v postranním panelu pod **K roztřídění** položka **Možná jde o sekvenci** s jejich počtem. Stisknutím otevřete kartu **Sekvence**.

![Karta Sekvence s návrhy vlevo a vybraným návrhem vpravo.](../img/cs/sequences-tab.png)

1. Návrhy, nejjistější nahoře. Každý řádek ukazuje název sekvence, její složku, počet kroků a jak moc si je aplikace jistá.
2. Kroky vybraného návrhu v pořadí, každý se svou rolí, například Skica nebo Finální.
3. Vaše odpovědi.

Aplikace navrhuje jen obrázky, kterými si je docela jistá. **Téměř jistě** a **Pravděpodobně** říkají, jak moc, a podívat se vyplatí na obojí.

> **Note**
> Aplikace hledá jen ve složkách knihovny, a to jen mezi obrázky jedné složky. Když se složka změní, hledá znovu.

## Odpovězte na návrh

1. V seznamu vyberte sekvenci. Seznamem se pohybujete klávesami <kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>.
2. Vpravo si prohlédněte její kroky. Krok vyberete klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd>.
3. Když některý obrázek nepatří, stiskněte × v jeho rohu, nebo u vybraného kroku <kbd>N</kbd>.
4. Stiskněte **Potvrdit sekvenci**, nebo <kbd>A</kbd>. Pokud obrázky vůbec nejsou kroky jedné kresby, stiskněte **Není sekvence**, nebo <kbd>R</kbd>.

Aplikace pak přejde na další návrh, takže celý seznam projdete jen klávesnicí.

> **Caution: odpovědi si aplikace pamatuje**
> Po **Není sekvence** už se tyto obrázky nikdy nenavrhnou spolu. Pokud jste odpověděli omylem, stiskněte hned <kbd>Ctrl</kbd>+<kbd>Z</kbd>. Každá odpověď je jeden krok zpět.

## Prohlédněte si ji jako film

Chcete-li vidět kroky jeden po druhém v plné velikosti, stiskněte **Otevřít jako film**, nebo <kbd>Enter</kbd>. Procházíte je klávesami <kbd>Šipka vlevo</kbd> a <kbd>Šipka vpravo</kbd>. Odpovídat můžete i z filmu a **Přidat obrázek…** přidá na konec další obrázek ze stejné složky. <kbd>Esc</kbd> vás vrátí na kartu Sekvence.

## Projděte sekvenci v prohlížeči

Jakmile sekvenci potvrdíte, objeví se její kroky jako pruh nad pruhem složky, kdykoli otevřete některý z jejích obrázků.

```keys
Šipka nahoru / Šipka dolů: Předchozí nebo další krok této sekvence
Šipka vlevo / Šipka vpravo: Předchozí nebo další obrázek ve složce
```

V mřížce má každý krok v rohu své místo, například **2 / 5**. Pokud tam chcete vidět i navržené kroky, zapněte v **Možnosti zobrazení** na panelu nástrojů **Zobrazit navržené sekvence**. **Sekvence jako jedna dlaždice** tamtéž ukáže každou potvrzenou sekvenci jako jedinou dlaždici.

> **Tip**
> Pořadí změníte v panelu prohlížeče v části **Sekvence**: kroky přetáhněte, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd>. Nabídka každého kroku nastaví jeho roli.

## Vytvořte ji sami

1. Ve složce vyberte dva nebo více obrázků. <kbd>Ctrl</kbd>+kliknutí přidá jeden obrázek, <kbd>Shift</kbd>+kliknutí celou řadu.
2. Klikněte na jeden z nich pravým tlačítkem a zvolte **Vytvořit sekvenci z vybraných (4)**, nebo použijte stejné tlačítko na liště dole.

Sekvence, kterou vytvoříte sami, je hned potvrzená, v pořadí mřížky. Pokud názvy souborů role kroků uvádějí, kroky je dostanou odtud.

Pokud už sekvence existuje a jen v ní chybí obrázek, vyberte ho a zvolte **Přidat do sekvence…**. Když aplikace nenavrhla obrázky, které jste čekali, pomohou dvě věci:

- Klikněte pravým tlačítkem na složku v knihovně a zvolte **Hledat sekvence zde**. Aplikace v ní hledá důkladněji a může navrhnout i sekvence, kterými si je méně jistá.
- Vyberte obrázky a zvolte **Proč to není sekvence?** a uvidíte, podle čeho se aplikace rozhodovala.

## Related

- [Skupiny podobných obrázků](look-alikes.md): obrázky, které vypadají podobně, napříč všemi složkami.
- [Soubory metadat vedle obrázků](metadata-files.md): zapište sekvenci do souboru, který přečtou i jiné programy.
- [Vrátit zpět a znovu](undo.md)
