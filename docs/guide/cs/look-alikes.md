---
id: guide.look-alikes
title: Skupiny podobných obrázků
chapter: Třídění
lead: Aplikace seskupí obrázky, které jsou různé, ale zobrazují něco podobného, třeba jednu postavu, jednu sadu nebo jeden styl. Skupinu projdete, vyjmete, co do ní nepatří, a zbytek označíte štítky najednou.
version: 0.1.0
minutes: 4
screens: [boards 11, 64]
translatedFrom: 7131efecc0ea2221c705e99786c60858499e307eb695edd29f9fd4f77421a045
---

# Skupiny podobných obrázků

Duplikáty jsou kopie jednoho obrázku. Podobné obrázky jsou různé obrázky, které zobrazují něco podobného: stejnou postavu v několika pózách, fotografie z jedné sady, scénu ze dvou úhlů nebo styl jednoho autora. Model podobnosti obrázků přečte každý obrázek ve složkách knihovny a aplikace seskupí ty, které vyjdou blízko sebe. Nic ve skupině podobných se nikdy nemaže.

## Otevřete skupinu

1. V postranním panelu pod **K roztřídění** stiskněte **Podobné obrázky**, nebo otevřete **Nástroje** a zvolte **Podobné obrázky**.
2. V seznamu vlevo vyberte skupinu. Každý řádek ukazuje, kolik souborů skupina má a jak moc jsou si podobné.

**Pořadí skupin** seřadí seznam podle volby **Největší první** nebo **Nejpodobnější první**. Vpravo jsou soubory skupiny a u každého je vidět, jak moc se podobá souboru, podle kterého je skupina pojmenovaná. **Otevřít na nové kartě** ukáže celou skupinu jako zobrazení složky, kde ji můžete řadit, vybírat a kopírovat jako kdekoli jinde.

> **Note**
> Skupiny podobných potřebují model podobnosti obrázků, který získáte v části **Modely**. Objevují se na pozadí, jakmile aplikace vaše obrázky přečte, a mění se, jak přibývají nové.

## Podívejte se, proč jsou si podobné

Nad soubory vám tři údaje řeknou, jak skupina vznikla. **Vytvořeno modelem** je model. **Jak podobné** je průměrná podobnost k pojmenovanému souboru. **Seskupeno od** říká, jak moc si soubory musí být podobné, aby se dostaly do skupiny. Pod každým obrázkem je slovo, proč tam je:

```props
Pojmenovává skupinu: Soubor nejpodobnější ostatním
Blízko k němu: Každý patří mezi nejbližší shody toho druhého
Přes ostatní: Podobá se jiným souborům skupiny víc než pojmenovanému
Z větší skupiny: Ponecháno, když se příliš velká nebo smíšená skupina rozdělila
```

Celé vysvětlení pro jeden soubor dostanete, když na něj kliknete pravým tlačítkem a zvolíte **Proč je tady**, nebo stisknete <kbd>I</kbd>. Pokud dlaždice zastupuje několik kopií jednoho obrázku, má v nabídce **Zobrazit kopie**, které je otevře v **Duplikáty**.

## Zpřísněte nebo uvolněte skupiny

1. Stiskněte **Přísněji**, chcete-li ponechat jen soubory, které jsou si podobnější. Velké skupiny se rozdělí a volné zmizí.
2. Stiskněte **Volněji**, chcete-li pustit dovnitř i méně podobné soubory. Skupiny porostou a objeví se nové.

Zatímco se skupiny znovu vytvářejí, obě tlačítka čekají. Pak vám oznámení řekne nový práh a kolik je teď skupin a souborů. Práh platí, dokud ho znovu nezměníte. Na nejpřísnějším nebo nejvolnějším prahu tlačítko zešedne a jeho popisek řekne proč.

## Vyjměte, co sem nepatří

1. Vyberte soubory, které do skupiny nepatří. Kliknutí vybere jeden, <kbd>Ctrl</kbd>+kliknutí jeden přidá a <kbd>Shift</kbd>+kliknutí přidá celou řadu.
2. Na liště dole stiskněte **Vyjmout vybrané ze skupiny (2)**, nebo v nabídce zvolte **Vyjmout z této skupiny**.

Soubor, podle kterého je skupina pojmenovaná, v ní zůstává vždy. Pokud je chybná celá skupina, stiskněte **Nejsou si podobné** a skupina zmizí ze seznamu.

> **Caution: odpovědi si aplikace pamatuje**
> Vyjmuté soubory se do té skupiny už nevrátí a skupina, o které jste řekli, že si podobná není, už znovu nevznikne. Každá odpověď je jeden krok zpět, takže ji <kbd>Ctrl</kbd>+<kbd>Z</kbd> vrátí.

## Označte štítky celou skupinu

1. Do pole **Štítky pro všechny (počet: 12)** napište štítek a stiskněte <kbd>Enter</kbd>. Přidejte jich, kolik chcete. Každý se ukáže jako čip a název, který ještě není štítkem, je označen **Nový**; Označit všechny ho vytvoří.
2. Stiskněte **Označit všechny**.

Každý soubor ve skupině dostane tyto štítky, jako byste je přidávali jeden po druhém. **Už u některých:** vypíše štítky, které už některé soubory skupiny mají; stisknutím štítek přidáte do pole.

```keys
Ctrl A: Vybrat vše
Mezerník: Vybrat nebo zrušit výběr
Enter: Otevřít soubor
Shift S: Najít podobné
I: Proč je tady
T: Štítky
S: Přidat do oblíbených
```

## Related

- [Úklid duplikátů](duplicates.md)
- [Hledání podobných obrázků](find-similar.md)
- [Modely a balíček GPU](models.md)
