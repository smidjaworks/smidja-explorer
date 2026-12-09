---
id: guide.language
title: Volba jazyka
chapter: Nastavení
lead: Aplikace je k dispozici v angličtině a češtině. Dokud nezvolíte jinak, řídí se Windows, a vaše vlastní názvy se nikdy nepřekládají.
version: 0.1.0
minutes: 2
screens: [board 119]
translatedFrom: d82db7aa9d5253062343244649d36b2106e099f5aa87e1575f60b5f95567d682
---

# Volba jazyka

Texty aplikace, tedy nabídky, tlačítka a zprávy, jsou v angličtině a češtině. Názvy, které jste zadali vy, třeba složky, štítky, kolekce a poznámky, zůstávají v obou jazycích přesně tak, jak jste je napsali.

## Zvolte jazyk

1. Otevřete **Nastavení** a zvolte **Jazyk**.
2. U položky **Jazyk aplikace** zvolte **Podle Windows**, **English** nebo **Čeština**.

![Nastavení › Jazyk se zvoleným jazykem aplikace.](../img/cs/language.png)

Změna se projeví hned, v okně i v nabídce ikony v oznamovací oblasti. Úvodní okno přejde na nový jazyk od příštího spuštění.

Na začátku je zvoleno **Podle Windows**. Řádek vedle volby říká, proč je aplikace právě v tomto jazyce, například **Zvolili jste češtinu.** Pokud je Windows v jazyce, do kterého aplikace přeložená není, používá angličtinu.

## Co se překládá

```props
Aplikace: Nabídky, tlačítka, zprávy, nápověda ke klávesnici a nabídka v oznamovací oblasti
Dodané názvy: Média, se kterými aplikace přichází (fotografie, skica), a jejich skupiny, dokud je nepřejmenujete; druhy štítků
Formáty: Data, čísla, velikosti a počty
```

Data, čísla a velikosti se řídí zvyklostmi daného jazyka, takže anglické `1.2 GB` je česky `1,2 GB`.

## Co se nikdy nepřekládá

```props
Vaše názvy: Soubory, složky, štítky, kolekce, poznámky a vaše popisy
Slova modelů: Štítky navržené štítkovacími modely a popisy, které píše model, a to v angličtině
Klíče hledání: tag:, kind:, width: a další, aby uložené zobrazení fungovalo v obou jazycích
```

> **Tip**
> Štítky navržené modelem přicházejí anglicky. Ve správci štítků dejte štítku druhý název ve svém jazyce a najdete ho podle kteréhokoli z nich.

## Related

- [Prohlídka nastavení](settings.md)
- [Pořádek ve štítcích](tag-manager.md)
- [Hledání podle slov a štítků](search.md)
