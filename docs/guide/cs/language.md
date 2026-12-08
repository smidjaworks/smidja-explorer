---
id: guide.language
title: Volba jazyka
chapter: Nastavení
lead: Aplikace mluví anglicky a česky. Dokud nezvolíte jinak, řídí se Windows; vaše vlastní názvy se nikdy nepřekládají.
version: 0.1.0
minutes: 2
screens: [board 119]
translatedFrom: 4a886e08050d8b7d465d9f5fd6ed3bcbc7b21fb84f493a6a15e474124744889d
---

# Volba jazyka

Texty aplikace, tedy nabídky, tlačítka a zprávy, jsou v angličtině a češtině. Názvy, které jste zadali vy, třeba složky, štítky, kolekce a poznámky, zůstávají v obou jazycích tak, jak jste je napsali.

## Zvolte jazyk

1. Otevřete **Nastavení** a zvolte **Jazyk**.
2. U položky **Jazyk aplikace** zvolte **Podle Windows**, **English** nebo **Čeština**.

Změna se projeví hned, v okně i v nabídce ikony v oznamovací oblasti. Úvodní okno se přizpůsobí až od příštího spuštění.

Na začátku je zvoleno **Podle Windows**. Vedle volby je řádek, který říká, proč je aplikace v daném jazyce, například **Zvolili jste češtinu.** Když je Windows v jazyce, do kterého aplikace přeložená není, je aplikace anglicky.

## Co se překládá

```props
Aplikace: Nabídky, tlačítka, zprávy, nápověda ke klávesnici, nabídka ikony v oznamovací oblasti
Dodané názvy: Média, která aplikace přinesla (fotografie, skica), a jejich skupiny, dokud je nepřejmenujete; druhy štítků
Formáty: Data, čísla, velikosti a počty
```

Data, čísla a velikosti se píšou tak, jak je píše daný jazyk, takže anglické `1.2 GB` je česky `1,2 GB`.

## Co se nikdy nepřekládá

```props
Vaše názvy: Soubory, složky, štítky, kolekce, poznámky, vaše popisy
Slova modelů: Štítky navržené štítkovacími modely a popisy, které píše model, v angličtině
Klíče hledání: tag:, kind:, width: a další, aby uložené zobrazení fungovalo v obou jazycích
```

> **Tip**
> Štítek, který navrhne model, přijde anglicky. Ve správci štítků mu dejte jiný název ve vašem jazyce a najdete ho podle obou názvů.

## Related

- [Prohlídka nastavení](settings.md)
- [Pořádek ve štítcích](tag-manager.md)
- [Hledání podle slov a štítků](search.md)
