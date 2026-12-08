---
id: guide.file-operations
title: Kopírování, přesouvání a přejmenování
chapter: Procházení
lead: Kopírujte a přesouvejte soubory a složky klávesami nebo přetažením a rozhodněte, co se stane, když už tam soubor stejného názvu je. Přejmenujte soubor, posbírejte soubory z podsložek a přeneste soubory z Průzkumníka.
version: 0.1.0
minutes: 5
screens: [boards 15, 23, 55, 104]
translatedFrom: 8bb38327f6f290eb18b9c9cc442f8c75aad960dd7f1097ff73717dd9ecbad4fa
---

# Kopírování, přesouvání a přejmenování

Aplikace kopíruje, přesouvá a přejmenovává soubory jako Průzkumník a soubory v knihovně si přitom ponechají své štítky i odpovědi. Každá změna se zapíše do protokolu souborů a každá je jeden krok zpět.

## Kopírujte a přesouvejte

1. Vyberte soubory a složky.
2. Stiskněte <kbd>Ctrl</kbd>+<kbd>C</kbd>, chcete-li je kopírovat, nebo <kbd>Ctrl</kbd>+<kbd>X</kbd>, chcete-li je přesunout. Vyjmuté položky zůstanou ztlumené, dokud je nevložíte; <kbd>Esc</kbd> vyjmutí zruší.
3. Otevřete cílovou složku a stiskněte <kbd>Ctrl</kbd>+<kbd>V</kbd>. Do složky můžete vložit i bez otevření: klikněte na ni pravým tlačítkem a zvolte **Vložit do této složky**.

Výběr můžete také přetáhnout na složku mezi soubory nebo v postranním panelu. Přetažení přesouvá; s podrženou klávesou <kbd>Ctrl</kbd> kopíruje. Popisek u ukazatele říká, co se stane a kam.

Během kopírování nebo přesouvání ukazuje okno, jak daleko práce je: **Zastavit** ji zastaví a ponechá, co už je zkopírováno nebo přesunuto, **Skrýt** okno schová do ukazatele práce dole a tlačítko **Zobrazit** na něm okno vrátí. Pokud některé soubory zkopírovat ani přesunout nešlo, aplikace je vypíše i s důvodem: **Zobrazit je**, **Zkusit tyto znovu** nebo **Kopírovat seznam**.

> **Note**
> Vyjmout, kopírovat a vložit používá schránku Windows jako Průzkumník: co tady zkopírujete nebo vyjmete, vložíte v Průzkumníkovi, a co zkopírujete nebo vyjmete v Průzkumníkovi, vložíte tady klávesami <kbd>Ctrl</kbd>+<kbd>V</kbd>. Oznámení řekne, kolik položek se zkopírovalo. Když ve schránce žádné soubory nejsou, <kbd>Ctrl</kbd>+<kbd>V</kbd> hledá pomocí obrázku ve schránce, nebo oznámí, že není co vložit. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> zkopíruje cesty vybraných položek jako text.

## Rozhodněte, když už tam soubor stejného názvu je

Když už ve složce soubor stejného názvu je, aplikace se zeptá a ukáže velikost a datum obou:

- **Přeskočit** ponechá soubor ve složce a tento nezkopíruje.
- **Ponechat oba** dá přicházejícímu souboru nový název, který otázka ukazuje.
- **Nahradit** přesune soubor ve složce do koše Windows a na jeho místo dá nový. Nabízí se jen tehdy, když je v nastavení povoleno mazání.

Při více kolizích je zaškrtnuté **Totéž provést u 4 dalších kolizí**, takže jedna odpověď platí pro všechny; když ho odškrtnete, odpovíte u každé zvlášť. <kbd>Esc</kbd> přeskočí jen tento soubor a **Zastavit kopírování** nebo **Zastavit přesouvání** zastaví zbytek.

## Přejmenujte soubor nebo složku

1. Vyberte ho a stiskněte <kbd>F2</kbd>, nebo na něj klikněte pravým tlačítkem a zvolte **Přejmenovat**.
2. Napište nový název a stiskněte <kbd>Enter</kbd>. <kbd>Esc</kbd> přejmenování zruší.

Název se kontroluje už při psaní: název, který ve složce už je, nebo znak, který Windows nedovolí, se ukáže pod polem. Když změníte příponu, třeba `.png` na `.jpg`, aplikace se nejdřív zeptá, protože se tím soubor nepřevede: **Změnit**, nebo ponechat starou příponu. Přejmenovává se vždy jeden soubor nebo složka.

Novou složku vytvoříte klávesami <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>N</kbd>: napište její název a stiskněte <kbd>Enter</kbd>.

## Zkopírujte soubory z podsložek

Když jsou obrázky složky rozházené po mnoha podsložkách, můžete jejich kopie posbírat přímo do ní.

1. Klikněte na složku pravým tlačítkem a zvolte **Zkopírovat sem soubory z podsložek…**.
2. Počkejte, než aplikace podsložky projde. Zatím se nic nekopíruje.
3. Přečtěte si, co našla: **Nalezeno**, **Přeskočeno** (soubory, které už ve složce jsou, se stejným obsahem) a **Obsazené názvy**.
4. Zvolte, co se stane, **Když je název obsazený**: **Zeptat se**, **Ponechat oba** nebo **Přeskočit**.
5. Stiskněte **Zkopírovat 12 souborů**.

Podsložky a jejich soubory zůstanou beze změny. Vyloučené podsložky se vynechají.

## Přeneste soubory z Průzkumníka

Přetáhněte soubory nebo složky z Průzkumníka na otevřenou složku, na složku mezi soubory nebo v postranním panelu, nebo na kartu. Soubory z Průzkumníka se kopírují; s podrženou klávesou <kbd>Shift</kbd> se přesunou. Nebo je zkopírujte v Průzkumníkovi a ve složce stiskněte <kbd>Ctrl</kbd>+<kbd>V</kbd>: soubory vyjmuté v Průzkumníkovi se přesunou.

- Složka mimo knihovnu přetažená na složku knihovny otevře import se štítky: nejdřív zvolíte štítky, pak se její soubory zkopírují.
- Obrázek přetažený z webového prohlížeče se uloží do složky jako nový soubor. Pokud tam už soubor stejného názvu je, aplikace se nejdřív zeptá.

Přetáhnout soubor z aplikace do Průzkumníka nebo jiného programu nejde. Chcete-li soubor použít jinde, zkopírujte ho klávesami <kbd>Ctrl</kbd>+<kbd>C</kbd> a vložte ho tam, nebo ho ukažte v Průzkumníkovi klávesami <kbd>Ctrl</kbd>+<kbd>E</kbd>.

## Related

- [Import složky se štítky](import-folder.md)
- [Vrátit zpět a znovu](undo.md)
- [Protokol souborů](file-log.md)
