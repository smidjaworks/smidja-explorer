---
id: guide.deleting
title: Odstraňování a koš
chapter: Bezpečí vašich dat
lead: Když to povolíte, aplikace umí přesouvat soubory do koše Windows, a nikam jinam. Vrátit zpět je přinese zpět i se štítky a poznámkami.
version: 0.1.0
minutes: 3
screens: [board 129]
translatedFrom: f7b7e0c0110b5cb2868e68ff457e8d11e64c0b46248446b3f5535a469ad88568
---

# Odstraňování a koš

Vaše soubory patří vám. Dokud odstraňování nezapnete, aplikace nemůže odebrat žádný soubor, a i potom soubor vždy skončí jen v koši Windows, a to až poté, co se vás aplikace zeptá.

## Povolte odstraňování

1. Otevřete **Nastavení** a zvolte **Soubory**.
2. Zapněte **Povolit odstraňování souborů**.

Dokud je vypnuté, <kbd>Delete</kbd> s vašimi soubory nic neudělá: oznámení to řekne a jeho tlačítko **Otevřít Nastavení** vás k přepínači dovede.

## Přesuňte soubory do koše

1. Ve složce vyberte soubory: <kbd>Ctrl</kbd> a kliknutí přidá jeden, <kbd>Shift</kbd> a kliknutí celou řadu.
2. Stiskněte <kbd>Delete</kbd>, nebo na jeden z nich klikněte pravým tlačítkem a zvolte **Přesunout do koše**.
3. Přečtěte si dotaz a stiskněte **Přesunout 3 soubory**, nebo **Zrušit**.

![Otázka předtím, než soubor půjde do koše.](../img/cs/delete-question.png)

Oznámení řekne **Do koše přesunuty 3 soubory**. Pokud se soubor na disku změnil, zatímco jste odpovídali, zůstane na místě a oznámení to řekne. V kolekci <kbd>Delete</kbd> soubor jen vyjme z kolekce; soubor sám zůstane, kde je.

## Vraťte soubory zpět

1. Stiskněte v oznámení **Vrátit zpět**, nebo <kbd>Ctrl</kbd>+<kbd>Z</kbd>.

Soubory se vrátí do svých složek i se štítky a poznámkami. Vrátit zpět jde i později, z **Historie**, dokud jsou soubory v koši.

Soubor můžete z koše Windows vrátit i sami. Aplikace si 30 dní pamatuje, co o souboru přesunutém do koše věděla, takže soubor vrácený do té doby do složky knihovny znovu najde své štítky a poznámku.

> **Caution: duplikáty přesouvají štítky**
> Když **Duplikáty** pošlou kopii do koše, její štítky a poznámka přejdou na ponechanou kopii. Vrátit zpět soubor vrátí i s nimi; vrácený z koše ručně se vrátí bez nich.

## Co aplikace nikdy neudělá

- Nikdy neodstraní soubor natrvalo a nikdy nevysype koš.
- Nikdy neodstraní složku. **Odebrat z knihovny** jen přestane složku označovat štítky a prohledávat; složka i její soubory zůstanou na disku.
- Odebrání chybějících souborů z knihovny odebere jen to, co si o nich aplikace uložila; na disku se ničeho nedotkne.

Každý přesun do koše i každý vrácený soubor je v [protokolu souborů](file-log.md).

## Related

- [Vrátit zpět a znovu](undo.md)
- [Úklid duplikátů](duplicates.md)
- [Protokol souborů](file-log.md)
