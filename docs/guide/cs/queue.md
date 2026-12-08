---
id: guide.queue
title: Práce na pozadí a fronta
chapter: Modely a popisy
lead: Aplikace na pozadí vytváří náhledy, čte zdroje a spouští modely a uhne, když počítač potřebujete. Fronta ukazuje, co právě dělá, proč čeká a které soubory nedokázala zpracovat.
version: 0.1.0
minutes: 5
screens: [boards 61, 94, 95, 108, 184]
translatedFrom: 71257438b7d2cbd92a191af0266f5c4406aa4ec4e4f3a61ab534b9e74d397b78
---

# Práce na pozadí a fronta

Vše, co se aplikace o vašich obrázcích dozví, se zjišťuje na pozadí: náhledy, barevné palety, odkud soubory pocházejí a co v nich najdou modely. Nové a změněné soubory se čtou, jak je procházení složek najde, a to, co je na obrazovce, má vždy přednost. Práce se sama pozastaví, když je v popředí hra, když počítač běží na baterii nebo když grafickou kartu potřebuje jiný program.

## Projděte frontu

1. Stiskněte ukazatel práce vpravo od karet, který říká, co práce právě dělá, například **Náhledy: 380 z 900**. Frontu otevře i <kbd>Ctrl</kbd>+<kbd>J</kbd> nebo **Fronta** v nabídce **Nástroje**.
2. Nahoře si přečtěte souhrn: větu o stavu práce s jedinou věcí, kterou s tím můžete udělat, a čtyři údaje: **Lehká práce**, **Modely**, **Pozastaveno vámi** a **Vaše výjimka**.
3. Pod ním projděte **Práce na pozadí**: jednu kartu pro každý druh práce, ve skupinách.

![Fronta: shrnutí nahoře a karta pro každý druh práce.](../img/cs/queue.png)

```props
Nové a změněné soubory: Procházení složek, náhledy, zdroje, barevné palety, u každého souboru v tomto pořadí
Modely: Na grafické kartě, po dávkách 16 souborů
Z toho, co modely našly: Štítky z vašich příkladů, návrhy ke kontrole, skupiny podobných a sekvence
Údržba: Lehká práce podle vlastního plánu, třeba index hledání a kopie knihovny
Spuštěno jinde: Exporty, importy, kopírování a přesouvání, spouštěné na jejich vlastní obrazovce
```

Každá karta ukazuje svůj stav, například **Pracuje**, **Čeká** nebo **Aktuální**, jak daleko je a kdy naposledy skončila. **Právě teď** ukazuje soubory, které má každý proces v této vteřině v rukou. **Nedávná činnost** vypisuje poslední dokončené průchody a **Zpracované soubory** soubory přečtené od spuštění aplikace.

> **Tip**
> Zaškrtněte vlevo **Jen to, co čeká na vás** a uvidíte jen to, co selhalo, je pozastavené nebo čeká na odpověď. Seznam vlevo přeskakuje na jednotlivé části stránky.

## Pozastavte a pokračujte

- Chcete-li pozastavit vše, stiskněte v souhrnu **Pozastavit vše** a zvolte **Na hodinu** nebo **Dokud nebudu pokračovat**.
- Chcete-li pozastavit jeden druh práce, stiskněte na jeho kartě **Pozastavit**. Modely mají jedno pozastavení pro všechny: **Pozastavit modely** u jejich skupiny.
- Chcete-li pokračovat, stiskněte **Pokračovat** na kartě, **Pokračovat ve všem** v souhrnu nebo tlačítko na ukazateli práce.

Vaše pozastavení platí, dokud nebudete pokračovat; **Na hodinu** skončí samo. Ukazatel práce říká, co je pozastavené, například **1 druh pozastaven vámi**.

## Proč práce čeká

Pozastavená práce čeká sama a sama také pokračuje. Souhrn a ukazatel práce říkají proč:

- **v popředí je program na celou obrazovku**: hra nebo film. Práce pokračuje chvíli po jeho zavření: 2 minuty, pokud nezměníte **Doba klidu, sekundy** v **Nastavení** › **Práce na pozadí** › **Limity**.
- **počítač běží na baterii**: práce pokračuje, až se obnoví napájení.
- **grafickou kartu používá jiný program**, nebo běží program z vašeho seznamu: čekají jen modely.
- **mimo nastavené hodiny, do 08:00**: modely pracují jen v hodinách, které nastavíte.

Chcete-li modely přesto spustit hned, stiskněte **Spustit hned**. Pak nedbají na grafickou kartu, váš seznam programů ani hodiny, dokud se fronta nevyprázdní, nejdéle po dobu limitu pro spuštění hned; **Zastavit** to ukončí dřív. Na baterii nebo s programem na celou obrazovku v popředí se aplikace nejdřív zeptá.

Když čekají jen modely, ukazatel práce a souhrn to řeknou, například **Modely pozastaveny: v popředí je program na celou obrazovku**, a lehká práce mezitím pokračuje.

Co práci pozastavuje, nastavíte v **Nastavení** › **Práce na pozadí**: **Pozastavit, když je v popředí program na celou obrazovku**, **Pozastavit při napájení z baterie**, **Pozastavit, když grafickou kartu používá jiný program**, **Pozastavit také, když běží tyto programy** a **Kdy pracovat na grafické kartě**: **Automaticky**, **Jen v nastavených hodinách** nebo **Jen když řeknu**. Tlačítko **Nastavení** v souhrnu vás tam přenese.

## Když práce modelů odpočívá

Když se obrazový modul během několika minut třikrát zastaví při běhu modelů, chvíli pokračuje bez nich. Náhledy a ostatní lehká práce pokračují; práce modelů odpočívá 15 minut. Každý další odpočinek je dvakrát delší, nejvýš 4 hodiny, a pak se modely načtou samy. Nic se neztratí.

Stavový řádek to na každé kartě říká vedle **Obrazový modul**, například **práce modelů odpočívá do 14:35**. Fronta to říká nahoře, údaje obrazového modulu říkají, do kdy odpočinek trvá a jak dlouhý by byl příští; karta každého modelu říká **Čeká**.

1. Stiskněte **Obrazový modul** ve stavovém řádku, čímž se otevře fronta na tom místě.
2. Stiskněte **Spustit znovu** v pruhu nahoře a modely se načtou hned.

**Spustit znovu** také vrátí příští odpočinek na 15 minut. Model, který obrazový modul třikrát zastavil sám, se místo toho odloží samostatně: vrátí ho **Zkusit znovu** na jeho řádku v **Nastavení** › **Modely**.

## Soubory, které nešlo zpracovat

Když soubor nejde přečíst, objeví se pod **Nelze zpracovat** se složkou, krokem, který selhal, důvodem a počtem pokusů. Poškozený nebo nepodporovaný soubor se vypíše hned; každý jiný se nejdřív třikrát zkusí znovu. Soubor, jehož disk není dostupný, se zkusí znovu, až bude disk zpět.

1. Vyberte soubory, které chcete zkusit znovu: kliknutí vybere jeden, <kbd>Ctrl</kbd> nebo <kbd>Shift</kbd> a kliknutí jich vybere několik.
2. Na liště stiskněte **Zkusit znovu: 3**, nebo stejné tlačítko nad seznamem, například **Zkusit tyto 3 znovu**, pro všechny soubory zobrazeného kroku.

Poškozený nebo nepodporovaný soubor selže pokaždé stejně. **Tyto už nezkoušet** nad seznamem takové soubory odloží: zmizí ze seznamu a ukazatel práce je už nepočítá jako selhané. Řádek pod seznamem říká, kolik jich je odloženo; **Zkusit je znovu** je vrátí do fronty.

Dvojklik nebo <kbd>Enter</kbd> soubor otevře. **Zobrazit při procházení** ukáže vybrané soubory na vlastní kartě.

```keys
Ctrl J: Otevřít frontu
Ctrl / Šipka nahoru: Předchozí oddíl fronty
Ctrl / Šipka dolů: Další oddíl fronty
F6: Mezi seznamem oddílů a stránkou
```

## Related

- [Modely a balíček GPU](models.md)
- [Prohlídka nastavení](settings.md)
- [Popisy](descriptions.md)
