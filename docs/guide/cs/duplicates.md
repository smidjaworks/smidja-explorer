---
id: guide.duplicates
title: Úklid duplikátů
chapter: Třídění
lead: Aplikace najde ve složkách knihovny soubory, které jsou kopiemi jeden druhého. Vy vyberete, kterou kopii ponecháte. Ostatní se přesunou do koše a jejich štítky a poznámky přejdou na tu, kterou ponecháte.
version: 0.1.0
minutes: 5
screens: [boards 12, 50, 51, 107]
translatedFrom: f9d2b4ccad6b17675fcad6a5b815f0d5273eace41bfc18fa92e4be7c4281fe60
---

# Úklid duplikátů

Stejný obrázek se často ocitne ve dvou nebo třech složkách, protože jste ho uložili dvakrát, stáhli znovu nebo zmenšili pro příspěvek. Jakmile práce na pozadí soubor přečte, aplikace ho porovná se všemi ostatními soubory ve složkách knihovny a kopie každého obrázku seskupí. Žádný model k tomu není potřeba. Dokud to neřeknete, nic se nepřesune.

## Najděte kopie

1. V postranním panelu pod **K roztřídění** stiskněte **Duplikáty**, nebo otevřete **Nástroje** a zvolte **Duplikáty**. Můžete také stisknout <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>U</kbd>.
2. V seznamu vlevo vyberte skupinu.

Seznam má dvě části. **Stejný soubor** obsahuje kopie, které jsou shodné bajt po bajtu. **Stejný obrázek** obsahuje kopie, které vypadají stejně, ale jsou to různé soubory, třeba s jinou velikostí, formátem nebo kompresí. Nad seznamem přepínač **Které duplikáty** ukáže jednu z částí nebo obě, pole **Najít název souboru** najde skupinu podle názvu kterékoli její kopie a **Složka** ponechá jen skupiny jedné složky knihovny. **Hledat znovu** soubory porovná znovu.

> **Note**
> Soubory se porovnávají až poté, co je přečte práce na pozadí, takže další skupiny se mohou objevit později. Skupina, na kterou jste už odpověděli, se znovu neukáže.

## Ponechte navrženou kopii

Každá kopie je karta s obrázkem, složkou, velikostí, údajem, jak dlouho je na tomto disku, a se štítky, poznámkou a zdrojem. Jedna kopie je označená k ponechání a pod obrázkem má důvod, například **Ponechaná kopie · navrženo: největší soubor**. Aplikace navrhne nejdřív největší soubor, potom ten se štítky nebo poznámkou a nakonec ten, který je na tomto disku nejdéle.

![Duplikáty: skupiny vlevo a kopie zvolené skupiny, jedna z nich označená k ponechání.](../img/cs/duplicates-group.png)

1. Prohlédněte si kopie. Dvojklikem nebo klávesou <kbd>Enter</kbd> kopii otevřete v prohlížeči.
2. Pod kartami zkontrolujte, co ponechaná kopie získá od ostatních: štítky, které jí chybí, jejich poznámky a zdroje.
3. Stiskněte **Přesunout zbývající 2 kopie do koše** a potvrďte tlačítkem **Přesunout 2 kopie**.

Přesunuté kopie zůstanou ve skupině označené **V koši**, dokud nevyberete jinou skupinu.

Když je zobrazeno **Stejný soubor**, udělá **Ponechat navrženou kopii ve všech 12 skupinách stejných souborů…** totéž pro všechny skupiny stejných souborů najednou, po jediné otázce se součty. Oznámení pak řekne, kolik kopií se přesunulo a z kolika skupin. Řekne také, kolik jich zůstalo na místě, protože je koš odmítl, na disku se změnily, nebo kopie, která měla zůstat, chyběla či se změnila. **Vrátit zpět** v oznámení je všechny vrátí.

## Vyberte jinou kopii, nebo odpovídejte po jedné

Chcete-li ponechat jinou kopii, stiskněte na její kartě **Ponechat raději tuto**. Pak je označená **Ponechaná kopie · vaše volba** a štítky ostatních přejdou na ni.

Každá karta má také vlastní odpovědi:

- **Neodstraňovat** nechá kopii na jejím místě vedle té ponechané.
- **Do koše** přesune jen tuto kopii, ale nejdřív se zeptá.
- **Není duplikát** ve skupině stejného obrázku kopii ze skupiny vyjme, protože jde přece jen o jiný obrázek.

Chcete-li odpovědět za několik kopií najednou, vyberte je jako ve složce: kliknutím vyberete jednu, <kbd>Ctrl</kbd>+kliknutím jednu přidáte a <kbd>Shift</kbd>+kliknutím vyberete celou řadu. Jakmile jsou vybrané dvě, objeví se lišta s tlačítky **Neodstraňovat vybrané (2)**, **Ponechat jen vybrané (2)**, **Přesunout vybrané do koše (2)** a **Nejsou duplikáty**. **Ponechat jen vybrané (2)** ponechá vybrané kopie a ostatní přesune.

```keys
Šipky: Zvolit kopii
Shift Šipky: Vybrat rozsah
Mezerník: Vybrat nebo zrušit výběr
D: Neodstraňovat vybrané kopie
Delete: Přesunout vybrané kopie do koše
N: Nejsou duplikáty
M: Přesunout ostatní do koše
Shift D: Ponechat vše
J K: Další nebo předchozí skupina
Enter: Otevřít soubor
```

## Ponechte všechny

Když má každá kopie dobrý důvod zůstat, kde je, stiskněte **Ponechat vše** nebo <kbd>Shift</kbd>+<kbd>D</kbd>. Nic se nepřesune a skupina zmizí ze seznamu.

> **Caution: odpovědi si aplikace pamatuje**
> Po **Ponechat vše**, **Neodstraňovat** nebo **Není duplikát** se tyto kopie už znovu nenabídnou. Každá odpověď je jeden krok zpět, takže ji <kbd>Ctrl</kbd>+<kbd>Z</kbd> vrátí.

## Co se přesune do koše

Kopie se přesouvají vždy jen do koše Windows, jedna po druhé. Nikdy se nemažou natrvalo. Než kopie odejde, její štítky, poznámka a zdroje přejdou na kopii, kterou ponecháváte. Pokud mají obě stejný štítek, platí silnější stav. Přejde i její místo v sekvenci a vaše odpovědi o ní.

- <kbd>Ctrl</kbd>+<kbd>Z</kbd> nebo **Vrátit zpět** v oznámení vrátí kopie tam, kde byly, i se štítky a poznámkami.
- Když kopii obnovíte z koše sami, vrátí se bez nich, protože zůstanou na ponechané kopii.
- Kopie, která se od vytvoření seznamu na disku změnila nebo kterou Windows nemohl přesunout, zůstane na svém místě. Když kopie, kterou ponecháváte, na disku chybí nebo se změnila, nepřesune se nic. Po přesunu tabulka ukáže, co se stalo s každou kopií.

Přesouvání souborů do koše je vypnuté, dokud ho nepovolíte. Dokud je vypnuté, upozorní na to pruh nahoře a **Otevřít Nastavení** vás přenese do **Nastavení** › **Soubory**, kde ho zapne **Povolit odstraňování souborů**. **Neodstraňovat**, **Ponechat vše** a **Není duplikát** fungují tak i tak.

## Related

- [Skupiny podobných obrázků](look-alikes.md): různé obrázky, které vypadají podobně. Ty se nikdy nemažou.
- [Odstraňování a koš](deleting.md)
- [Vrátit zpět a znovu](undo.md)
