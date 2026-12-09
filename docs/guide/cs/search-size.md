---
id: guide.search-size
title: Hledání podle velikosti
chapter: Hledání
lead: Najděte obrázky dost velké pro to, co potřebujete, nebo jen ty na výšku, na šířku či čtvercové.
version: 0.1.0
minutes: 3
screens: [board 114]
translatedFrom: 4dddc8a1ea988338959c985f100162d30137f160b900c7497dd19908d303396d
---

# Hledání podle velikosti

Hledejte podle velikosti, když potřebujete referenci dost velkou na tisk nebo přiblížení, nebo jen vysoké obrázky pro postavu v celé výšce. Velikosti se měří tak, jak obrázek vidíte, tedy i po otočení, které jste mu dali. Hledání podle velikosti funguje jen ve složkách knihovny.

## Obrázky aspoň takhle velké

1. Otevřete složku knihovny.
2. Stiskněte **Hledat podle velikosti obrázku**, tlačítko za hledáním podle barvy.
3. V části **Pixely** napište číslo do pole **Aspoň** nebo **Nejvýše** u **Šířka**, **Výška** nebo **Delší strana**.

Hledání běží, jak píšete, a každá hodnota se v poli hledání stane čipem, například **Šířka aspoň 1 920**. Každá dlaždice má pod sebou svou velikost, například `2 560 × 1 440`. **Vymazat velikosti** je odebere všechny.

**Delší strana** je ta větší z šířky a výšky. `long:>=2000` tedy najde obrázky, které mají na delší straně aspoň 2 000 pixelů, ať stojí, nebo leží.

> **Note**
> Velikosti nových souborů se čtou na pozadí. Soubor, jehož velikost ještě není známa, je z hledání podle velikosti vynechán. Pruh říká, kolik jich bylo vynecháno, a banner, kolik jich ještě zbývá přečíst.

## Na výšku, na šířku, čtverec

1. Ve stejném okně zvolte v části **Orientace** možnost **Na výšku**, **Na šířku** nebo **Čtverec**. **Libovolná** ji zase zruší.
2. Přesnější tvar zvolíte v části **Poměr stran**, například `16:9`, nebo **Jiný poměr…**, kam napíšete vlastní.

![Hledání podle velikosti obrázku se zvolenou orientací Na výšku; pod každou dlaždicí je její velikost.](../img/cs/size-popover.png)

Obrázek se počítá jako čtverec, když se jeho strany liší nejvýše o 1 %.

## Napište ji do pole hledání

Všechno z okna můžete napsat i do pole hledání a kombinovat se slovy a štítky:

```props
Přesně tak široký: `width:1920`
Aspoň tak vysoký: `height:>=1080`
Menší než: `width:<1000`
Mezi dvěma velikostmi: `width:1000..2000`
Delší strana: `long:>=3840`
Poměr stran: `ratio:16:9`
Tvar: `orientation:portrait`
```

Během psaní `width:` nabídne seznam pod polem běžné hodnoty a **Vybrat velikost…** otevře okno. Poměr můžete zapsat jako `16:9`, `16/9` nebo `1.78`. Minus před velikostí ji vyloučí: `-orientation:square`.

Když velikosti nic neodpovídá, prázdná stránka řekne, kolik souborů by ukázal zbytek vašeho hledání, a nabídne **Vymazat velikosti**.

## Related

- [Hledání podle slov a štítků](search.md)
- [Zobrazení, řazení a velikost dlaždic](views.md): seřaďte podle velikosti a uvidíte největší nahoře.
- [Prohlížeč](viewer.md)
