---
id: guide.search-colour
title: Hledání podle barvy
chapter: Hledání
lead: Najděte obrázky, ve kterých má některá barva velký podíl, nebo obrázky, jejichž celá paleta je podobná paletě jiného obrázku.
version: 0.1.0
minutes: 3
screens: [boards 78, 79, 80]
translatedFrom: d65fa979aeb9ffa8967db2e7254f475baae11c4cc6c9ff91a97e2476e9c33632
---

# Hledání podle barvy

Aplikace přečte hlavní barvy každého obrázku ve složkách knihovny; dohromady tvoří jeho paletu. Hledat můžete podle jedné barvy nebo několika, nebo najít obrázky s paletou podobnou jinému obrázku. Hledání podle barvy funguje jen ve složkách knihovny.

## Vyberte barvy ze vzorků

1. Otevřete složku knihovny.
2. Stiskněte **Hledat podle barvy**, tlačítko s paletou za polem hledání.
3. Stiskněte vzorek. Hledání proběhne hned; dalším stisknutím vzorku barvu zase odeberete.

Mezi 24 vzorky se můžete pohybovat i šipkami a <kbd>Mezerník</kbd> vybere ten zvýrazněný. Každá vybraná barva se objeví v poli hledání jako čip, například **Barva: #1f8f86**, a obrázky, které jí mají nejvíc, jsou první. Pod každou dlaždicí je její paleta s vyznačeným pruhem odpovídající barvy.

![Hledání podle barvy: vzorky se zvolenou hnědou nad obrázky, které ji obsahují.](../img/cs/colour-popover.png)

Barva se počítá, když pokrývá aspoň 5 % obrázku, a počítají se i blízké odstíny. Když vyberete dvě barvy, musí obrázek mít obě. **Vymazat barvy** je odebere všechny.

> **Note**
> Barvy se čtou na pozadí, jakmile je hotový náhled obrázku. Dokud nejsou přečtené všechny, banner říká, kolik jich je hotových, a ostatní se ve výsledcích zatím neukazují.

## Napište hexadecimální kód

1. Ve stejném okně napište kód do pole **Hexadecimální kód**, například `#c03030`.
2. Stiskněte **Přidat**.

Kód můžete napsat i rovnou do pole hledání jako `color:#c03030` nebo `colour:c03030`. Může mít tři nebo šest číslic a `#` není nutný. Když píšete `color:`, seznam pod polem nabídne vaše **Nedávné** barvy a **Vybrat barvu…**. Chcete-li hledat dvě barvy najednou, napište `color:#c03030,#1f8f86`.

## Vezměte barvu z obrázku

1. Otevřete obrázek v prohlížeči.
2. V panelu otevřete **Barvy**. Ukazují paletu obrázku, každý pruh tak široký, jaký má daná barva podíl.
3. Kliknutím na pruh podle něj hledáte, nebo na něj klikněte pravým tlačítkem a zvolte **Hledat podle této barvy**.

Nabídka po kliknutí pravým tlačítkem umí i zkopírovat kód barvy.

## Obrázky s paletou podobnou této

Klikněte na obrázek pravým tlačítkem a zvolte **Podobná paleta**, nebo stiskněte <kbd>Shift</kbd>+<kbd>C</kbd>. Funguje to ve složce i v prohlížeči.

Otevře se karta, například **Paleta podobná: knight_03.png**, s nejpodobnějšími paletami nahoře. Každý obrázek má pod názvem svou paletu a jeho popisek říká, jak blízko je. Porovnávají se jen obrázky s dostatečným podílem hlavní barvy prvního obrázku.

## Related

- [Prohlížeč](viewer.md): Barvy v panelu a jeho další části.
- [Hledání podle slov a štítků](search.md)
- [Hledání podobných obrázků](find-similar.md): obrázky podobné tím, co zobrazují.
