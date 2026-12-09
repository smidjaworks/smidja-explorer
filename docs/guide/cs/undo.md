---
id: guide.undo
title: Vrátit zpět a znovu
chapter: Bezpečí vašich dat
lead: Téměř každou změnu v aplikaci můžete vrátit zpět, po jednom kroku nebo mnoho najednou, i po restartu aplikace. Karta Historie ukazuje všechny kroky.
version: 0.1.0
minutes: 4
screens: [boards 42, 184]
translatedFrom: 58396bac61643567d609cc234da6013488b9ead71d2e7d2e606b8e89f395684a
---

# Vrátit zpět a znovu

Štítky, odpovědi v kontrole, kolekce, uložená zobrazení, přejmenování, přesuny, kopie i přesuny do koše se ukládají jako kroky, které můžete vrátit zpět. Aplikace si pamatuje vašich posledních 50 kroků po dobu 30 dní, i když ji mezitím restartujete.

## Vraťte zpět poslední krok

Hned po každé změně se dole objeví oznámení, které říká, co se stalo.

1. Stiskněte v oznámení **Vrátit zpět**, nebo kdekoli v aplikaci <kbd>Ctrl</kbd>+<kbd>Z</kbd>. Tlačítko **Vrátit zpět** v oznámení tu klávesu ukazuje.

Oznámení pak řekne, co se vrátilo, například **Vráceno zpět: Přidán štítek „knight“ k 12 souborům**. Můžete také kliknout pravým tlačítkem na soubor nebo na prázdné místo ve složce: nabídka začíná stejným krokem, například **Vrátit zpět: Přidán štítek „knight“ k 12 souborům**.

## Proveďte krok znovu

1. Stiskněte **Znovu** v oznámení o vrácení, nebo <kbd>Ctrl</kbd>+<kbd>Y</kbd>.

Totéž udělá <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd>. Vrácený krok můžete provést znovu, dokud neuděláte novou změnu; potom už je pryč.

```keys
Ctrl Z: Vrátit zpět poslední krok
Ctrl Y: Provést znovu
Ctrl Shift Z: Provést znovu
Ctrl H: Historie
```

## Vraťte se o několik kroků v historii

1. Otevřete **Nástroje** a zvolte **Historie**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>H</kbd>.
2. V seznamu vyberte krok. Nejnovější je nahoře.
3. Stiskněte **Vrátit zpět až sem**.

![Historie: každý krok s časem, co udělal a kolika souborů se týkal.](../img/cs/history.png)

Vrátí se vybraný krok i všechny kroky nad ním, od nejnovějšího. Je-li to víc než jeden krok, aplikace se nejdřív zeptá a řekne, zda se změní nějaké soubory na disku; oznámení pak uvede, kolik kroků se vrátilo. Vrácené kroky zůstanou nahoře šedě a **Znovu** provede ten nejstarší z nich. Nabídka každého kroku má také **Zobrazit v protokolu souborů**, kde je přesně to, co krok udělal s vašimi soubory.

## Co je jeden krok

Jedna věc, kterou uděláte, je jeden krok, ať se týká kolika souborů chce: označení 200 obrázků štítkem, potvrzení štítku u všech zaškrtnutých souborů v kontrole nebo přesun celé složky souborů. Import ze složky je také jeden krok, a když ho v půlce zastavíte, to, co se stihlo zkopírovat, zůstane jako jeden krok.

Kroky se vracejí v pořadí. Když na starším kroku závisí novější, aplikace řekne **Nejprve vraťte zpět novější kroky**.

## Co vrátit zpět nelze

O změně, kterou nelze vrátit zpět, vám aplikace řekne předem a historie ji označí:

- Odebrání chybějících souborů z knihovny se nejdřív zeptá a upozorní, že ho nelze vrátit zpět. Soubory na disku zůstanou beze změny.
- Kopie, která nahradila existující soubor, ukazuje **Nelze vrátit zpět: soubor byl nahrazen**.
- Vrácení kopie přesune kopii do koše, takže v **Nastavení** musí být zapnuté **Povolit odstraňování souborů**.

Pokud se od kroku něco změnilo, aplikace to nepřepíše. Krok, jehož štítky se změnily, ukáže **Nepodařilo se vrátit zpět: štítky se mezitím změnily**. Soubory, které se na disku změnily, zůstanou, jak jsou, a historie je vypíše i s důvodem, například **Mezitím změněno**.

> **Note**
> Další cestou zpět je kopie celé knihovny: vrátí vás k dřívějšímu dni, ne k dřívějšímu kroku. Viz [Kopie knihovny](library-copies.md).

## Related

- [Protokol souborů](file-log.md)
- [Odstraňování a koš](deleting.md)
- [Kopie knihovny](library-copies.md)
