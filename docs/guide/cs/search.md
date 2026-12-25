---
id: guide.search
title: Hledání podle slov a štítků
chapter: Hledání
lead: Najděte soubory podle názvů, štítků a textu, který nesou, v otevřené složce včetně podsložek, nebo v celé knihovně.
version: 0.1.0
minutes: 4
screens: [board 37]
translatedFrom: d9ab0e77b92cffeb45f849789155a2ad1d07aeb9445c71ea4fc5061a92447605
---

# Hledání podle slov a štítků

Pole hledání je na pravé straně panelu nástrojů. Ve složce knihovny hledá v názvech souborů, ve štítcích a v textu, který soubory nesou: v titulcích, popiscích, poznámkách, promptech, klíčových slovech a v textu souborů uložených vedle nich. Ve složce mimo knihovnu porovnává jen názvy.

## Hledejte ve složce nebo v celé knihovně

1. Otevřete složku knihovny.
2. Stiskněte <kbd>Ctrl</kbd>+<kbd>K</kbd>, nebo klikněte do pole. Fungují i <kbd>Ctrl</kbd>+<kbd>F</kbd> a <kbd>F3</kbd>.
3. Napište slovo nebo dvě. Výsledky se mění, jak píšete, a <kbd>Enter</kbd> hledá hned.

Pruh pod panelem nástrojů ukazuje, kolik souborů odpovídá a kde. V nabídce na konci pole hledání zvolte **Tato složka**, **S podsložkami** nebo **Celá knihovna**; nové hledání zahrnuje podsložky. Pokud je v celé knihovně víc shod, tlačítko jako **Hledat v celé knihovně: 12** vás tam přenese jedním kliknutím. Během hledání ukazuje postranní panel **Štítky ve výsledcích**.

![Hledání ve složce knihovny a jejích podsložkách, pruh pod panelem nástrojů ukazuje, kolik souborů odpovídá.](../img/cs/search-strip.png)

> **Note**
> Text uvnitř nových souborů aplikace čte na pozadí. Dokud není hotová, banner ukazuje, kam až došla. Názvy a štítky se mezitím hledají ve všech souborech.

## Hledejte podle štítků

1. Napište `tag:` a začátek názvu štítku, například `tag:arm`. Seznam pod polem nabídne odpovídající štítky s jejich druhem a počtem souborů, které je mají.
2. Jeden vyberte klávesami <kbd>Šipka dolů</kbd> a <kbd>Enter</kbd>, nebo na něj klikněte.

Štítek se v poli změní na čip a odpovídat budou jen soubory, na kterých je tento štítek potvrzený. Stejný čip vytvoříte i tak, že za `tag:` napíšete celý název a mezeru. Pokud název obsahuje mezeru, dejte ho do uvozovek, například `tag:"rim light"`. Bez `tag:` se napsaný text hledá jako slova v názvech, štítcích i textu a seznam nabídne **Hledat v textu „arm“**.

Chcete-li hledat štítek jednoho druhu, napište místo `tag:` klíč toho druhu: `artist:`, `character:`, `series:`, `person:`, `subject:`, `general:` nebo `meta:`. `medium:art` najde umění a `medium:photo` fotografie.

## Zužte hledání

Cokoli z toho můžete v jednom hledání kombinovat a soubor musí splnit všechno:

```props
Obě slova: `golden armor`
Slova začínající na arm: `arm*`
Přesná fráze: `"golden armor"`
Bez slova: `-sketch`
Bez štítku: `-tag:wip`
Z webu: `site:pixiv`
Z žádného známého webu: `site:-`
Z dávky: `batch:"armor refs"`
Jeden druh souboru: `kind:video`
```

Minusem vynecháte slovo, frázi nebo štítek; `site:`, `batch:`, `kind:` a `like:` minus nepřijímají.

`kind:` přijímá `image`, `video`, `media`, `document`, `text` a `other`. Hledání podle webu nebo dávky prochází vždy celou knihovnu, stejně jako weby a dávky v postranním panelu.

Čip odeberete kliknutím na jeho ×, nebo klávesou <kbd>Backspace</kbd> v prázdném poli, která je odebírá po jednom. <kbd>Esc</kbd> vymaže rozepsaný text a druhým stisknutím pole opustíte. Čipy zůstanou, dokud je neodeberete.

## Podívejte se, kde se soubor shodoval

V mřížce ukazuje řádek pod každou dlaždicí, kde se vaše slova našla, například `Titulek: Golden armor at dusk`, se zvýrazněnými slovy. V zobrazení **Podrobnosti** ukazují totéž dva další sloupce: **Nalezeno v** a **Kde**.

Chcete-li mít nejlepší shody nahoře, zvolte v **Řadit podle** možnost **Nejlepší shoda**. Když nic neodpovídá, prázdná stránka nabídne **Hledat v celé knihovně** a radu: zkuste méně slov, nebo začátek slova s `*`.

> **Tip**
> Pokud se k nějakému hledání stále vracíte, můžete si ho ponechat: **Uložit jako zobrazení** v pruhu ho přidá do postranního panelu.

## Related

- [Hledání podle významu](search-meaning.md): popište obrázek větou a najdete ho podle toho, co zobrazuje.
- [Ruční přidávání štítků](tags-by-hand.md)
- [Připnuté, oblíbené a kolekce](collections.md)
