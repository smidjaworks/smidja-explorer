---
id: guide.import-folder
title: Import složky se štítky
chapter: Import a export
lead: Zkopírujte složku s obrázky do složky knihovny, se štítky, které zvolíte pro všechny soubory, a se štítky vytvořenými z názvů podsložek. Složka, ze které importujete, zůstane, jak je.
version: 0.1.0
minutes: 4
screens: [boards 63, 90, 116]
translatedFrom: 7319abd6f72f27abbf05bacac504f5ad98643f01f127c84d1ee738c4e4bea371
---

# Import složky se štítky

Složka ze starého disku nebo z jiného programu bývá už roztříděná: `Characters\Mira\…`, `Poses\Sitting\…`. Import ji zkopíruje do knihovny a názvy složek promění ve štítky, takže si roztřídění vezmete s sebou. Ve složce, ze které importujete, se nic nezmění.

## Spusťte import

1. Otevřete složku knihovny, kam mají obrázky přijít.
2. Vyberte v **Další akce** na panelu nástrojů **Importovat složku…**, nebo <kbd>Ctrl</kbd>+<kbd>I</kbd>. Totéž nabízí i nabídka složky po kliknutí pravým tlačítkem: **Importovat sem složku se štítky…**.
3. V poli **Odkud** vyberte složku, kterou chcete importovat. **Kam** je složka, ze které jste začali; můžete zvolit jinou.
4. Do pole **Štítky pro každý soubor** přidejte štítky, které mají mít všechny soubory. Druh před dvojtečkou určuje druh štítku, například `artist:mori_k`.
5. Stiskněte **Projít složku**.

Složku můžete také přetáhnout z Průzkumníka na složku knihovny a zvolit import, nebo začít v **Nastavení** › **Data a náhledy** tlačítkem **Importovat složku se štítky…**.

## Štítky z názvů podsložek

Ve stejném dialogu zaškrtněte **Označit každý soubor také štítky s názvy jeho podsložek**. Každá úroveň podsložek dostane řádek, **Úroveň 1**, **Úroveň 2** a tak dál, s volbou **Druh**, třeba postava nebo série. Úroveň, jejíž názvy za štítek nestojí, například `2023` nebo `misc`, nechte jako **Není štítek**.

Po projití uvede dialog v části **Štítky z názvů podsložek** každý název a ve sloupci **Stane se** to, čím se stane: štítkem, který knihovna už má, novým štítkem, nebo štítkem nalezeným podle jiného názvu. Název, který už patří štítku jiného druhu, potřebuje vaši odpověď: v jeho nabídce použijte ten štítek, vytvořte nový, zvolte **Jiný štítek…**, nebo ho nastavte jako **Není štítek**.

## Co se zkopíruje a co se přeskočí

Při projití se nejdřív přečte každý soubor, aby se našly ty, které už knihovna má. Zatím se nic nekopíruje; **Zastavit** po sobě nic nezanechá.

Soubor se stejným obsahem jako soubor, který už v knihovně je, se přeskočí: první dialog u nich má nastaveno **Přeskočit je**. Zvolte tam **Zeptat se**, chcete-li seznam vidět dřív, než se cokoli zkopíruje, a pak se rozhodněte mezi **Přeskočit je** a **Importovat je také**. Kopie importovaná navíc se objeví na kartě **Duplikáty**.

Poslední dialog vše shrne: kolik souborů se našlo, přeskočí a zkopíruje, štítky a volné místo. Import spustíte tlačítkem, například **Importovat 120 souborů**. Každý soubor dostane své štítky hned, jak dorazí, a jak daleko import je, říká ukazatel práce ve stavovém řádku. Můžete mezitím pracovat dál.

> **Note**
> Soubory se kopírují, nikdy nepřesouvají. Podsložky jdou s nimi, takže `Characters\Mira` vznikne uvnitř složky, do které importujete.

## Prohlédněte si výsledek znovu

Po skončení importu uvidíte obrázky složky, kterou vytvořil, zkopírované a přeskočené soubory a štítky. **Zobrazit je** vypíše přeskočené soubory a **Přidat štítky i k těmto** jim štítky přesto přidá.

Výsledek si můžete prohlédnout i později: stiskněte <kbd>Ctrl</kbd>+<kbd>H</kbd>, otevře se **Historie**, vyberte import a stiskněte **Zobrazit výsledek**. Celý import je jeden krok zpět: když ho vrátíte, kopie se přesunou do koše a štítky z nich zmizí. Složka, ze které jste importovali, se nikdy nezměnila.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Ruční přidávání štítků](tags-by-hand.md)
- [Vrátit zpět a znovu](undo.md)
