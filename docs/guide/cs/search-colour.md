---
id: guide.search-colour
title: Hledání podle barvy
chapter: Hledání
lead: Najděte obrázky, ve kterých má barva dobrý podíl, nebo obrázky, jejichž celá paleta je podobná paletě jiného.
version: 0.1.0
minutes: 3
screens: [boards 78, 79, 80]
translatedFrom: a3be667557af721cbe6dd71689c1f73dfd706fb44c1ea9c9f0a5365ed80d654f
---

# Hledání podle barvy

Aplikace přečte hlavní barvy každého obrázku ve složkách knihovny, jeho paletu. Hledat můžete podle jedné barvy nebo několika, nebo najít obrázky s paletou podobnou jinému obrázku. Barvy se hledají jen ve složkách knihovny.

## Vyberte barvy ze vzorků

1. Otevřete složku knihovny.
2. Stiskněte **Hledat podle barvy**, tlačítko s paletou za polem hledání.
3. Stiskněte vzorek. Hledání proběhne hned; dalším stisknutím barvu zase odeberete.

Mezi 24 vzorky se pohybujete šipkami a <kbd>Mezerník</kbd> vybere ten aktuální. Každá vybraná barva je v poli hledání čip, například **Barva: #1f8f86**, a nahoře jsou obrázky, které jí mají nejvíc. Pod každou dlaždicí je její paleta s vyznačeným pruhem nalezené barvy.

![Hledání podle barvy: vzorky se zvolenou hnědou nad obrázky, které ji mají.](../img/cs/colour-popover.png)

Barva se počítá tam, kde pokrývá aspoň 5 % obrázku, a počítají se i blízké odstíny. Se dvěma barvami musí obrázek mít obě. **Vymazat barvy** je odebere všechny.

> **Note**
> Barvy se čtou na pozadí, jakmile je hotový náhled obrázku. Dokud nejsou přečtené všechny, banner říká kolik; ostatní ve výsledcích zatím nejsou.

## Napište hexadecimální kód

1. Ve stejném okně napište kód do pole **Hexadecimální kód**, například `#c03030`.
2. Stiskněte **Přidat**.

Kód můžete napsat i do pole hledání: `color:#c03030` nebo `colour:c03030`, se třemi nebo šesti číslicemi, `#` není nutný. Když píšete `color:`, seznam pod polem nabídne vaše **Nedávné** barvy a **Vybrat barvu…**. `color:#c03030,#1f8f86` hledá obě.

## Vezměte barvu z obrázku

1. Otevřete obrázek v prohlížeči.
2. V panelu otevřete **Barvy**. Ukazují paletu obrázku, každý pruh tak široký, jaký má podíl.
3. Kliknutím na pruh podle něj hledáte, nebo na něj klikněte pravým tlačítkem a zvolte **Hledat podle této barvy**.

Nabídka po kliknutí pravým tlačítkem umí i zkopírovat kód barvy.

## Obrázky s paletou podobnou této

Klikněte na obrázek pravým tlačítkem a zvolte **Podobná paleta**, nebo stiskněte <kbd>Shift</kbd>+<kbd>C</kbd>, ve složce i v prohlížeči.

Otevře se karta, například **Paleta podobná: knight_03.png**, s obrázky, jejichž barvy jsou nejpodobnější, nahoře. Každý má pod názvem svou paletu; jeho popisek říká, jak blízko je. Porovnávají se jen obrázky s dostatečným podílem hlavní barvy prvního obrázku.

## Related

- [Prohlížeč](viewer.md): Barvy v panelu a jeho další části.
- [Hledání podle slov a štítků](search.md)
- [Hledání podobných obrázků](find-similar.md): obrázky podobné tím, co zobrazují.
