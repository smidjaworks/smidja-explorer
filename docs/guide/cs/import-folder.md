---
id: guide.import-folder
title: Import složky se štítky
chapter: Import a export
lead: Zkopírujte složku s obrázky do složky knihovny a označte každý soubor štítky, které zvolíte, i štítky vytvořenými z názvů podsložek. Složka, ze které importujete, zůstane, jak je.
version: 0.1.0
minutes: 4
screens: [boards 63, 90, 116]
translatedFrom: 84d50b688e2d34f526b1a96093576f5681a515945c4f091b8a9ad9315c3616b4
---

# Import složky se štítky

Složka ze starého disku nebo z jiného programu bývá už roztříděná, například `Characters\Mira\…` nebo `Poses\Sitting\…`. Import ji zkopíruje do knihovny a názvy složek promění ve štítky, takže o roztřídění nepřijdete. Ve složce, ze které importujete, se nic nezmění.

## Spusťte import

1. Otevřete složku knihovny, do které mají obrázky přijít.
2. V nabídce **Další akce** na panelu nástrojů zvolte **Importovat složku…**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>I</kbd>. Když na složku kliknete pravým tlačítkem, najdete tam také **Importovat sem složku se štítky…**.
3. V poli **Odkud** vyberte složku, kterou chcete importovat. **Kam** je složka, ze které jste začali, ale můžete zvolit jinou.
4. Do pole **Štítky pro každý soubor** přidejte štítky, které mají mít všechny soubory. Chcete-li štítku dát druh, napište druh před dvojtečku, například `artist:mori_k`.
5. Stiskněte **Projít složku**.

Složku můžete také přetáhnout z Průzkumníka na složku knihovny a zvolit import, nebo začít v **Nastavení** › **Data a náhledy** tlačítkem **Importovat složku se štítky…**.

## Štítky z názvů podsložek

Ve stejném dialogu zaškrtněte **Označit každý soubor také štítky s názvy jeho podsložek**. Každá úroveň podsložek dostane vlastní řádek, **Úroveň 1**, **Úroveň 2** a tak dál, kde nastavíte **Druh**, třeba postava nebo série. Pokud názvy na některé úrovni za štítek nestojí, například `2023` nebo `misc`, nastavte ji jako **Není štítek**.

Jakmile aplikace složku projde, uvede dialog v části **Štítky z názvů podsložek** každý název a ve sloupci **Stane se** ukáže, čím se stane: štítkem, který knihovna už má, novým štítkem, nebo štítkem nalezeným pod jiným názvem. Pokud název už patří štítku jiného druhu, musíte se rozhodnout. V jeho nabídce použijte ten štítek, vytvořte nový, zvolte **Jiný štítek…**, nebo ho nastavte jako **Není štítek**.

## Co se zkopíruje a co se přeskočí

Aplikace nejdřív přečte každý soubor, aby našla ty, které už knihovna má. V tu chvíli se ještě nic nekopíruje, takže když stisknete **Zastavit**, nic po sobě nezanechá.

Soubor se stejným obsahem jako soubor, který už v knihovně je, se přeskočí, protože první dialog má nastaveno **Přeskočit je**. Chcete-li seznam vidět dřív, než se cokoli zkopíruje, zvolte tam **Zeptat se** a pak vyberte **Přeskočit je** nebo **Importovat je také**. Kopie, které přesto naimportujete, se objeví na kartě **Duplikáty**.

Poslední dialog vše shrne: kolik souborů se našlo, kolik se přeskočí a zkopíruje, štítky a volné místo. Import spustíte tlačítkem, například **Importovat 120 souborů**. Každý soubor dostane své štítky hned, jak dorazí, a ukazatel ve stavovém řádku ukazuje, jak daleko import je. Mezitím můžete pracovat dál.

> **Note**
> Soubory se kopírují, nikdy nepřesouvají. Podsložky se zkopírují s nimi, takže `Characters\Mira` vznikne uvnitř složky, do které importujete.

## Prohlédněte si výsledek znovu

Po skončení importu uvidíte obrázky ve složce, kterou vytvořil, zkopírované a přeskočené soubory a štítky. **Zobrazit je** vypíše přeskočené soubory a **Přidat štítky i k těmto** jim štítky přesto přidá.

Chcete-li výsledek vidět později, stiskněte <kbd>Ctrl</kbd>+<kbd>H</kbd>, čímž otevřete **Historie**, vyberte import a stiskněte **Zobrazit výsledek**. Celý import je jediný krok zpět. Když ho vrátíte, kopie se přesunou do koše a jejich štítky zmizí. Složka, ze které jste importovali, se nikdy nemění.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Ruční přidávání štítků](tags-by-hand.md)
- [Vrátit zpět a znovu](undo.md)
