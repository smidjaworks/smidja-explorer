---
id: guide.duplicates
title: Úklid duplikátů
chapter: Třídění
lead: Aplikace najde ve složkách knihovny soubory, které jsou kopiemi jeden druhého. Vy vyberete kopii, která zůstane; ostatní se přesunou do koše a jejich štítky a poznámky přejdou na ponechanou kopii.
version: 0.1.0
minutes: 5
screens: [boards 12, 50, 51, 107]
translatedFrom: 97dd422b767480e368baa41c2665f58f750e6f378452d78ea771a44309295b98
---

# Úklid duplikátů

Stejný obrázek se často ocitne ve dvou nebo třech složkách: uložený dvakrát, stažený znovu nebo zmenšený pro příspěvek. Aplikace porovná každý soubor ve složkách knihovny, jakmile ho přečte práce na pozadí, a kopie jednoho obrázku dá dohromady. Žádný model k tomu není potřeba. Dokud to neřeknete, nic se nikam nepřesune.

## Najděte kopie

1. V postranním panelu pod **K roztřídění** stiskněte **Duplikáty**, nebo otevřete **Nástroje** a zvolte **Duplikáty**. Otevře je i <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>U</kbd>.
2. V seznamu vlevo vyberte skupinu.

Seznam má dvě části. **Stejný soubor** obsahuje kopie, které jsou shodné bajt po bajtu. **Stejný obrázek** obsahuje kopie, které vypadají stejně, ale jako soubory se liší: jinou velikostí, formátem nebo kompresí. Nad seznamem přepínač **Které duplikáty** ukáže jednu z částí nebo obě, pole **Najít název souboru** najde skupinu podle názvu kterékoli její kopie a **Složka** ponechá jen skupiny jedné složky knihovny. **Hledat znovu** soubory porovná znovu.

> **Note**
> Soubory se porovnávají, až je přečte práce na pozadí, takže další skupiny se mohou objevit později. Skupina, na kterou jste odpověděli, se znovu neukáže.

## Ponechte navrženou kopii

Každá kopie je karta s obrázkem, složkou, velikostí, údajem, odkdy je na tomto disku, a se štítky, poznámkou a zdrojem. Jedna kopie je označená k ponechání a pod obrázkem má důvod, například **Ponechaná kopie · navrženo: největší soubor**. Aplikace navrhne největší soubor; potom ten se štítky nebo poznámkou; potom ten, který je na disku nejdéle.

![Duplikáty: skupiny vlevo a kopie zvolené skupiny, jedna z nich označená k ponechání.](../img/cs/duplicates-group.png)

1. Prohlédněte si kopie. Dvojklik nebo <kbd>Enter</kbd> kopii otevře v prohlížeči.
2. Pod kartami zkontrolujte, co ponechaná kopie získá od ostatních: štítky, které jí chybí, jejich poznámky a zdroje.
3. Stiskněte **Přesunout zbývající 2 kopie do koše** a potvrďte tlačítkem **Přesunout 2 kopie**.

Přesunuté kopie zůstanou ve skupině jako **V koši**, dokud nevyberete jinou skupinu.

Když je zobrazeno **Stejný soubor**, udělá **Ponechat navrženou kopii ve všech 12 skupinách stejných souborů…** totéž pro všechny skupiny stejných souborů najednou, po jedné otázce se součty. Oznámení řekne, kolik kopií se přesunulo a z kolika skupin a kolik jich zůstalo na místě, protože je koš odmítl nebo se na disku změnily. **Vrátit zpět** v něm je všechny vrátí.

## Vyberte jinou kopii, nebo odpovídejte po jedné

Chcete-li ponechat jinou kopii, stiskněte na její kartě **Ponechat raději tuto**. Pak je označená **Ponechaná kopie · vaše volba** a štítky ostatních přejdou na ni.

Každá karta má také vlastní odpovědi:

- **Neodstraňovat** ponechá kopii na jejím místě vedle té ponechané.
- **Do koše** přesune jen tuto kopii, po dotazu.
- **Není duplikát** ve skupině stejného obrázku kopii ze skupiny vyjme: jde přece jen o jiný obrázek.

Chcete-li odpovědět na několik kopií najednou, vyberte je jako ve složce: kliknutí vybere jednu, <kbd>Ctrl</kbd> a kliknutí jednu přidá, <kbd>Shift</kbd> a kliknutí celou řadu. Od dvou vybraných se objeví lišta s tlačítky **Neodstraňovat vybrané (2)**, **Ponechat jen vybrané (2)**, **Přesunout vybrané do koše (2)** a **Nejsou duplikáty**. **Ponechat jen vybrané (2)** ponechá vybrané kopie a ostatní přesune.

```keys
Šipky: Zvolit kopii
Shift Šipky: Vybrat rozsah
Mezerník: Vybrat nebo zrušit výběr
D: Neodstraňovat vybrané
Delete: Přesunout vybrané do koše
N: Nejsou duplikáty
M: Přesunout ostatní do koše
Shift D: Ponechat vše
J K: Další nebo předchozí skupina
Enter: Otevřít soubor
```

## Ponechte všechny

Když má každá kopie důvod zůstat, kde je, stiskněte **Ponechat vše**, nebo <kbd>Shift</kbd>+<kbd>D</kbd>. Nic se nepřesune a skupina zmizí ze seznamu.

> **Caution: odpovědi si aplikace pamatuje**
> Po **Ponechat vše**, **Neodstraňovat** nebo **Není duplikát** se tyto kopie už znovu nenabídnou. Každá odpověď je jeden krok zpět, takže ji <kbd>Ctrl</kbd>+<kbd>Z</kbd> vrátí.

## Co se přesune do koše

Kopie se přesouvají jen do koše Windows, jedna po druhé, nikdy se nemažou natrvalo. Než kterákoli kopie odejde, její štítky, poznámka a zdroje přejdou na ponechanou kopii; štítek, který je na obou, si ponechá silnější stav.

- <kbd>Ctrl</kbd>+<kbd>Z</kbd> nebo **Vrátit zpět** v oznámení vrátí kopie tam, kde byly, i se štítky a poznámkami.
- Kopie, kterou obnovíte z koše ručně, se vrátí bez nich: zůstanou na ponechané kopii.
- Kopie, která se od vytvoření seznamu na disku změnila nebo kterou Windows nemohl přesunout, zůstane na svém místě. Tabulka po přesunu řekne, co se stalo s každou kopií.

Přesouvání souborů do koše je vypnuté, dokud ho nepovolíte. Dokud je vypnuté, říká to pruh nahoře a **Otevřít Nastavení** vás přenese do **Nastavení** › **Soubory**, kde ho zapne **Povolit odstraňování souborů**. **Neodstraňovat**, **Ponechat vše** a **Není duplikát** fungují tak i tak.

## Related

- [Skupiny podobných obrázků](look-alikes.md): různé obrázky, které vypadají podobně a nikdy se nemažou.
- [Odstraňování a koš](deleting.md)
- [Vrátit zpět a znovu](undo.md)
