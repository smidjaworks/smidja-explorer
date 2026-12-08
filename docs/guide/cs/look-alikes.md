---
id: guide.look-alikes
title: Skupiny podobných obrázků
chapter: Třídění
lead: Aplikace dá dohromady obrázky, které jsou různé, ale podobné tím, co zobrazují, třeba jednu postavu, jednu sadu nebo jeden styl. Skupinu projdete, vyjmete, co do ní nepatří, a zbytek označíte štítky najednou.
version: 0.1.0
minutes: 4
screens: [boards 11, 64]
translatedFrom: 43d8f1dda320fcb7a6ffbbe96e01ff0322081928ed7c48c3ad4ee9c8710e40c4
---

# Skupiny podobných obrázků

Duplikáty jsou kopie jednoho obrázku. Podobné obrázky jsou různé obrázky, které zobrazují něco podobného: stejnou postavu v několika pózách, fotografie jedné sady, scénu ze dvou úhlů nebo styl jednoho autora. Model podobnosti obrázků přečte každý obrázek ve složkách knihovny a aplikace seskupí ty, které najde blízko sebe. Nic ve skupině podobných se nikdy nemaže.

## Otevřete skupinu

1. V postranním panelu pod **K roztřídění** stiskněte **Podobné obrázky**, nebo otevřete **Nástroje** a zvolte **Podobné obrázky**.
2. V seznamu vlevo vyberte skupinu. U každého řádku je počet souborů a jak moc jsou si podobné.

**Pořadí skupin** seřadí seznam podle volby **Největší první** nebo **Nejpodobnější první**. Vpravo jsou soubory skupiny a u každého, jak moc se podobá souboru, podle kterého je skupina pojmenovaná. **Otevřít na nové kartě** ukáže celou skupinu jako zobrazení složky, kde ji můžete řadit, vybírat a kopírovat jako kdekoli jinde.

> **Note**
> Skupiny podobných vyžadují model podobnosti obrázků, který stáhnete v části **Modely**. Objeví se na pozadí, jakmile budou vaše obrázky přečteny, a mění se, jak přibývají nové.

## Podívejte se, proč jsou si podobné

Nad soubory tři údaje říkají, jak skupina vznikla: **Vytvořeno modelem**, tedy model; **Jak podobné**, v průměru k pojmenovanému souboru; a **Spojeno při**, práh, při kterém se skupiny tvoří. Pod každým obrázkem je slovo, proč tam je:

```props
Pojmenovává skupinu: Soubor nejpodobnější ostatním
Blízko k němu: Každý je mezi 10 nejbližšími toho druhého
Přes ostatní: Blízko k jiným souborům skupiny, ne k pojmenovanému
Z rozdělené skupiny: Ponecháno, když se větší skupina rozdělila
```

Úplnou odpověď pro jeden soubor dostanete, když na něj kliknete pravým tlačítkem a zvolíte **Proč je tady**, nebo stisknete <kbd>I</kbd>. Dlaždice, která zastupuje několik kopií jednoho obrázku, má v nabídce **Zobrazit kopie**, které je otevře na kartě **Duplikáty**.

## Zpřísněte nebo uvolněte skupiny

1. Stiskněte **Přísněji**, chcete-li ponechat jen soubory podobnější. Velké skupiny se rozdělí a volné zmizí.
2. Stiskněte **Volněji**, chcete-li připustit i méně podobné soubory. Skupiny porostou a objeví se nové.

Oznámení řekne nový práh a kolik je teď skupin a souborů. Práh platí, dokud ho znovu nezměníte.

## Vyjměte, co sem nepatří

1. Vyberte soubory, které do skupiny nepatří: kliknutí vybere jeden, <kbd>Ctrl</kbd> a kliknutí jeden přidá, <kbd>Shift</kbd> a kliknutí celou řadu.
2. Na liště dole stiskněte **Vyjmout vybrané ze skupiny (2)**, nebo v nabídce zvolte **Vyjmout z této skupiny**.

Soubor, podle kterého je skupina pojmenovaná, v ní zůstává. Pokud je chybná celá skupina, stiskněte **Nejsou si podobné**: skupina zmizí ze seznamu.

> **Caution: odpovědi si aplikace pamatuje**
> Vyjmuté soubory se do té skupiny už nevrátí a skupina, o které jste řekli, že si podobná není, už znovu nevznikne. Každá odpověď je jeden krok zpět, takže ji <kbd>Ctrl</kbd>+<kbd>Z</kbd> vrátí.

## Označte štítky celou skupinu

1. Do pole **Štítky pro všechny (počet: 12)** napište štítek a stiskněte <kbd>Enter</kbd>. Přidejte jich, kolik chcete; každý se ukáže jako čip.
2. Stiskněte **Označit všechny**.

Každý soubor skupiny dostane tyto štítky, jako byste je přidali jeden po druhém. **Už u některých:** vypíše štítky, které mají některé soubory skupiny; stisknutím štítek přidáte do pole.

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
