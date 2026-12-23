---
id: guide.deleting
title: Odstraňování a koš
chapter: Bezpečí vašich dat
lead: Jakmile to povolíte, aplikace umí přesouvat soubory do koše Windows, a nikam jinam. Vrátit zpět je přinese zpět i se štítky a poznámkami.
version: 0.1.0
minutes: 3
screens: [board 129]
translatedFrom: b53a261c814876764d151e32dbbe5f3b35bfa02792960129c2d188ca06035ee1
---

# Odstraňování a koš

Vaše soubory patří vám. Dokud odstraňování nezapnete, aplikace nemůže odebrat žádný soubor. I potom soubor vždy skončí jen v koši Windows, a to až poté, co se vás aplikace zeptá.

## Povolte odstraňování

1. Otevřete **Nastavení** a zvolte **Soubory**.
2. Zapněte **Povolit odstraňování souborů**.

Dokud je vypnuté, klávesa <kbd>Delete</kbd> se vašich souborů nedotkne. Oznámení vám to řekne a jeho tlačítko **Otevřít Nastavení** vás dovede rovnou k přepínači.

## Přesuňte soubory do koše

1. Ve složce vyberte soubory. <kbd>Ctrl</kbd>+kliknutí přidá jeden soubor, <kbd>Shift</kbd>+kliknutí celou řadu.
2. Stiskněte <kbd>Delete</kbd>, nebo na jeden z nich klikněte pravým tlačítkem a zvolte **Přesunout do koše**.
3. Přečtěte si dotaz a stiskněte **Přesunout 3 soubory**, nebo **Zrušit**.

![Dotaz, který aplikace položí, než soubor půjde do koše.](../img/cs/delete-question.png)

Oznámení to potvrdí zprávou **Do koše přesunuty 3 soubory**. Pokud se soubor na disku změnil, zatímco byl dotaz otevřený, aplikace ho nechá na místě a oznámení vám to řekne. V kolekci <kbd>Delete</kbd> soubor jen vyjme z kolekce; soubor sám zůstane, kde je.

## Vraťte soubory zpět

1. Stiskněte v oznámení **Vrátit zpět**, nebo <kbd>Ctrl</kbd>+<kbd>Z</kbd>.

Soubory se vrátí do svých složek i se štítky a poznámkami. Vrátit je můžete i později z **Historie**, dokud jsou ještě v koši.

Soubor můžete z koše Windows obnovit i sami. Aplikace si 30 dní pamatuje, co o odstraněném souboru věděla, takže když ho do té doby vrátíte do složky knihovny, dostane své štítky a poznámku zpět.

> **Caution: duplikáty přesouvají štítky**
> Když **Duplikáty** pošlou kopii do koše, její štítky a poznámka přejdou na kopii, kterou jste si nechali. Vrátit zpět soubor obnoví i s nimi, ale když ho obnovíte z koše ručně, vrátí se bez nich.

## Co aplikace nikdy neudělá

- Nikdy neodstraní soubor natrvalo a nikdy nevysype koš.
- Nikdy neodstraní složku. **Odebrat z knihovny…** jen zastaví označování a prohledávání té složky; složka i její soubory zůstanou na disku.
- Odebrání chybějících souborů z knihovny smaže jen to, co si o nich aplikace uložila. Na disku se ničeho nedotkne.

Každý soubor poslaný do koše i každý vrácený se zapíše do [protokolu souborů](file-log.md).

## Related

- [Vrátit zpět a znovu](undo.md)
- [Úklid duplikátů](duplicates.md)
- [Protokol souborů](file-log.md)
