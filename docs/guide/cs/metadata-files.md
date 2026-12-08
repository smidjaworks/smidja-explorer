---
id: guide.metadata-files
title: Soubory metadat vedle obrázků
chapter: Import a export
lead: Zapište štítky, zdroj, popis a sekvenci obrázku do malého souboru vedle něj, aby je mohly číst jiné programy i vaše vlastní skripty. Samotný obrázek se nikdy nemění.
version: 0.1.0
minutes: 3
screens: [board 118]
translatedFrom: 62b515223daf1731fd5bff4bd99335bed05482e89ff9f01a3d2d150647ee9883
---

# Soubory metadat vedle obrázků

Vaše štítky jsou uložené v datové složce aplikace. Když je má vidět i jiný program, třeba digiKam nebo darktable, nebo váš skript, zapíše je aplikace do souborů vedle obrázků. Do samotného obrázku nikdy nezapisuje.

## Zapište soubory metadat

1. Vyberte obrázky, klikněte na jeden z nich pravým tlačítkem a zvolte **Zapsat soubory metadat…**. Pro celou složku klikněte pravým tlačítkem na ni ve stromu složek; pro sekvenci použijte stejné tlačítko v části **Sekvence** v prohlížeči.
2. V části **Soubory** zaškrtněte, které druhy souborů se mají zapsat.
3. V části **Co v nich bude** zaškrtněte, co do nich patří: **Potvrzené štítky s jejich druhy**, **Odkud obrázek pochází**, **Váš popis**, **Poznámka**, **Sekvence a krok**.
4. Stiskněte tlačítko s počtem, například **Zapsat 24 souborů**.

U složky zaškrtněte **Včetně podsložek**, chcete-li i je. Dialog ukazuje, kolik souborů je **K zápisu**, kolik jich **Už existuje** a kolik **Nelze zapsat**, třeba ve složce jen pro čtení. Během zápisu můžete pracovat dál; **Zastavit** ponechá soubory zapsané do té chvíle.

## Co čtou jiné programy

- **Soubor ke každému obrázku, pro tuto aplikaci a skripty (picture.png.reflib.json)**: obyčejný JSON se vším, co jste zaškrtli.
- **Soubor XMP ke každému obrázku, pro digiKam, darktable a exiftool (picture.png.xmp)**: štítky se zapíšou jako klíčová slova, jejich druhy jako hierarchie a popis jako popis obrázku.
- Soubor pro každou sekvenci, `name.sequence.reflib.json`: její kroky v pořadí a s rolemi. Nabízí se, když jsou obrázky kroky potvrzené sekvence.

Obrázek, který už má soubor XMP od jiného programu, si zachová vše jeho, když zaškrtnete **Doplnit do souborů XMP jiných programů, vše jejich zůstane**. Jejich soubor se přesune do koše a jeho místo zaujme sloučený, takže to vyžaduje povolené mazání v **Nastavení**.

## Zapsat znovu a vrátit zpět

V části **Soubor s tímto názvem už existuje** nechá **Přeskočit** všechny soubory být. **Zapsat znovu** nahradí jen soubor, který zapsala tato aplikace a nikdo ho od té doby nezměnil; soubor jiného programu nebo soubor, který jste upravili, se vždy přeskočí.

Celý zápis je jeden krok zpět. Když ho vrátíte, nové soubory se přesunou do koše, takže i to vyžaduje povolené mazání; soubor aplikace, který se zapsal znovu, dostane zpět svůj dřívější obsah. Každý zapsaný soubor je také v protokolu souborů: otevře ho **Zobrazit v protokolu souborů** v oznámení.

> **Note**
> Soubory zůstávají vedle obrázků. Kdo od vás složku dostane, dostane s ní i vaše štítky, zdroje a poznámky.

## Related

- [Hledání sekvencí](finding-sequences.md)
- [Export a import](export.md)
- [Protokol souborů](file-log.md)
