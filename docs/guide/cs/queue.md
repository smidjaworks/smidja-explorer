---
id: guide.queue
title: Práce na pozadí a fronta
chapter: Modely a popisy
lead: Aplikace na pozadí vytváří náhledy, čte zdroje a spouští modely, a když počítač potřebujete, ustoupí. Fronta ukazuje, co právě dělá, proč čeká a které soubory nedokázala zpracovat.
version: 0.1.0
minutes: 5
screens: [boards 61, 94, 95, 108, 184]
translatedFrom: ddbfdf96175c3344b588babb127028a14867140884e348933b5e3439703acfef
---

# Práce na pozadí a fronta

Vše, co se aplikace o vašich obrázcích dozví, se zjišťuje na pozadí: náhledy, barevné palety, odkud soubory pocházejí a co v nich najdou modely. Nové a změněné soubory se čtou, jak je procházení složek najde, a to, co je na obrazovce, má vždy přednost. Práce se sama pozastaví, když je v popředí hra, když počítač běží na baterii nebo když grafickou kartu potřebuje jiný program.

## Projděte frontu

1. Stiskněte ukazatel práce vpravo od karet. Ukazuje, co práce právě dělá, například **Náhledy: 380 z 900**. Frontu otevřete také klávesami <kbd>Ctrl</kbd>+<kbd>J</kbd> nebo položkou **Fronta** v nabídce **Nástroje**.
2. Přečtěte si souhrn nahoře. Je to jedna věta o stavu práce s jedinou věcí, kterou s tím můžete udělat, a k tomu čtyři údaje: **Lehká práce**, **Modely**, **Pozastaveno vámi** a **Vaše výjimka**.
3. Projděte **Práce na pozadí** pod ním, kde má každý druh práce svou kartu, rozdělené do skupin.

![Fronta: souhrn nahoře a karta pro každý druh práce.](../img/cs/queue.png)

```props
Nové a změněné soubory: Procházení složek, náhledy, zdroje a barevné palety, u každého souboru v tomto pořadí
Modely: Na grafické kartě, po dávkách 16 souborů
Z toho, co modely našly: Štítky z vašich příkladů, návrhy ke kontrole, skupiny podobných a sekvence
Údržba: Lehká práce podle vlastního plánu, třeba index hledání a kopie knihovny
Spuštěno jinde: Exporty, importy, kopírování a přesouvání, spouštěné na jejich vlastních obrazovkách
```

Každá karta ukazuje svůj stav, například **Pracuje**, **Čeká** nebo **Aktuální**, jak daleko je a kdy naposledy skončila. **Právě teď** ukazuje soubory, se kterými každý proces v tuto chvíli pracuje. **Nedávná činnost** vypisuje poslední dokončené průchody a **Zpracované soubory** soubory přečtené od spuštění aplikace.

> **Tip**
> Zaškrtněte vlevo **Jen to, co čeká na vás** a uvidíte jen to, co selhalo, je pozastavené nebo čeká na vaši odpověď. Seznam vlevo přeskakuje na jednotlivé části stránky.

## Pozastavte a pokračujte

- Chcete-li pozastavit vše, stiskněte v souhrnu **Pozastavit** a zvolte **Pozastavit na hodinu** nebo **Pozastavit, dokud nebudu pokračovat**.
- Chcete-li pozastavit jeden druh práce, stiskněte na jeho kartě **Pozastavit**. Modely mají jedno společné pozastavení: **Spouštět modely, jen když řeknu** u jejich skupiny, stejná volba jako v nabídce **Pozastavit** v souhrnu.
- Chcete-li pokračovat, stiskněte **Pokračovat** na kartě, **Pokračovat ve všem** v souhrnu nebo tlačítko na ukazateli práce.

Vaše pozastavení platí, dokud nebudete pokračovat, kromě volby **Pozastavit na hodinu**, která skončí sama. Ukazatel práce říká, co je pozastavené, například **1 druh pozastaven vámi**.

## Proč práce čeká

Pozastavená práce sama čeká a sama zase pokračuje. Souhrn a ukazatel práce říkají proč:

- **v popředí je program na celou obrazovku**: hra nebo film. Práce pokračuje chvíli po jeho zavření, za 2 minuty, pokud nezměníte **Doba klidu, sekundy** v **Nastavení** › **Práce na pozadí** › **Limity**.
- **počítač běží na baterii**: práce pokračuje, až se obnoví napájení.
- **grafickou kartu používá jiný program**, nebo běží program z vašeho seznamu: čekají jen modely.
- **mimo nastavené hodiny, do 08:00**: modely pracují jen v hodinách, které nastavíte.

Chcete-li modely přesto spustit hned, stiskněte **Spustit hned**. Pak nedbají na grafickou kartu, váš seznam programů ani hodiny, dokud se fronta nevyprázdní, nejdéle po dobu limitu pro spuštění hned. **Zastavit** to ukončí dřív. Když počítač běží na baterii nebo je v popředí program na celou obrazovku, aplikace se nejdřív zeptá.

Když čekají jen modely, ukazatel práce a souhrn to řeknou, například **Modely pozastaveny: v popředí je program na celou obrazovku**, a lehká práce mezitím pokračuje.

Co práci pozastavuje, zvolíte v **Nastavení** › **Práce na pozadí**: **Pozastavit, když je v popředí program na celou obrazovku**, **Pozastavit při napájení z baterie**, **Pozastavit, když grafickou kartu používá jiný program**, **Pozastavit také, když běží tyto programy** a **Kdy pracovat na grafické kartě**, kde je na výběr **Automaticky**, **Jen v nastavených hodinách** nebo **Jen když řeknu**. Tlačítko **Nastavení** v souhrnu vás tam přenese.

## Když práce modelů odpočívá

Když se obrazový modul během několika minut třikrát zastaví při běhu modelů, chvíli pokračuje bez nich. Náhledy a ostatní lehká práce běží dál, ale práce modelů odpočívá 15 minut. Každý další odpočinek je dvakrát delší, nejvýš 4 hodiny, a pak se modely načtou samy. Nic se neztratí.

Stavový řádek to ukazuje na každé kartě vedle **Obrazový modul**, například **práce modelů odpočívá do 14:35**. Fronta to ukazuje nahoře, údaje obrazového modulu říkají, do kdy odpočinek trvá a jak dlouhý by byl příští, a karta každého modelu říká **Čeká**.

1. Stisknutím **Obrazový modul** ve stavovém řádku otevřete frontu na tomto místě.
2. Stiskněte **Spustit znovu** v pruhu nahoře a modely se načtou hned.

**Spustit znovu** také vrátí příští odpočinek na 15 minut. Pokud obrazový modul třikrát zastavil jeden konkrétní model, odloží se místo toho jen tento model. Vrátí ho **Zkusit znovu** na jeho řádku v **Nastavení** › **Modely**.

## Soubory, které nešlo zpracovat

Když soubor nejde přečíst, objeví se pod **Nelze zpracovat** se složkou, krokem, který selhal, důvodem a počtem pokusů. Poškozený nebo nepodporovaný soubor se vypíše hned; každý jiný se nejdřív třikrát zkusí znovu. Soubor na disku, který není dostupný, se zkusí znovu, až bude disk zpět.

1. Vyberte soubory, které chcete zkusit znovu. Kliknutí vybere jeden, <kbd>Ctrl</kbd> nebo <kbd>Shift</kbd> s kliknutím jich vybere několik.
2. Na liště stiskněte **Zkusit znovu: 3**, nebo stejné tlačítko nad seznamem, například **Zkusit tyto 3 znovu**, chcete-li znovu zkusit všechny soubory zobrazeného kroku.

Poškozený nebo nepodporovaný soubor selže pokaždé stejně. **Tyto už nezkoušet** nad seznamem takové soubory odloží: zmizí ze seznamu a ukazatel práce je přestane počítat jako selhané. Řádek pod seznamem říká, kolik jich je odloženo, a **Zkusit je znovu** je vrátí do fronty.

Soubor otevřete dvojklikem nebo klávesou <kbd>Enter</kbd>. **Zobrazit při procházení** ukáže vybrané soubory na vlastní kartě.

```keys
Ctrl J: Otevřít frontu
Ctrl / Šipka nahoru: Předchozí oddíl fronty
Ctrl / Šipka dolů: Další oddíl fronty
F6: Přepnout mezi seznamem oddílů a stránkou
```

## Related

- [Modely a balíček GPU](models.md)
- [Prohlídka nastavení](settings.md)
- [Popisy](descriptions.md)
