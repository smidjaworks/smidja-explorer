---
id: guide.search-meaning
title: Hledání podle významu
chapter: Hledání
lead: Napište větu, třeba rytíř v dešti, a aplikace najde obrázky, které to zobrazují, i když to žádný název souboru ani štítek neříká.
version: 0.1.0
minutes: 3
screens: [boards 73, 86, 96]
translatedFrom: 09c75304eca33853f467a7c06a103c7b70e1d64643aad757454286e6c879c7d5
---

# Hledání podle významu

Hledání podle slov najde, co říká název souboru, jeho štítky nebo text. Hledání podle významu najde, co obrázek skutečně zobrazuje. Aplikace porovná vaši větu se samotnými obrázky přímo na vašem počítači pomocí modelu podobnosti obrázků.

## Napište větu

1. Otevřete složku knihovny a klikněte do pole hledání.
2. Napište, co hledáte, například `a knight in the rain`.
3. V seznamu pod polem zvolte jeho poslední řádek, **Hledat podle toho, co obrázky zobrazují: „a knight in the rain“**. Nebo v poli stiskněte <kbd>Shift</kbd>+<kbd>Enter</kbd>, čímž se celý text hned hledá podle významu, ať je seznam posunutý kamkoli.

Věta se změní na čip **Vypadá jako: a knight in the rain** a nahoře budou obrázky, které jí odpovídají nejlépe, seřazené podle **Nejlepší shoda**. Pruh pod panelem nástrojů ukazuje, s kolika obrázky se věta porovnala. Stejně jako u slov vybíráte, kde hledat, volbami **Tato složka**, **S podsložkami** a **Celá knihovna** na konci pole hledání. Totéž udělá zápis `like:"a knight in the rain"`.

Slova a štítky ve stejném hledání výsledky zúží a věta seřadí, co zbude. Například `tag:armor like:"in the rain"` najde obrázky zbroje a nejdeštivější dá nahoru.

> **Note**
> Model přečte zhruba prvních 40 slov věty. Nejlépe funguje krátká věta, která říká, co na obrázku je.

## Když model ještě nemáte

Hledání podle významu potřebuje model podobnosti obrázků. Bez něj je řádek v seznamu šedý a vysvětluje proč, <kbd>Shift</kbd>+<kbd>Enter</kbd> nic neudělá a banner nad soubory nabídne **Otevřít Modely**. Model stáhnete v Modelech v části **Hledání obrázků**.

Jakmile ho máte, model čte vaše obrázky na pozadí. Dokud je nepřečte všechny, banner ukazuje, kolik jich už zvládl, a ostatní se ve výsledcích zatím neobjeví.

## Podle obrázku a podle popisu

Když mají obrázky popisy, aplikace hledá i v nich a obojí spojí do jednoho pořadí. K tomu jsou potřeba dva další modely. Popisovací model napíše o každém obrázku pár vět a textový model je přečte. Oba najdete v Modelech, v částech **Popis obrázků** a **Hledání podle významu**.

V zobrazení **Podrobnosti** má každý z nich vlastní sloupec:

```props
Nejlepší shoda: Oba výsledky dohromady
Podle obrázku: Jak dobře odpovídá obrázek, podle modelu podobnosti obrázků
Podle popisu: Jak dobře odpovídá jeho popis
Z popisu: Věta popisu, která odpovídá nejlépe, s vyznačenými slovy
```

V mřížce malá značka na dlaždici říká, který z nich ji našel a jak moc si je jistý. Banner upozorní, když mohl hledat jen jeden z nich, nebo kolik obrázků ještě není popsaných.

## Hledejte v popisech

Karta **Popisy** ukazuje, co popisovací model o každém obrázku napsal. Když píšete do pole hledání, seznam pod ním nabídne **Hledat v popisech**. Ta otevře kartu s vašimi slovy, kde můžete v textu popisů hledat podle slov, nebo podle významu věty.

## Related

- [Hledání podle slov a štítků](search.md)
- [Popisy](descriptions.md)
- [Modely a balíček GPU](models.md)
