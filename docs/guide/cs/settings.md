---
id: guide.settings
title: Prohlídka nastavení
chapter: Nastavení
lead: Co obsahuje každá část nastavení, v pořadí, v jakém je ukazuje seznam. Každá volba se uloží, jakmile ji provedete.
version: 0.1.0
minutes: 6
screens: [boards 7, 70, 98, 162, 184]
translatedFrom: a2c3182ceb8cf26c0eadbd1fcf83e38d62783ff512672f43fc4ceec1820a181f
---

# Prohlídka nastavení

Nastavení se otevírá na vlastní kartě. Otevřete **Nástroje** a zvolte **Nastavení**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>,</kbd>. Části jsou vlevo ve čtyřech skupinách: **Knihovna**, **Modely a práce**, **Data** a **Aplikace**. Tlačítko Uložit tu není, protože každá volba platí hned. Kartu zavřete klávesou <kbd>Esc</kbd>.

![Nastavení s oddíly vlevo, otevřené na Složkách.](../img/cs/settings.png)

## Složky

**Složky knihovny** ukazují složky, jejichž soubory se označují štítky a prohledávají. U každé vidíte počet souborů a to, jestli se právě prochází, nebo sleduje. **Přidat složku** přidá novou. **Odebrat z knihovny** složku přestane označovat a prohledávat, ale její soubory nechá na disku. Dva přepínače pod nimi zobrazí skryté a systémové soubory a vlastní soubory metadat aplikace. Níže **Vyloučeno z knihovny** ukazuje vynechané složky a názvy, například `*.tmp`. **Skrytá upozornění** ukazují složky, u kterých jste zavřeli upozornění, že nejsou v knihovně, každou s tlačítkem **Zobrazit znovu**. Viz [Složky knihovny a ostatní složky](library-folders.md).

## Soubory

**Povolit odstraňování souborů** dovolí klávese <kbd>Delete</kbd> přesouvat soubory do koše. Dokud je vypnuté, aplikace nemůže odebrat žádný soubor. **Protokol souborů** určuje, kolik ze čtení souborů aplikace zapisuje, a **Otevřít protokol souborů** ho ukáže. **Výchozí řazení** používá každá složka, kterou jste neseřadili sami.

## Štítky

V části **Které štítky se zobrazují, druh po druhu** rozhodnete u každého druhu, jestli se jeho štítky objeví mezi nejpoužívanějšími v postranním panelu, na dlaždicích a v prohlížeči. Pod tím jsou štítky **Zobrazené jako první**, štítky **Vynechané z nejpoužívanějších** a **Druhy v pořadí**. **Obnovit výchozí** vrátí vaše volby v této části. Viz [Které štítky se kde zobrazují](tag-display.md).

## Postranní panel

**Oddíly postranního panelu** ukazují oddíly v pořadí, v jakém se zobrazují, každý nastavený na **Rozbaleno** nebo **Sbaleno**. Skrytý oddíl znovu zobrazíte zaškrtnutím. **Uvnitř oddílů** určuje pořadí řádků v každém oddílu: **Podle názvu**, **Podle počtu** nebo **Vlastní pořadí**.

## Prohlížeč

**Části panelu** ukazují části panelu prohlížeče v jejich pořadí. Každou můžete nastavit na **Zpočátku rozbaleno** nebo **Zpočátku sbaleno** a zvolit, které skrýt. **Zobrazovat navigátor, když je obrázek větší než plocha** ukáže při přiblížení v rohu malou mapu obrázku. Viz [Prohlížeč](viewer.md).

## Modely

Tato část zahrnuje grafickou kartu, balíček GPU, složku modelů a modelový server a uvádí každý model podle toho, k čemu slouží. Model můžete stáhnout, zvolit, který je aktivní, a podívat se po nových. **Popisy** umí na pozadí popsat celou knihovnu. Viz [Modely a balíček GPU](models.md).

## Práce na pozadí

Tady zvolíte, kdy práce na pozadí ustoupí: **Pozastavit, když je v popředí program na celou obrazovku** a **Pozastavit při napájení z baterie**. **Grafická karta** obsahuje přepínač pro případ, kdy kartu používá jiný program, seznam programů, kvůli kterým se má práce pozastavit, a **Kdy pracovat na grafické kartě**: **Automaticky**, **Jen v nastavených hodinách** nebo **Jen když řeknu**. **Limity** jsou čísla, která rozhodují, kdy práce ustoupí. Viz [Práce na pozadí a fronta](queue.md).

## Data a náhledy

**Datová složka** je místo, kde se uchovávají vaše štítky, poznámky a náhledy, s tlačítky **Otevřít** a **Přesunout**. Dále nastavíte **Velikost náhledů** a **Kvalita náhledů**, zapnete nebo vypnete **Přehrávat animace v mřížce** a zvolíte, kdy **Vyčistit náhledy**. **Kopie knihovny** nastavují kopie vytvářené na pozadí. Viz [Kopie knihovny](library-copies.md).

## Úložiště

Tato část ukazuje na jednom místě, kolik místa knihovna zabírá: **Volné místo** na každé jednotce, **Vlastní soubory aplikace**, **Vaše obrázky** podle složky a podle formátu a **Co lze získat zpět**. Měří se na pozadí a **Změřit znovu** změří vše nanovo.

## Okno a oznamovací oblast

**Při zavření okna** určuje, jestli aplikace má **Nechat běžet v oznamovací oblasti**, nebo **Ukončit**. **Spouštět s Windows v oznamovací oblasti** zůstane vypnuté, dokud ho nezapnete.

## Vzhled

**Motiv** může být **Papír**, **Grafit** nebo **Podle Windows**. **Rozestupy v mřížkách** mohou být **Volné** nebo **Těsné**: Těsné dá obrázky blíž k sobě, pod každým jen jeden řádek, a nic jiného nemění.

## Jazyk

**Jazyk aplikace** může být **Podle Windows**, **English** nebo **Čeština**. Změna se projeví hned. Viz [Jazyk](language.md).

## Soukromí

Tato část určuje, co se asistentovi nesmí nikdy poslat, podle složky a podle štítku. Najdete tu také **Seznam odeslaného** a všechny **Požadavky na internet**, které aplikace udělala. Viz [Soukromí](privacy.md).

## Asistenti (MCP)

Tato část rozhoduje, jestli asistent, například Claude, smí pracovat s vaší knihovnou, co smí dělat a které z jeho nástrojů smí použít. Také vysvětluje, jak připojit program, a ukazuje **Poslední volání**. Dokud jsou asistenti zapnutí, má tato část v seznamu poznámku **Zapnuto**. Viz [Asistenti (MCP)](assistants.md).

## Klávesnice

Tady je každá klávesa, na kterou aplikace reaguje, s polem pro hledání. Klávesou <kbd>?</kbd> uvidíte stejný seznam nad kteroukoli obrazovkou. Viz [Klávesové zkratky](keyboard.md).

## O aplikaci a diagnostika

Tato část ukazuje verzi, kolik místa knihovna zabírá, a **Nedávné problémy**, tedy vše, co potřebuje hlášení chyby. **Kopírovat podrobnosti** zkopíruje stránku do schránky jako text. Nic se nikam neposílá.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Práce na pozadí a fronta](queue.md)
- [Soukromí](privacy.md)
