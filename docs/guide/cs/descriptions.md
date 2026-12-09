---
id: guide.descriptions
title: Popisy
chapter: Modely a popisy
lead: Popisovací model napíše o každém obrázku, o který požádáte, několik vět. Popisy si můžete přečíst a upravit, hledat v nich podle slov i podle významu a převzít štítky, které navrhují.
version: 0.1.0
minutes: 4
screens: [boards 83, 85, 96, 97]
translatedFrom: d63003876aaa1096038226abc2dba537881f538dcb390240f57021eb61d21ff2
---

# Popisy

Popis říká, co obrázek ukazuje: námět, prostředí, styl a případný text v něm. Čte ho hledání podle významu a popisy mohou navrhovat štítky. Píše je model, který si vyberete, na vaší grafické kartě, takže se nikam nic neposílá.

## Zapněte popisy

1. Otevřete **Nástroje** a zvolte **Modely**.
2. V části **Popis obrázků** si přečtěte licenci některého modelu v roli **Popisovací model** a stiskněte **Přijmout a stáhnout**.
3. Chcete-li v popisech hledat podle významu, udělejte totéž s modelem **Textový model** v části **Hledání podle významu**.

Když je model aktivní, popisuje obrázky jen tehdy, když o to požádáte. Chcete-li mít popsané všechny, zapněte na téže stránce v části **Popisy** volbu **Popisovat celou knihovnu na pozadí**. Uvidíte, jak dlouho to při současném tempu potrvá. Nejnovější obrázky jdou první a nové se popisují, jak přibývají.

## Nechte popsat obrázky, složku nebo štítek

- Obrázky: vyberte je, klikněte na jeden z nich pravým tlačítkem a zvolte **Popsat hned**. Přeskočí na začátek fronty.
- Složku: klikněte na ni pravým tlačítkem ve stromu složek a zvolte **Popsat tuto složku…**.
- Štítek: klikněte na něj pravým tlačítkem v postranním panelu a zvolte **Popsat jeho obrázky…**.

U složky, štítku nebo více než 100 obrázků se nejdřív otevře dialog. Řekne, kolik obrázků to je, kolik je už popsaných a jak dlouho to zhruba potrvá. Chcete-li mít složku popsanou, i když do ní přidáte další obrázky, zaškrtněte **Popisovat i obrázky přidané později**. Pak stiskněte tlačítko, například **Popsat 240 obrázků**.

Postup ukazuje karta Popisy ve frontě a to, o co jste požádali, je v části **Vyžádáno**. Tam můžete žádost i zrušit.

## Přečtěte si a upravte popis

V prohlížeči ukazuje část panelu **Popis** popis otevřeného obrázku a model, který ho napsal. Její nabídka **Další akce s popisem** obsahuje **Kopírovat popis**, **Hledat podle tohoto popisu**, **Upravit** a **Popsat znovu**.

1. Zvolte **Upravit**.
2. Změňte text a stiskněte **Uložit**.

Od té chvíle používá hledání i návrhy štítků vaše znění. Popis od modelu zůstane v části **Dřívější**. Když se obrázek popíše znovu, zůstane zobrazené vaše znění. K popisu od modelu se vrátíte volbou **Odebrat vaše znění** v nabídce popisu na kartě **Popisy**.

## Hledejte v popisech

1. Otevřete **Nástroje** a zvolte **Popisy**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>D</kbd>.
2. Pište do pole hledání nad seznamem.
3. Vedle něj zvolte **Slova**, chcete-li hledat přesná slova, nebo **Význam**, chcete-li hledat větou. **Význam** vyžaduje textový model.

Seznam ukazuje každý obrázek s jeho popisem. Zúžit ho můžete podle **Model**, **Popsáno**, **Složka** a **Zobrazit**, třeba jen na ty, které **Nelze popsat**. Vybraný popis se ukáže vpravo, s tlačítky **Otevřít**, **Upravit** a **Popsat znovu**.

```keys
Šipka nahoru / Šipka dolů: Vybrat popis
Enter: Otevřít ho v prohlížeči
Ctrl K: Hledat
```

## Štítky navržené z popisů

Když na kartě **Popisy** vyberete obrázek, ukáže část **Navrhované štítky** štítky, na které jeho popis ukazuje, a shodná slova jsou v textu zvýrazněná. Stisknutím štítek u obrázku potvrdíte, jeho × ho odmítne. Když hledáte podle významu, ukazuje **Štítky podobné této větě** štítky, jejichž vlastní popisy mají nejblíž k tomu, co jste napsali.

Má-li štítek vlastní popis, může ho popisovací model porovnat s každým obrázkem. Zapněte **Navrhovat štítky celé knihovně na pozadí** v části **Štítky s popisem** v **Nastavení** › **Štítky**. Návrhy na vás počkají na kartě **Kontrola**.

> **Note**
> Popisy se do vašich souborů nikdy nezapisují. Chcete-li popis mít vedle obrázku pro jiný program, zapište soubor metadat.

## Related

- [Modely a balíček GPU](models.md)
- [Hledání podle významu](search-meaning.md)
- [Soubory metadat vedle obrázků](metadata-files.md)
