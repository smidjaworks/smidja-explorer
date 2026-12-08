---
id: guide.settings
title: Prohlídka nastavení
chapter: Nastavení
lead: Co obsahuje každá část nastavení, v pořadí, v jakém je ukazuje seznam. Každá volba se uloží hned, jak ji uděláte.
version: 0.1.0
minutes: 6
screens: [boards 7, 70, 98, 162, 184]
translatedFrom: b6221836cb008bc00ce2aefe20d8be17f716482169506058b781418afa151735
---

# Prohlídka nastavení

Nastavení se otevírá na vlastní kartě. Otevřete **Nástroje** a zvolte **Nastavení**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>,</kbd>. Části jsou vlevo ve čtyřech skupinách: **Knihovna**, **Modely a práce**, **Data** a **Aplikace**. Tlačítko Uložit tu není: každá volba platí hned. <kbd>Esc</kbd> kartu zavře.

![Nastavení s oddíly vlevo, otevřené na Složkách.](../img/cs/settings.png)

## Složky

**Složky knihovny** ukazují složky, jejichž soubory se označují štítky a prohledávají, s počtem souborů a s tím, jestli se právě procházejí, nebo sledují. **Přidat složku** jednu přidá; **Odebrat z knihovny** ji přestane označovat a prohledávat a její soubory nechá na disku. Dva přepínače pod nimi zobrazí skryté a systémové soubory a vlastní soubory metadat aplikace. Níže **Vyloučeno z knihovny** ukazuje vynechané složky a názvy, například `*.tmp`, a **Skrytá upozornění** složky, u kterých jste zavřeli upozornění, že nejsou v knihovně, každou se **Zobrazit znovu**. Viz [Složky knihovny a ostatní složky](library-folders.md).

## Soubory

**Povolit odstraňování souborů** dovolí klávese <kbd>Delete</kbd> přesouvat soubory do koše; dokud je vypnuté, aplikace nemůže odebrat žádný soubor. **Protokol souborů** určuje, kolik ze čtení souborů se zapisuje, a **Otevřít protokol souborů** ho otevře. **Výchozí řazení** je řazení, kterým se řídí každá složka, kterou jste neseřadili sami.

## Štítky

**Které štítky se zobrazují, druh po druhu**: u každého druhu, jestli jeho štítky patří mezi nejpoužívanější v postranním panelu, na dlaždice a do prohlížeče. Pod tím jsou štítky **Zobrazené jako první**, štítky **Vynechané z nejpoužívanějších** a **Druhy v pořadí**. **Obnovit výchozí** vrátí volby této části. Viz [Které štítky se kde zobrazují](tag-display.md).

## Postranní panel

**Oddíly postranního panelu** v pořadí, v jakém se zobrazují, každý **Rozbaleno** nebo **Sbaleno**; skrytý oddíl znovu zobrazíte zaškrtnutím. **Uvnitř oddílů** určuje pořadí řádků v každém oddílu: **Podle názvu**, **Podle počtu** nebo **Vlastní pořadí**.

## Prohlížeč

**Části panelu** v jejich pořadí, každá **Zpočátku rozbaleno** nebo **Zpočátku sbaleno**, a které skrýt. **Zobrazovat navigátor, když je obrázek větší než plocha** ukáže při přiblížení v rohu malou mapu obrázku. Viz [Prohlížeč](viewer.md).

## Modely

Grafická karta, balíček GPU, složka modelů a modelový server, a každý model podle svého účelu: stáhněte ho, zvolte, který je aktivní, a podívejte se po nových. **Popisy** umí na pozadí popsat celou knihovnu. Viz [Modely a balíček GPU](models.md).

## Práce na pozadí

Kdy práce na pozadí ustoupí: **Pozastavit, když je v popředí program na celou obrazovku** a **Pozastavit při napájení z baterie**. **Grafická karta** obsahuje přepínač pro jiný program, který kartu používá, programy, kvůli kterým se má práce pozastavit, a **Kdy pracovat na grafické kartě**: **Automaticky**, **Jen v nastavených hodinách** nebo **Jen když řeknu**. **Limity** jsou čísla, podle kterých práce ustupuje. Viz [Práce na pozadí a fronta](queue.md).

## Data a náhledy

**Datová složka**, kde se uchovávají vaše štítky, poznámky a náhledy, s tlačítky **Otevřít** a **Přesunout**. **Velikost náhledů** a **Kvalita náhledů**, **Přehrávat animace v mřížce** a kdy **Vyčistit náhledy**. **Kopie knihovny** nastavují kopie vytvářené na pozadí. Viz [Kopie knihovny](library-copies.md).

## Úložiště

Kolik místa knihovna zabírá, na jednom místě: **Volné místo** na každé jednotce, **Vlastní soubory aplikace**, **Vaše obrázky** podle složky a podle formátu a **Co lze získat zpět**. Měří se na pozadí; **Změřit znovu** změří vše nanovo.

## Okno a oznamovací oblast

**Při zavření okna**: **Nechat běžet v oznamovací oblasti** nebo **Ukončit**. **Spouštět s Windows v oznamovací oblasti** je vypnuté, dokud ho nezapnete.

## Vzhled

**Motiv**: **Papír**, **Grafit** nebo **Podle Windows**. **Rozestupy v mřížkách**: **Volné** nebo **Těsné**.

## Jazyk

**Jazyk aplikace**: **Podle Windows**, **English** nebo **Čeština**. Změna se projeví hned. Viz [Jazyk](language.md).

## Soukromí

Co se asistentovi nesmí nikdy poslat, podle složky a podle štítku, **Seznam odeslaného** a všechny **Požadavky na internet**, které aplikace udělala. Viz [Soukromí](privacy.md).

## Asistenti (MCP)

Jestli asistent, například Claude, smí pracovat s vaší knihovnou, co smí dělat a každý z jeho nástrojů; jak připojit program a jeho **Poslední volání**. Dokud jsou asistenti zapnutí, má tato část v seznamu poznámku **Zapnuto**. Viz [Asistenti (MCP)](assistants.md).

## Klávesnice

Každá klávesa, na kterou aplikace reaguje, s polem pro hledání. <kbd>?</kbd> ukáže stejný seznam nad kteroukoli obrazovkou. Viz [Klávesové zkratky](keyboard.md).

## O aplikaci a diagnostika

Verze, kolik místa knihovna zabírá, a **Nedávné problémy**: vše, co potřebuje hlášení chyby. **Kopírovat podrobnosti** zkopíruje stránku do schránky jako text; nic se nikam neposílá.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Práce na pozadí a fronta](queue.md)
- [Soukromí](privacy.md)
