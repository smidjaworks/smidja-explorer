---
id: guide.search
title: Hledání podle slov a štítků
chapter: Hledání
lead: Najděte soubory podle názvů, štítků a textu, který nesou, v otevřené složce, i s podsložkami nebo v celé knihovně.
version: 0.1.0
minutes: 4
screens: [board 37]
translatedFrom: 6c057c5cc13f066fbb1857a7b13261eb13af5fd5a4efc6006a6f4577b4b45ad1
---

# Hledání podle slov a štítků

Pole hledání je na pravé straně panelu nástrojů. Ve složce knihovny hledá v názvech souborů, v jejich štítcích a v textu, který nesou: v titulcích, popiscích, poznámkách, promptech, klíčových slovech a v textu souborů uložených vedle nich. Ve složce mimo knihovnu porovnává jen názvy.

## Hledejte ve složce nebo v celé knihovně

1. Otevřete složku knihovny.
2. Stiskněte <kbd>Ctrl</kbd>+<kbd>K</kbd>, nebo klikněte do pole. Totéž udělají <kbd>Ctrl</kbd>+<kbd>F</kbd> a <kbd>F3</kbd>.
3. Napište slovo nebo dvě. Soubory se mění, jak píšete; <kbd>Enter</kbd> hledá hned.

Pruh pod panelem nástrojů říká, kolik souborů odpovídá a kde. Vyberte **Tato složka**, **S podsložkami** nebo **Celá knihovna** v nabídce na konci pole hledání; hledání začíná s podsložkami. Když je v celé knihovně víc výsledků, tlačítko jako **Hledat v celé knihovně: 12** vás tam přenese jedním stisknutím. Během hledání ukazuje postranní panel **Štítky ve výsledcích**.

![Hledání ve složce knihovny a jejích podsložkách: pruh pod panelem nástrojů říká, kolik souborů odpovídá.](../img/cs/search-strip.png)

> **Note**
> Text uvnitř nových souborů se čte na pozadí. Dokud není přečtený celý, banner říká, kolik už je hotovo; názvy a štítky se mezitím hledají ve všech souborech.

## Hledejte podle štítků

1. Napište začátek názvu štítku. Seznam pod polem nabídne štítky, které se hodí, s jejich druhem a počtem souborů, které je nesou.
2. Jeden vyberte klávesami <kbd>Šipka dolů</kbd> a <kbd>Enter</kbd>, nebo na něj klikněte.

Štítek se v poli změní na čip a odpovídají jen soubory, na kterých je potvrzený. Stejný čip vytvoříte, když napíšete `tag:`, název a mezeru; název s mezerou dejte do uvozovek, například `tag:"rim light"`. Poslední řádek seznamu, například **Hledat v textu „arm“**, místo toho hledá slova.

Štítek jednoho druhu najdete, když místo `tag:` napíšete klíč druhu: `artist:`, `character:`, `series:`, `person:`, `subject:`, `general:` nebo `meta:`. `medium:art` najde umění, `medium:photo` fotografie.

## Zužte hledání

Tyto výrazy můžete v jednom hledání kombinovat a soubor musí splnit všechny:

```props
Obě slova: golden armor
Slova začínající na arm: arm*
Slova přesně za sebou: "golden armor"
Bez slova: -sketch
Bez štítku: -tag:wip
Z webu: site:pixiv
Z žádného známého webu: site:-
Z dávky: batch:"armor refs"
Jeden druh souboru: kind:video
```

`kind:` přijímá `image`, `video`, `media`, `document`, `text` a `other`. Web nebo dávka hledá vždy v celé knihovně, stejně jako v postranním panelu.

Čip odeberete jeho křížkem, nebo klávesou <kbd>Backspace</kbd> v prázdném poli, jeden za každé stisknutí. <kbd>Esc</kbd> vymaže rozepsaný text a při dalším stisknutí pole opustí; čipy zůstanou, dokud je neodeberete.

## Podívejte se, kde se soubor shodoval

V mřížce ukazuje řádek pod každou dlaždicí, kde se slova našla, například `Titulek: Golden armor at dusk`, s vyznačenými slovy. V zobrazení **Podrobnosti** říkají totéž dva další sloupce: **Nalezeno v** a **Kde**.

Nejlépe odpovídající soubory budete mít nahoře, když v **Řadit podle** zvolíte **Nejlepší shoda**. Když nic neodpovídá, prázdná stránka nabídne **Hledat v celé knihovně** a radu: méně slov, nebo začátek slova s `*`.

> **Tip**
> Hledání, ke kterému se vracíte, si můžete ponechat: **Uložit jako zobrazení** v pruhu ho přidá do postranního panelu.

## Related

- [Hledání podle významu](search-meaning.md): věta najde obrázky podle toho, co zobrazují.
- [Ruční přidávání štítků](tags-by-hand.md)
- [Připnuté, oblíbené a kolekce](collections.md)
