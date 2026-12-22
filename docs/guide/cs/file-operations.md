---
id: guide.file-operations
title: Kopírování, přesouvání a přejmenování
chapter: Procházení
lead: Kopírujte a přesouvejte soubory a složky klávesami nebo přetažením a rozhodněte, co se stane, když už tam soubor stejného názvu je. Přejmenujte soubor, posbírejte soubory z podsložek a přeneste soubory z Průzkumníka.
version: 0.1.0
minutes: 5
screens: [boards 15, 23, 55, 104, 169, 257]
translatedFrom: 8d348ab6c12a900ce933e0d816893dcd6376c60bf590831a5a9f689d1d0c3844
---

# Kopírování, přesouvání a přejmenování

Aplikace kopíruje, přesouvá a přejmenovává soubory stejně jako Průzkumník a soubory v knihovně si při přesunu ponechají své štítky i odpovědi. Každá změna se zapíše do protokolu souborů a každou lze vrátit jedním krokem zpět.

## Kopírujte a přesouvejte

1. Vyberte soubory a složky.
2. Stiskněte <kbd>Ctrl</kbd>+<kbd>C</kbd>, chcete-li je kopírovat, nebo <kbd>Ctrl</kbd>+<kbd>X</kbd>, chcete-li je přesunout. Vyjmuté položky zůstanou ztlumené, dokud je nevložíte. Vyjmutí zrušíte klávesou <kbd>Esc</kbd>.
3. Otevřete cílovou složku a stiskněte <kbd>Ctrl</kbd>+<kbd>V</kbd>. Chcete-li vložit do složky, aniž byste ji otevírali, klikněte na ni pravým tlačítkem a zvolte **Vložit do této složky**.

Nebo na liště dole stiskněte **Kopírovat do…** či **Přesunout do…** a vyberte složku.

Výběr můžete také přetáhnout na složku mezi soubory nebo v postranním panelu. Přetažení soubory přesouvá; chcete-li je kopírovat, podržte <kbd>Ctrl</kbd>. Popisek u ukazatele vám řekne, co se stane a kam.

Během kopírování nebo přesouvání ukazuje okno, jak daleko práce je. **Zastavit** ji zastaví a ponechá, co už je zkopírováno nebo přesunuto. **Skrýt** okno schová do malého ukazatele nahoře vedle **Nástroje** a tlačítko **Zobrazit** na něm okno vrátí. Pokud některé soubory zkopírovat nebo přesunout nešlo, aplikace je vypíše i s důvodem a nabídne **Zobrazit je**, **Zkusit tyto znovu** nebo **Kopírovat seznam**.

> **Note**
> Vyjmout, kopírovat a vložit používají schránku Windows stejně jako Průzkumník. Co tady zkopírujete nebo vyjmete, vložíte v Průzkumníkovi, a co zkopírujete nebo vyjmete v Průzkumníkovi, vložíte tady klávesami <kbd>Ctrl</kbd>+<kbd>V</kbd>. Oznámení řekne, kolik položek se zkopírovalo. Když ve schránce žádné soubory nejsou, <kbd>Ctrl</kbd>+<kbd>V</kbd> hledá podle obrázku ve schránce, nebo oznámí, že není co vložit. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> zkopíruje cesty vybraných položek jako text.

## Rozhodněte, když už tam soubor stejného názvu je

Když už ve složce soubor stejného názvu je, aplikace se zeptá a ukáže velikost a datum obou:

- **Přeskočit** nechá soubor ve složce beze změny a nový nezkopíruje.
- **Ponechat oba** dá přicházejícímu souboru nový název, který vám otázka ukáže.
- **Nahradit** přesune soubor ve složce do koše Windows a na jeho místo dá nový. Tuto volbu máte jen tehdy, když je v nastavení povoleno mazání.

Když je kolizí víc, je zaškrtnuté **Totéž provést u 4 dalších kolizí**, takže jedna odpověď platí pro všechny. Když ho odškrtnete, odpovíte u každé zvlášť. <kbd>Esc</kbd> přeskočí jen tento soubor a **Zastavit kopírování** nebo **Zastavit přesouvání** zastaví zbytek.

## Přejmenujte soubor nebo složku

1. Vyberte ho a stiskněte <kbd>F2</kbd>, nebo na něj klikněte pravým tlačítkem a zvolte **Přejmenovat**.
2. Napište nový název a stiskněte <kbd>Enter</kbd>. <kbd>Esc</kbd> přejmenování zruší.

Název se kontroluje už při psaní. Pokud ve složce už je, nebo obsahuje znak, který Windows nedovolí, uvidíte pod polem upozornění. Když změníte příponu, třeba z `.png` na `.jpg`, aplikace se nejdřív zeptá, protože se tím soubor nepřevede. Zvolte **Změnit**, nebo ponechte starou příponu. Přejmenovat lze vždy jen jeden soubor nebo složku.

Novou složku vytvoříte tak, že stisknete <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>N</kbd>, napíšete její název a stisknete <kbd>Enter</kbd>.

## Soubory, které patří k sobě

Video a jeho titulky jsou jedna dlaždice, stejně jako obrázek a jeho soubory metadat, například `sea.jpg.xmp` nebo `sea.jpg.json`, který vedle `sea.jpg` uložil program pro stahování. Číslo na dlaždici říká, kolik souborů skupina obsahuje. Když přesunete, zkopírujete, přejmenujete nebo smažete soubor, který vidíte, jdou ostatní s ním a jedno Vrátit zpět je všechny vrátí.

- Soubory uvidíte po stisknutí čísla. **Zobrazit v Průzkumníkovi** je ukáže na disku a **Zrušit skupinu** dá každému zase vlastní dlaždici.
- Chcete-li soubory seskupit sami, vyberte je v jedné složce knihovny, klikněte pravým tlačítkem a zvolte **Seskupit jako jeden soubor**. Potom vyberte soubor, který se má zobrazovat.
- Soubor, který má název zobrazeného souboru, například `film.en.srt` vedle `film.mp4`, dostane při přejmenování nový název. Ostatní si nechají svůj.
- Soubory metadat obrázku nebo videa, například `sea.jpg.xmp` a `sea.jpg.json`, jdou s ním, i když nejsou ve skupině, a dostanou jeho nový název: `wave.jpg.json`. Otázka před smazáním je započítá.

Co se seskupuje podle názvu, zvolíte v **Nastavení** v části **Soubory**. Rawy z fotoaparátu s jejich JPEG jsou zpočátku vypnuté. Chcete-li vidět každý soubor zvlášť, vypněte **Skupiny jako jedna dlaždice** v nabídce **Možnosti zobrazení** na panelu nástrojů.

## Zkopírujte soubory z podsložek

Když jsou obrázky složky rozházené po mnoha podsložkách, můžete jejich kopie posbírat přímo do ní.

1. Klikněte na složku pravým tlačítkem a zvolte **Zkopírovat sem soubory z podsložek…**.
2. Počkejte, než aplikace podsložky projde. Zatím se nic nekopíruje.
3. Přečtěte si, co našla: **Nalezeno**, **Přeskočeno** (soubory se stejným obsahem, které už ve složce jsou) a **Obsazené názvy**.
4. Zvolte, co se stane, **Když je název obsazený**: **Zeptat se**, **Ponechat oba** nebo **Přeskočit**.
5. Stiskněte **Zkopírovat 12 souborů**.

Podsložky a jejich soubory zůstanou beze změny. Vyloučené podsložky se vynechají.

## Přeneste soubory z Průzkumníka

Přetáhněte soubory nebo složky z Průzkumníka na otevřenou složku, na složku mezi soubory nebo v postranním panelu, nebo na kartu. Soubory z Průzkumníka se kopírují; chcete-li je přesunout, podržte <kbd>Shift</kbd>. Můžete je také zkopírovat v Průzkumníkovi a ve složce stisknout <kbd>Ctrl</kbd>+<kbd>V</kbd>. Soubory vyjmuté v Průzkumníkovi se přesunou.

- Když přetáhnete složku zvenčí knihovny na složku knihovny, otevře se import se štítky. Nejdřív zvolíte štítky a potom se její soubory zkopírují.
- Obrázek přetažený z webového prohlížeče se uloží do složky jako nový soubor. Pokud tam už soubor stejného názvu je, aplikace se nejdřív zeptá.

Soubory z aplikace do Průzkumníka nebo jiného programu přetáhnout nejde. Chcete-li soubor použít jinde, zkopírujte ho klávesami <kbd>Ctrl</kbd>+<kbd>C</kbd> a vložte ho tam, nebo ho ukažte v Průzkumníkovi klávesami <kbd>Ctrl</kbd>+<kbd>E</kbd>.

## Related

- [Import složky se štítky](import-folder.md)
- [Vrátit zpět a znovu](undo.md)
- [Protokol souborů](file-log.md)
