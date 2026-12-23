---
id: guide.settings
title: Prohlídka nastavení
chapter: Nastavení
lead: Co obsahuje každá část nastavení, v pořadí, v jakém je ukazuje seznam. Každá volba se uloží, jakmile ji provedete.
version: 0.1.0
minutes: 6
screens: [boards 7, 70, 98, 162, 176, 184, 227]
translatedFrom: 01de3434b607e72296bba0917b40e883b78e00cd00b362fe6c325c0216ddd096
---

# Prohlídka nastavení

Nastavení se otevírá na vlastní kartě. Otevřete **Nástroje** a zvolte **Nastavení**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>,</kbd>. Části jsou vlevo ve čtyřech skupinách: **Knihovna**, **Modely a práce**, **Data** a **Aplikace**. Nastavení podle názvu najdete, když napíšete do pole **Hledat v nastavení** nad seznamem, nebo stisknete <kbd>Ctrl</kbd>+<kbd>F</kbd>. Tlačítko Uložit tu není, protože každá volba platí hned. Kartu zavřete klávesou <kbd>Esc</kbd>.

![Nastavení s oddíly vlevo, otevřené na Složkách.](../img/cs/settings.png)

## Složky

**Složky knihovny** ukazují složky, jejichž soubory se označují štítky a prohledávají. U každé vidíte počet souborů a to, jestli se právě prochází, nebo sleduje. **Přidat složku** přidá novou. **Odebrat z knihovny…** složku přestane označovat a prohledávat, ale její soubory nechá na disku. Přepínače pod nimi zobrazí skryté a systémové soubory, soubory označené jako NSFW a vlastní soubory metadat aplikace. Níže **Vyloučeno z knihovny** ukazuje vynechané složky a názvy, například `*.tmp`. **Skrytá upozornění** ukazují složky, u kterých jste zavřeli upozornění, že nejsou v knihovně, každou s tlačítkem **Zobrazit znovu**. Viz [Složky knihovny a ostatní složky](library-folders.md).

## Soubory

**Povolit odstraňování souborů** dovolí klávese <kbd>Delete</kbd> přesouvat soubory do koše. Dokud je vypnuté, aplikace nemůže odebrat žádný soubor. **Protokol souborů** určuje, kolik ze čtení souborů aplikace zapisuje, a **Otevřít protokol souborů** ho ukáže.

**Soubory seskupené podle názvu** drží soubory, které k sobě patří, na jedné dlaždici a při přesunu, kopírování, přejmenování nebo odstranění jdou spolu: **Titulky s jejich videem**, **Soubory metadat s jejich obrázkem** a **Raw z fotoaparátu s jeho JPEG**, který je zpočátku vypnutý.

## Štítky

V části **Které štítky se zobrazují, druh po druhu** rozhodnete u každého druhu, jestli se jeho štítky objeví mezi nejpoužívanějšími v postranním panelu, na dlaždicích a v prohlížeči. Pod tím jsou štítky **Zobrazené jako první**, štítky **Vynechané z nejpoužívanějších** a **Druhy v pořadí**. **Obnovit výchozí** vrátí volby u jednotlivých druhů do původního stavu a tyto seznamy nechá, jak jsou. Viz [Které štítky se kde zobrazují](tag-display.md).

## Procházení

Jak se složka otevírá. **Výchozí řazení** používá každá složka, kterou jste neseřadili sami. **Seskupit podle data** rozdělí soubory složky pod nadpisy podle data a **Dlaždice** určuje, jak velké jsou dlaždice ve všech mřížkách.

## Postranní panel

**Oddíly postranního panelu** ukazují oddíly v pořadí, v jakém se zobrazují, každý nastavený na **Rozbaleno** nebo **Sbaleno**. Skrytý oddíl znovu zobrazíte zaškrtnutím. **Uvnitř oddílů** určuje pořadí řádků v každém oddílu: **Podle názvu**, **Podle počtu** nebo **Vlastní pořadí**.

## Prohlížeč

**Části panelu** ukazují části panelu prohlížeče v jejich pořadí. Každou můžete nastavit na **Zpočátku rozbaleno** nebo **Zpočátku sbaleno** a zvolit, které skrýt. **Zobrazovat navigátor, když je obrázek větší než plocha** ukáže při přiblížení v rohu malou mapu obrázku. Viz [Prohlížeč](viewer.md).

## Modely

Tato část zahrnuje grafickou kartu, balíček GPU, složku modelů a modelový server a uvádí každý model podle toho, k čemu slouží. Model můžete stáhnout, zvolit, který je aktivní, a podívat se po nových. **Popisy** umí na pozadí popsat celou knihovnu. Viz [Modely a balíček GPU](models.md).

## Práce na pozadí

Tady zvolíte, kdy práce na pozadí ustoupí: **Pozastavit, když je v popředí program na celou obrazovku** a **Pozastavit při napájení z baterie**. **Grafická karta** obsahuje přepínač pro případ, kdy kartu používá jiný program, seznam programů, kvůli kterým se má práce pozastavit, a **Kdy pracovat na grafické kartě**: **Automaticky**, **Jen v nastavených hodinách** nebo **Jen když řeknu**. **Limity** jsou čísla, která rozhodují, kdy práce ustoupí. **Sekvence** říkají, jestli aplikace hledá sekvence podle toho, co ji naučily vaše odpovědi, nebo podle výchozích pravidel, a **Vrátit se k výchozím pravidlům** ji k nim vrátí. Viz [Práce na pozadí a fronta](queue.md).

## Zálohy a přenos

**Kopie knihovny** nastavují kopie vytvářené na pozadí a umí z některé knihovnu obnovit. **Export knihovny** zapíše vaše štítky, poznámky a kolekce do jednoho souboru, abyste mohli knihovnu přenést do jiného počítače, a **Přidat z exportu** přidá obsah takového souboru. **Importovat složku se štítky** zkopíruje složku obrázků do knihovny se štítky, které vyberete. **Kontrola knihovny** spustí úplnou kontrolu souboru knihovny. Viz [Kopie knihovny](library-copies.md), [Export a import](export.md) a [Import složky se štítky](import-folder.md).

## Náhledy

Tady nastavíte **Velikost náhledů** a **Kvalita náhledů**, zapnete nebo vypnete **Přehrávat animace v mřížce** a **Přehrávat videa v mřížce** a zvolíte, kdy **Vyčistit náhledy**. Změna velikosti nebo kvality vytvoří náhledy na pozadí znovu.

**Podpora videa** ukazuje ffmpeg, kterým aplikace videa čte. Díky němu má video jako obrázek jeden ze svých snímků, na dlaždici svou délku a po ukázání krátký náhled bez zvuku. Bez něj mají videa jen prostou dlaždici. Pokud je ffmpeg v počítači už nainstalovaný, aplikace ho použije sama. Pokud ne, získáte ho tlačítkem **Stáhnout…**, asi 78 MB, a tlačítkem **Odebrat…** ho můžete zase odebrat. Když aktualizace aplikace přinese novější ffmpeg, stáhnete ho tlačítkem **Aktualizovat…**; dokud není připravený, používá se ten, který máte.

## Úložiště

**Datová složka** je místo, kde se uchovávají vaše štítky, poznámky a náhledy, s tlačítky **Otevřít** a **Přesunout**. Zbytek části ukazuje na jednom místě, kolik místa knihovna zabírá: **Volné místo** na každé jednotce, **Vlastní soubory aplikace**, **Vaše obrázky** podle složky a podle formátu a **Co lze získat zpět**. Měří se na pozadí a **Změřit znovu** změří vše nanovo.

## Okno a oznamovací oblast

**Při zavření okna** určuje, jestli aplikace má **Nechat běžet v oznamovací oblasti**, nebo **Ukončit**. **Spouštět s Windows v oznamovací oblasti** zůstane vypnuté, dokud ho nezapnete.

## Vzhled

**Motiv** může být **Papír**, **Grafit** nebo **Podle Windows**. **Rozestupy v mřížkách** mohou být **Volné** nebo **Těsné**: Těsné dá obrázky blíž k sobě, pod každým jen jeden řádek, a nic jiného nemění.

## Jazyk

**Jazyk aplikace** může být **Podle Windows**, **English** nebo **Čeština**. Změna se projeví hned. Viz [Volba jazyka](language.md).

## Soukromí

Tato část určuje, co se asistentovi nesmí nikdy poslat, podle složky a podle štítku. Najdete tu také **Seznam odeslaného**: kolik souborů dostal každý asistent a kolik bylo předáno každému rozšíření. Pod ním **Požadavky na internet** ukazují požadavky, které aplikace poslala za posledních 90 dní. Viz [Soukromí](privacy.md).

## Asistenti (MCP)

Tato část rozhoduje, jestli asistent, například Claude, smí pracovat s vaší knihovnou, co smí dělat a které z jeho nástrojů smí použít. Také vysvětluje, jak připojit program, a ukazuje **Poslední volání**. Dokud jsou asistenti zapnutí, má tato část v seznamu poznámku **Zapnuto**. Viz [Přístup asistenta ke knihovně](assistants.md).

## Rozšíření

Tato část obsahuje přepínače pro všechna rozšíření: **Rozšíření zapnuta**, **Připojovat se k tržišti**, **Nejnižší úroveň k instalaci** a **Hledat aktualizace rozšíření jednou denně**, které zůstane vypnuté, dokud ho nezapnete. **Zdroje** ukazují, kde se rozšíření hledají. Hledání, přidávání a správa rozšíření patří na kartu Rozšíření, kam vás zavede **Otevřít Rozšíření**. Viz [Používání rozšíření](extensions-in-use.md).

## Klávesnice

Tady je každá klávesa, na kterou aplikace reaguje, s polem pro hledání. Klávesou <kbd>?</kbd> uvidíte stejný seznam nad kteroukoli obrazovkou. Viz [Klávesové zkratky](keyboard.md).

## Aktualizace

Tato část ukazuje vaši verzi a kdy aplikace naposledy hledala novou. **Zkontrolovat aktualizace** se hned zeptá GitHubu a **Hledat aktualizace** určuje, jestli se ptá **Když požádám**, nebo **Jednou denně**. Nic o vaší knihovně se neposílá. Viz [Aktualizace aplikace](updates.md).

## O aplikaci a diagnostika

Tato část ukazuje verzi, kolik místa knihovna zabírá, a **Nedávné problémy**, tedy vše, co potřebuje hlášení chyby. **Kopírovat podrobnosti** zkopíruje stránku do schránky jako text. Nic se nikam neposílá.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Práce na pozadí a fronta](queue.md)
- [Soukromí](privacy.md)
