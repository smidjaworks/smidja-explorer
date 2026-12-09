---
id: guide.file-log
title: Protokol souborů
chapter: Bezpečí vašich dat
lead: Každou změnu, kterou aplikace udělá ve vašich souborech, zapíše před ní i po ní. Na kartě Protokol souborů změny najdete podle dne, podle souboru i podle toho, jak skončily.
version: 0.1.0
minutes: 4
screens: [boards 56, 62]
translatedFrom: 95ae7b0ff000a6c7ca8f3f1574a204be83482a21bb70be2b67a7fb34d9cf3d3b
---

# Protokol souborů

Každé kopírování, přesunutí, přejmenování, nová složka i přesunutí do koše se zapíše do protokolu souborů, spolu s časem, s tím, co o změnu požádalo, a s tím, jak skončila. Když aplikace do protokolu zapisovat nemůže, změnu neudělá: kopírování, přesouvání, přejmenování a odstraňování počká, ale procházet můžete dál. Protokol zaznamenává i změny, které ve složkách knihovny udělaly jiné programy.

## Přečtěte si každou změnu svých souborů

1. Otevřete **Nástroje** a zvolte **Protokol souborů**.
2. V seznamu vyberte záznam. Klávesami <kbd>Šipka nahoru</kbd> a <kbd>Šipka dolů</kbd> se jím pohybujete.

Nejnovější záznamy jsou nahoře, se sloupci **Čas**, **Akce**, **Soubor**, **Kdo**, **Výsledek** a **Trvání**. Vpravo je vše, co protokol o vybraném záznamu ví, s tlačítky **Zobrazit soubor v Průzkumníkovi** a **Zobrazit jeho krok v historii**. Funguje to i obráceně: nabídka kroku na kartě **Historie** má položku **Zobrazit v protokolu souborů**, která ukáže jen záznamy toho kroku.

![Protokol souborů: záznamy dne a vpravo vše, co protokol říká o vybraném záznamu, souboru přesunutém mimo aplikaci.](../img/cs/file-log.png)

Nad seznamem je souhrn, který počítá záznamy dne podle akce a podle toho, jak skončily. Stisknutím některého výsledku, třeba **Selhalo: 3**, zobrazíte jen tyto záznamy.

## Najděte změnu podle dne

1. Stiskněte **Den** a zvolte den nebo období: **Posledních 7 dní**, **Posledních 30 dní** nebo **Vše, co protokol uchovává**.
2. Chcete-li dny vybrat sami, zvolte **Vybrat dny…**, vyplňte **Od** a **Do** a stiskněte **Zobrazit**.

Šipky vedle **Den** přejdou na předchozí nebo následující den.

## Najděte změnu podle souboru nebo podle toho, kdo ji udělal

1. Do pole **Část cesty** napište třeba název složky nebo `knight`.
2. Výběr zužte pomocí **Co**, **Výsledek** a **Kdo**. **Co** umí ukázat **Každá změna mimo aplikaci**, tedy změny, které ve složkách knihovny udělaly jiné programy.
3. Stisknutím **Vymazat filtry** uvidíte znovu vše.

**Kdo** říká, jestli o změnu požádali vy, například **Vy: přejmenování**, nebo některá část aplikace, například **Kopírování a přesun** nebo **Import ze složky**.

## Jak dlouho se uchovává a čtení

1. Stiskněte **Nastavení** nahoře na kartě, nebo otevřete **Nastavení** › **Soubory**.
2. V části **Protokol souborů** zvolte, co zaznamenává **Čtení**.

```props
Vypnuto: Zaznamenávají se jen změny. Toto je výchozí nastavení.
Počty: Navíc jednou za minutu, kolik souborů si každá část aplikace prohlédla a přečetla.
Každé čtení: Řádek pro každý prohlédnutý nebo přečtený soubor. Slouží k dohledání chyby a protokol se rychle plní.
```

Protokol zůstává v tomto počítači. Obsahuje cesty a velikosti, nikdy obsah vašich souborů. Aplikace do něj jen přidává: po 10 MB začne nový soubor a uchovává jich deset, nejstarší zahodí. Vedle **Otevřít protokol souborů** je **Zobrazit v Průzkumníkovi**, které soubory ukáže; otevře je libovolný textový editor.

> **Tip**
> Jakmile chybu najdete, **Každé čtení** zase vypněte. Úplné projití knihovny zapíše zhruba jeden řádek na obrázek, takže ve velké knihovně nejstarší záznamy zmizí mnohem dřív.

## Related

- [Vrátit zpět a znovu](undo.md)
- [Odstraňování a koš](deleting.md)
- [Soukromí](privacy.md)
