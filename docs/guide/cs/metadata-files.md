---
id: guide.metadata-files
title: Soubory metadat vedle obrázků
chapter: Import a export
lead: Zapište štítky, zdroj, popis a sekvenci obrázku do malého souboru vedle něj, aby je mohly číst jiné programy i vaše vlastní skripty. Samotný obrázek se nikdy nemění.
version: 0.1.0
minutes: 3
screens: [board 118]
translatedFrom: 80fe5f1d22487ce1fa9ad201de4802575c3814f4acb0d85937b1753d1601b626
---

# Soubory metadat vedle obrázků

Vaše štítky jsou uložené v datové složce aplikace. Když je potřebuje vidět i jiný program, třeba digiKam, darktable nebo váš vlastní skript, aplikace je umí zapsat do souborů vedle obrázků. Do samotného obrázku nikdy nezapisuje.

## Zapište soubory metadat

1. Vyberte obrázky, klikněte na jeden z nich pravým tlačítkem a zvolte **Zapsat soubory metadat…**. Pro celou složku na ni klikněte pravým tlačítkem ve stromu složek. Pro sekvenci použijte stejné tlačítko v části **Sekvence** v prohlížeči.
2. V části **Soubory** zaškrtněte, které druhy souborů chcete.
3. V části **Co v nich bude** zaškrtněte, co do nich zahrnout: **Potvrzené štítky s jejich druhy**, **Odkud obrázek pochází**, **Váš popis**, **Popis od modelu, kde jste žádný nenapsali**, **Poznámka**, **Sekvence a krok**.
4. Stiskněte tlačítko s počtem, například **Zapsat 24 souborů**.

U složky zaškrtněte **Včetně podsložek**, chcete-li zahrnout i je. Dialog ukazuje, kolik souborů je **K zápisu**, kolik jich **Už existuje** a kolik **Nelze zapsat**, třeba proto, že jsou ve složce jen pro čtení. Během zápisu můžete pracovat dál. **Zastavit** ponechá soubory zapsané do té chvíle.

## Co čtou jiné programy

- **Soubor ke každému obrázku, pro tuto aplikaci a skripty (picture.png.reflib.json)**: obyčejný JSON se vším, co jste zaškrtli.
- **Soubor XMP ke každému obrázku, pro digiKam, darktable a exiftool (picture.png.xmp)**: štítky se zapíšou jako klíčová slova, jejich druhy jako hierarchie a popis se stane popisem obrázku.
- Soubor pro každou sekvenci, `name.sequence.reflib.json`, s jejími kroky v pořadí a jejich rolemi. Nabízí se, když jsou obrázky kroky potvrzené sekvence.

Pokud už obrázek má soubor XMP od jiného programu, zaškrtněte **Doplnit do souborů XMP jiných programů, vše jejich zůstane** a celý jeho obsah se zachová. Starý soubor se přesune do koše a jeho místo zaujme sloučený, takže v **Nastavení** musí být povolené mazání.

## Zapsat znovu a vrátit zpět

V části **Soubor s tímto názvem už existuje** nechá **Přeskočit** existující soubory být. **Zapsat znovu** nahradí soubor jen tehdy, když ho zapsala tato aplikace a nikdo ho od té doby nezměnil. Soubor od jiného programu nebo soubor, který jste upravili, se vždy přeskočí.

Celý zápis je jediný krok pro vrácení zpět. Když ho vrátíte, nové soubory se přesunou do koše, takže i to vyžaduje povolené mazání. Soubor, který se zapsal znovu, i soubor XMP jiného programu, který se doplnil, dostane zpět svůj dřívější obsah. Každý zapsaný soubor je také v protokolu souborů: otevře ho **Zobrazit v protokolu souborů** v oznámení.

> **Note**
> Soubory zůstávají vedle obrázků. Kdo od vás složku dostane, dostane s ní i vaše štítky, zdroje a poznámky.

## Related

- [Hledání sekvencí](finding-sequences.md)
- [Export a import](export.md)
- [Protokol souborů](file-log.md)
