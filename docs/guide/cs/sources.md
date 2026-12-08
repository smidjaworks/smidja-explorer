---
id: guide.sources
title: Zdroje, weby a dávky
chapter: Import a export
lead: Aplikace zjistí, odkud který obrázek v knihovně pochází, tedy web, příspěvek a autora, a soubory, které přišly spolu, sdruží do dávek, které můžete pojmenovat a znovu otevřít.
version: 0.1.0
minutes: 3
screens: [boards 36, 52]
translatedFrom: 2ed622fc219f876746e81a15ec077cbc260c9e252fe732fc33d792efba286e98
---

# Zdroje, weby a dávky

Reference má větší cenu, když víte, odkud je. Aplikace to zjišťuje z toho, co už ve vašem počítači je: ze záznamu, který si Windows vedou o stažení, z názvu souboru a z textového souboru uloženého vedle něj. Na internetu nic nedohledává.

## Odkud soubor pochází

1. Otevřete obrázek v prohlížeči.
2. V panelu otevřete část **Zdroj**.

Uvidíte **Web**, **Příspěvek** a **Autor**, pokud jsou známé, dále **Jistota**, tedy jak si je aplikace jistá, a **Zjištěno z**, tedy odkud to ví:

- **Záznam o stažení**: Windows si při stažení souboru poznamenaly jeho adresu.
- **Název souboru**: název odpovídá vzoru, jakým soubory pojmenovává některý web.
- **Doprovodný soubor**: vedle leží soubor `.txt`, `.json` nebo `.yaml` se stejným názvem.

Zdroje se čtou na pozadí a jen ve složkách knihovny. Dokud soubor není přečtený, stojí u části **Zatím nepřečteno**.

## Najděte soubory z jednoho webu

Když je otevřená složka knihovny, uvádí postranní panel **Weby** a u každého, kolik souborů z něj pochází. Stisknutím webu zobrazíte jeho soubory z celé knihovny. Čip nad mřížkou říká, podle čeho je zobrazení filtrované; jeho × vás vrátí do složky.

> **Tip**
> Totéž udělá na řádku hledání `site:` a dá se kombinovat se slovy a štítky.

## Dávky a jejich popisky

Soubory, které přijdou do složky knihovny spolu, z jednoho stahování nebo jednoho kopírování, tvoří dávku. **Dávky** v postranním panelu uvádějí ty nejnovější; **Všechny dávky** otevře kartu **Dávky** se všemi, kterou zúžíte podle **Web** a **Kdy**.

Chcete-li dávce dát název, který poznáte:

1. Klikněte na ni pravým tlačítkem a zvolte **Přejmenovat popisek**.
2. Napište popisek, například `reference brnění`, a stiskněte **Uložit popisek**.

Stisknutím dávky zobrazíte její soubory. **Otevřít na nové kartě** v její nabídce ji otevře vedle složky, ve které jste. **Vymazat popisek** popisek zase odebere.

```keys
Šipka nahoru / Šipka dolů: Vybrat dávku
Enter: Otevřít ji
Ctrl Enter: Otevřít ji na nové kartě
Ctrl K: Najít
```

## Related

- [Hledání podle slov a štítků](search.md)
- [Úklid duplikátů](duplicates.md)
- [Export a import](export.md)
