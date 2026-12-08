---
id: guide.search-size
title: Hledání podle velikosti
chapter: Hledání
lead: Najděte obrázky dost velké pro to, co potřebujete, nebo jen ty na výšku, na šířku či čtvercové.
version: 0.1.0
minutes: 3
screens: [board 114]
translatedFrom: 22be379c4bcb82d7c39cddff88225502dc8c06d3328f53bb972b823de5d09ebb
---

# Hledání podle velikosti

Když potřebujete referenci dost velkou na tisk nebo přiblížení, nebo jen vysoké obrázky pro postavu v celé výšce, hledejte podle velikosti. Velikosti platí tak, jak obrázek vidíte, tedy po otočení. Velikosti se hledají jen ve složkách knihovny.

## Obrázky aspoň takhle velké

1. Otevřete složku knihovny.
2. Stiskněte **Hledat podle velikosti obrázku**, tlačítko za hledáním podle barvy.
3. V části **Pixely** napište číslo do pole **Aspoň** nebo **Nejvýše** u **Šířka**, **Výška** nebo **Delší strana**.

Hledání běží, jak píšete, a každá hodnota je v poli hledání čip, například **Šířka aspoň 1 920**. Pod každou dlaždicí je její velikost, například `2 560 × 1 440`. **Vymazat velikosti** je odebere všechny.

**Delší strana** je šířka nebo výška, podle toho, která je větší: `long:>=2000` najde obrázky, které mají na delší straně aspoň 2 000 pixelů, ať stojí, nebo leží.

> **Note**
> Velikosti nových souborů se čtou na pozadí. Soubor, jehož velikost ještě není známa, je z hledání podle velikosti vynechán; pruh říká, kolik jich je, a banner, kolik jich zbývá přečíst.

## Na výšku, na šířku, čtverec

1. Ve stejném okně zvolte v části **Orientace** možnost **Na výšku**, **Na šířku** nebo **Čtverec**. **Libovolná** ji zruší.
2. Přesnější tvar zvolíte v části **Poměr stran**, například `16:9`, nebo **Jiný poměr…**, kam napíšete vlastní.

![Hledání podle velikosti obrázku se zvolenou orientací Na výšku; pod každou dlaždicí je její velikost.](../img/cs/size-popover.png)

Čtverec je obrázek, jehož strany se liší nejvýše o 1 %.

## Napište ji do pole hledání

Všechno, co nabízí okno, můžete napsat i do pole hledání a kombinovat se slovy a štítky:

```props
Přesně tak široký: width:1920
Aspoň tak vysoký: height:>=1080
Méně než: width:<1000
Mezi dvěma hodnotami: width:1000..2000
Delší strana: long:>=3840
Poměr stran: ratio:16:9
Tvar: orientation:portrait
```

Když píšete `width:`, seznam pod polem nabídne běžné hodnoty a **Vybrat velikost…** otevře okno. Poměr se dá zapsat jako `16:9`, `16/9` nebo `1.78`. Minus před velikostí ji vyloučí: `-orientation:square`.

Když žádný obrázek takovou velikost nemá, prázdná stránka řekne, kolik souborů zbytek hledání připouští, a nabídne **Vymazat velikosti**.

## Related

- [Hledání podle slov a štítků](search.md)
- [Zobrazení, řazení a velikost dlaždic](views.md): seřaďte podle velikosti a uvidíte největší nahoře.
- [Prohlížeč](viewer.md)
