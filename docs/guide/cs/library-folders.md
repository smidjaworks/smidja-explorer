---
id: guide.library-folders
title: Složky knihovny a ostatní složky
chapter: Začínáme
lead: Aplikace umí procházet jakoukoli složku, ale štítky a hledání mají jen složky knihovny. Přidejte složky s vašimi referencemi, vynechte části, které nepotřebujete, a složku ze seznamu odeberte, aniž byste přišli o její štítky.
version: 0.1.0
minutes: 4
screens: [boards 1, 2, 19, 160]
translatedFrom: 67dbca51fbe4e68a6d0825edb57523ddc691d0adfd1f20e2b58e250e688e60ea
---

# Složky knihovny a ostatní složky

Můžete otevřít jakoukoli složku v počítači a vidět její obrázky jako náhledy. Složky, které přidáte do knihovny, dostanou mnohem víc: štítky, návrhy, hledání podle slov, významu a barvy, duplikáty, podobné obrázky a sekvence. Do knihovny patří vše uvnitř složky knihovny, včetně podsložek.

## Co složka knihovny dostane

Složka mimo knihovnu vám to řekne nahoře: **Tato složka není v knihovně. Zobrazuje jen náhledy: žádné štítky ani hledání podle obsahu.** Křížek na konci tohoto řádku, **Skrýt pro tuto složku**, upozornění schová jen pro tu složku. **Nastavení › Složky** vypíše složky, pro které jste ho skryli, pod **Skrytá upozornění**, každou s **Zobrazit znovu**.

Ve složce knihovny navíc aplikace:

- uchovává štítky, poznámky a odpovědi každého souboru, i když soubor v aplikaci přesunete nebo přejmenujete;
- najde soubor podle názvu, štítků, textu a barev, a jakmile nainstalujete modely, i podle významu;
- složku sleduje, takže soubor, který přidáte nebo změníte v Průzkumníku, se ukáže sám od sebe.

## Přidejte složku knihovny

1. V postranním panelu stiskněte tlačítko nabídky vedle **Složky knihovny** a zvolte **Přidat složku knihovny…**.
2. Vyberte složku.

Můžete také složku otevřít a nahoře stisknout **Přidat do knihovny**. Nebo použijte **Přidat složku** v **Nastavení** › **Složky**, kde tabulka ukazuje, kolik souborů každá složka má a v jakém je stavu, například **Sledováno**.

![Nastavení › Složky: složky knihovny s počtem souborů v každé a vyloučené složky.](../img/cs/library-folders.png)

Složka knihovny musí být na jednotce uvnitř tohoto počítače. Složku na síťové jednotce nebo na vyměnitelné, třeba na USB disku, můžete procházet, ale ne přidat, a stejně tak složku uvnitř datové složky aplikace nebo složky modelů. Když to zkusíte, aplikace vám řekne proč a nic nepřidá.

## Vylučte složky

Některé složky uvnitř složky knihovny do ní nepatří, třeba složka exportů nebo dočasných souborů.

1. Klikněte na složku ve stromu v postranním panelu pravým tlačítkem.
2. Zvolte **Vyloučit z knihovny…**.
3. Přečtěte si dotaz a stiskněte **Vyloučit**.

Složka se už neoznačuje štítky ani neprohledává, ale procházet ji jako náhledy můžete dál. **Nastavení** › **Složky** ukazuje všechny vyloučené složky pod **Vyloučeno z knihovny** a **Znovu zahrnout** složku vrátí. Vyloučená složka zůstane vyloučená, i když ji v aplikaci přejmenujete nebo přesunete, pokud se nesloučí se složkou, která už tam je. Tamtéž **Přidat název nebo vzor** vyloučí každou složku nebo soubor s tímto názvem kdekoli v knihovně, třeba `*.tmp`. Hvězdička zastupuje libovolný text.

> **Tip**
> Vyloučená je i složka, která obsahuje soubor s názvem `.ignore`. Chcete-li ji znovu zahrnout, tento soubor smažte.

## Odeberte složku knihovny

1. Klikněte na složku knihovny v postranním panelu pravým tlačítkem.
2. Zvolte **Odebrat z knihovny…**.
3. Přečtěte si dotaz a stiskněte **Odebrat z knihovny**.

Na disku se nic nezmění a soubory zůstanou, kde jsou. Ze složky se stane obyčejná složka, kterou můžete dál procházet. Její štítky, poznámky i vaše další odpovědi, třeba potvrzené sekvence a skupiny, které jste vytvořili, zůstávají. Vše ostatní, třeba náhledy, se uchová 30 dní pro případ, že složku přidáte zpět. Stejnou volbu **Odebrat z knihovny…** najdete i v **Nastavení** › **Složky**.

## Datová složka a složka modelů zůstávají stranou

Aplikace má vlastní soubory ve dvou složkách: v datové složce, kde jsou štítky a náhledy, a ve složce modelů. Ani jedna nesmí být uvnitř složky knihovny ani žádnou obsahovat. Aplikace si tak nikdy nesplete vlastní soubory s vašimi obrázky.

Pokud se překrývají, ukáže **Nastavení** zprávu **Složky se překrývají** a řekne, které to jsou. Stisknutím **Přesunout datovou složku** nebo **Přesunout složku modelů** složku aplikace přesunete z cesty. Vaše obrázky se nikdy nepřesouvají.

## Related

- [První spuštění](first-start.md)
- [Chybějící soubory](missing-files.md)
- [Prohlídka nastavení](settings.md)
