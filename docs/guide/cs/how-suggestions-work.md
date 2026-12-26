---
id: guide.how-suggestions-work
title: Jak aplikace přichází na své návrhy
chapter: Modely a popisy
lead: Co aplikace udělá s novým obrázkem, odkud se bere navržený štítek, co ji naučí vaše odpovědi a jak rozpozná osobu.
version: 0.1.0
minutes: 5
screens: [board 264]
translatedFrom: 41ca2042562cb3a7987934d4adec2eed125dbeea6327a2f6ef112f7ec4735752
---

# Jak aplikace přichází na své návrhy

Aplikace navrhuje štítky, rozpoznává osoby a hledá obrázky, které jsou si podobné. To všechno můžete používat, aniž byste věděli, jak to funguje. Tento článek je pro chvíle, kdy vás zajímá, proč se nějaký návrh objevil nebo co by ty další zlepšilo.

## Co se děje s novým obrázkem

Když přidáte složku knihovny nebo do ní uložíte obrázek, aplikace si ho přečte na pozadí. Přednost má to, co je právě na obrazovce. Tato část funguje na každém počítači:

```props
Náhled: Vznikne jako první, takže se složka rychle zaplní
Odkud obrázek je: Vyčte se z doprovodných souborů, klíčových slov, názvu souboru a záznamu o stažení
Barvy a rozvržení: Uloží se pro hledání podle barvy a podle rozvržení
Kopie: Soubor se porovná s ostatními, aby se našly duplikáty
```

Potom přijdou na řadu modely, které jste si stáhli. Běží na vaší grafické kartě. Model podobnosti obrázků přitom také rozliší fotografie od kreseb. Je to důležité, protože **Štítkovací model fotografií** a modely obličejů pracují jen s fotografiemi.

Pokaždé, když se aplikace o obrázku dozví něco nového, vyhodnotí jeho návrhy znovu. Štítek, který jste potvrdili nebo odmítli, zůstane tak, jak jste rozhodli.

## Odkud se bere navržený štítek

Štítek může navrhnout pět druhů zdrojů. Aplikace zváží, co říkají, a některým věří víc než jiným. V tomto diagramu jsou nejdůvěryhodnější nahoře.

![Pět druhů zdrojů se zváží dohromady. Výsledek na vás čeká v Kontrole a vaše odpovědi slouží jako příklady.](../img/cs/suggestions-tags.png)

Nejvíc váží to, co o obrázku napsali lidé, třeba štítky v doprovodném souboru. Nejméně váží slova z popisu obrázku. Když se různé druhy zdrojů shodnou, je si aplikace jistější než podle kteréhokoli z nich samotného.

Když je si aplikace dost jistá, zařadí štítek pod **Navrženo**. Když je možný, ale slabší, zařadí ho pod **Nejisté** a Kontrola ho drží zvlášť. Co je ještě slabší, se neukáže vůbec. Obrázek má jen jedno médium, takže když je pravděpodobná fotografie i ilustrace, zeptá se vás Kontrola v části **Rozpory**, co z toho to je.

Zdroje u jednoho obrázku uvidíte v Kontrole v části **Proč**, v prohlížeči po stisknutí **Zobrazit proč**.

Návrh se stane vaším štítkem, až když ho potvrdíte. Výjimkou je štítek, kterému jste dali pravidlo a který pak aplikace přidává sama. Jak pravidlo nastavit, popisuje [Pořádek ve štítcích](tag-manager.md).

## Co aplikaci naučí vaše odpovědi

Model podobnosti obrázků shrne každý obrázek do dlouhé řady čísel. Obrázky, které zobrazují něco podobného, mají podobná čísla. Díky tomu se aplikace může štítek naučit z vašich vlastních příkladů:

- Jakmile má štítek pět obrázků, potvrzených nebo označených ručně, aplikace zjistí, co mají společného, a hledá to ve zbytku knihovny. Funguje to i u postavy, která je tak nová, že ji žádný model nezná.
- Jakmile jste i dost obrázků odmítli, naučí se, co už ke štítku nepatří. Nejvíc to pomáhá u postav, které jsou si podobné.

Dokud štítek nemá pět obrázků, pomůže aplikaci popis, který mu napíšete na kartě **Správce štítků**. Postava kreslená v mnoha různých stylech potřebuje příkladů víc. Štítky přidané pravidlem se za příklady nepočítají, takže se aplikace nemůže učit z vlastních chyb. Samotný model se nikdy nemění: co se aplikace od vás naučila, je uložené ve vaší knihovně.

## Jak se rozpozná osoba

Obličeje mají dva vlastní modely. Začnou pracovat, až když u štítku osoby zapnete **Rozpoznávat podle obličeje**.

![Od fotografie k návrhu. Obličeje beze jména se seskupí v části Lidé.](../img/cs/suggestions-faces.png)

První model najde na fotografii obličeje. Druhý převede každý obličej na řadu čísel a dvě fotografie téže osoby dají podobné řady. Aplikace je porovná s obličeji té osoby, které jste už potvrdili, a než něco navrhne, potřebuje jich pět jasných.

Jak jistá shoda je, záleží jen na samotných obličejích. Nezvýší se tím, že dáte víc příkladů nebo že máte v knihovně víc lidí. Aplikace nikdy nepřiřadí obličeji jméno, které jste mu sami nedali. Celým postupem vás provede [Rozpoznání osoby podle obličeje](recognising-by-face.md).

## Čím se liší duplikáty, skupiny podobných a podobné obrázky

```props
Duplikáty: Kopie jednoho obrázku, i v jiné velikosti nebo formátu
Podobné obrázky: Různé obrázky, které zobrazují něco podobného, už rozdělené do skupin
Najít podobné: Obrázky nejbližší tomu, který vyberete
```

U duplikátů aplikace porovná nejdřív samotné soubory a potom drobnou šedou verzi každého obrázku. Žádný model k tomu nepotřebuje. Skupiny podobných porovnávají řady čísel z modelu podobnosti obrázků. Stejné řady používá i Najít podobné, když hledáte podle obsahu. Podle rozvržení porovnává jen to, kde jsou čáry a hrany, a ani k tomu model nepotřebuje.

## Co zůstává ve vašem počítači

To všechno se odehrává ve vašem počítači. Modely běží na vaší vlastní grafické kartě a žádný obrázek, obličej ani odpověď se nikam neposílá k rozpoznání. Kdy aplikace na internet jde a co se změní, když zapnete asistenty nebo přidáte rozšíření, vypisuje [Soukromí](privacy.md).

## Related

- [Odpovědi na navržené štítky v Kontrole](review.md)
- [Modely a balíček GPU](models.md)
- [Práce na pozadí a fronta](queue.md)
