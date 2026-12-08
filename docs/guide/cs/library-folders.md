---
id: guide.library-folders
title: Složky knihovny a ostatní složky
chapter: Začínáme
lead: Aplikace prochází jakoukoli složku, ale štítky a hledání mají jen složky knihovny. Přidejte složky s vašimi referencemi, části z nich vylučte a složku ze seznamu odeberte, aniž byste přišli o štítky.
version: 0.1.0
minutes: 4
screens: [boards 1, 2, 19, 160]
translatedFrom: 36c235231b7ef91d249b4d5fd1fe0c33a3ac739553dfb7b02f420db5766ce962
---

# Složky knihovny a ostatní složky

Můžete otevřít jakoukoli složku v počítači a vidět její obrázky jako náhledy. Složky, o kterých aplikaci řeknete, tedy složky knihovny, dostanou mnohem víc: štítky, návrhy, hledání podle slov, významu a barvy, duplikáty, podobné obrázky a sekvence. Do knihovny patří vše, co je pod složkou knihovny, i podsložky.

## Co složka knihovny dostane

Složka mimo knihovnu to říká nahoře: **Tato složka není v knihovně. Zobrazuje jen náhledy: žádné štítky ani hledání podle obsahu.** Křížek na jeho konci, **Skrýt pro tuto složku**, ho schová jen pro tu složku; **Nastavení › Složky** vypíše složky, pro které je skrytý, pod **Skrytá upozornění**, každou s **Zobrazit znovu**.

Ve složce knihovny navíc aplikace:

- uchovává štítky, poznámky a odpovědi každého souboru, i když ho v aplikaci přesunete nebo přejmenujete;
- najde soubor podle názvu, štítků a textu, a jakmile zapnete modely, i podle významu nebo barvy;
- složku sleduje, takže soubor, který přidáte nebo změníte v Průzkumníku, se ukáže sám.

## Přidejte složku knihovny

1. V postranním panelu stiskněte tlačítko nabídky vedle **Složky knihovny** a zvolte **Přidat složku knihovny…**.
2. Vyberte složku.

Nebo složku otevřete a nahoře stiskněte **Přidat do knihovny**. Přidat ji můžete i v **Nastavení** › **Složky** tlačítkem **Přidat složku**; tamní tabulka říká, kolik souborů každá složka má a v jakém je stavu, například **Sledováno**.

![Nastavení › Složky: složky knihovny s počtem souborů v každé a vyloučené složky.](../img/cs/library-folders.png)

Složka v datové složce aplikace nebo ve složce modelů, ani žádná pod nimi, nemůže být složkou knihovny. Aplikace to řekne a nic nepřidá.

## Vylučte složky

Některé složky uvnitř složky knihovny do ní nepatří, třeba složka exportů nebo dočasných souborů.

1. Klikněte na složku ve stromu v postranním panelu pravým tlačítkem.
2. Zvolte **Vyloučit z knihovny**.

Složka se už neoznačuje štítky ani neprohledává. Procházet ji můžete dál, i s náhledy. **Nastavení** › **Složky** ukazuje všechny vyloučené složky pod **Vyloučeno z knihovny**; **Znovu zahrnout** je vrátí. Tamtéž **Přidat název nebo vzor** vyloučí každou složku nebo soubor s tímto názvem kdekoli v knihovně, třeba `*.tmp`. Hvězdička zastupuje libovolný text.

> **Tip**
> Vyloučená je i složka, která obsahuje soubor s názvem `.ignore`. Když tento soubor odstraníte, složka se znovu zahrne.

## Odeberte složku knihovny

1. Klikněte na složku knihovny v postranním panelu pravým tlačítkem.
2. Zvolte **Odebrat z knihovny**.

Na disku se nic nezmění: soubory zůstanou, kde jsou. Ze složky se stane obyčejná složka, kterou můžete dál procházet. Její štítky a poznámky zůstávají; zbytek, třeba náhledy, se uchová 30 dní pro případ, že složku přidáte zpět. Stejné **Odebrat z knihovny** je i v **Nastavení** › **Složky**.

## Datová složka a složka modelů zůstávají stranou

Aplikace má vlastní soubory ve dvou složkách: v datové složce, kde jsou štítky a náhledy, a ve složce modelů. Ani jedna nesmí být uvnitř složky knihovny ani žádnou obsahovat, aby aplikace nikdy nepovažovala vlastní soubory za vaše obrázky.

Pokud se překrývají, ukáže **Nastavení** zprávu **Složky se překrývají** a řekne které. Stisknutím **Přesunout datovou složku** nebo **Přesunout složku modelů** složku aplikace přesunete z cesty. Vaše obrázky se nikdy nepřesouvají.

## Related

- [První spuštění](first-start.md)
- [Chybějící soubory](missing-files.md)
- [Prohlídka nastavení](settings.md)
