---
id: guide.window
title: Orientace v aplikaci
chapter: Začínáme
lead: Části okna, od řady karet nahoře po stavový řádek dole, kde najdete každý nástroj a každou klávesovou zkratku a jak aplikace po zavření okna běží dál v oznamovací oblasti.
version: 0.1.0
minutes: 4
screens: [boards 1, 33, 110, 138, 180]
translatedFrom: 43f7e8843e8f11e8e383809040fb87cf3637bc1a8f8d768c8e7a14d8a3716536
---

# Orientace v aplikaci

Okno má čtyři části: řadu karet nahoře, panel nástrojů, postranní panel vlevo a stavový řádek dole. Zbytek vyplňuje složka, kterou procházíte, nebo nástroj, se kterým pracujete.

![Okno s otevřenou složkou Armor: nahoře řada karet, pod ní panel nástrojů, vlevo postranní panel a dole stavový řádek.](../img/cs/window.png)

## Karty a panel nástrojů

V horní řadě okna jsou karty. Začíná logem aplikace; když na něj najedete ukazatelem myši, uvidíte název aplikace. Každá karta obsahuje složku, nebo nástroj, například **Kontrola** nebo **Nastavení**. Tlačítko za poslední kartou otevře **Nová karta** a totéž udělá <kbd>Ctrl</kbd>+<kbd>T</kbd>. <kbd>Ctrl</kbd>+<kbd>W</kbd> zavře aktuální kartu. Další možnosti, například **Připnout kartu**, najdete po kliknutí pravým tlačítkem na kartu. Když je otevřeno hodně karet, zúží se a pak se dají posouvat.

Tažením za prázdnou část řady za kartami okno přesunete a dvojitým kliknutím na ni okno maximalizujete nebo mu vrátíte původní velikost. Na pravém konci řady jsou tlačítka **Minimalizovat**, **Maximalizovat** a **Zavřít**. V maximalizovaném okně se z tlačítka **Maximalizovat** stane **Obnovit**. Když na něj najedete ukazatelem myši, můžete okno umístit do jednoho z rozložení, která Windows nabízí.

Hned před nimi je **Nástroje**, kde jsou všechny nástroje podle názvu, každý se svou klávesovou zkratkou: **Kontrola**, **Správce štítků**, **Duplikáty**, **Fronta**, **Protokol souborů**, **Nastavení** a další. Odtud se ke každému nástroji dostanete vždy, ať postranní panel ukazuje cokoli.

Pod kartami je panel nástrojů, který pracuje s otevřenou složkou:

- **Zpět**, **Vpřed** a **O složku výš**, pak cesta ke složce. Kliknutím na cestu můžete napsat jinou.
- Pole hledání, **Hledat v názvech, štítcích a textu**, na jeho konci **Tato složka**, **S podsložkami** nebo **Celá knihovna** a za ním hledání podle obrázku, barvy a velikosti.
- **Řadit podle**, **Filtr**, **Zobrazení**, **Možnosti zobrazení** a **Dlaždice**, které určují, jak se soubory zobrazují. **Další akce** nabízí **Nová složka** a **Importovat složku…**.
- Na konci **Nastavení** a **Nápověda**.

## Oddíly postranního panelu

Postranní panel ukazuje místa, kam se můžete přesunout. Jeho oddíly si můžete seřadit, jak chcete:

- **Připnuté**: složky a soubory, které jste připnuli.
- **Kolekce** a **Uložená zobrazení**: obrázky, které jste shromáždili, a hledání, která jste uložili.
- **K roztřídění**: co čeká na vaši odpověď, například navržené štítky nebo duplikáty. U každého řádku je počet.
- **Na obrázcích**: lidé nalezení podle obličeje a popisy obrázků.
- **Rozšíření**: otevře kartu Rozšíření; pod ním jsou karty, které přidávají vaše rozšíření.
- **Složky knihovny**: vaše knihovna a k tomu **Tento počítač** se všemi jednotkami.
- **Štítky v tomto zobrazení**, **Médium**, **Weby** a **Dávky**: štítky a zdroje souborů, na které se díváte. Stisknutím jednoho z nich ukážete jen tyto soubory.

Stisknutím nadpisu oddíl sbalíte. Po kliknutí pravým tlačítkem na nadpis se otevře jeho nabídka: **Posunout nahoru** a **Posunout dolů** oddíl přesunou a **Zobrazit skrytý oddíl** vrátí oddíl, který jste skryli. **Nastavení postranního panelu…** otevře nastavení postranního panelu, kde určíte i pořadí jeho řádků.

## Stavový řádek a fronta

Stavový řádek pod každou kartou ukazuje, kolik souborů má otevřená složka a kolik je jich vybráno. Vpravo má část pro každý druh práce na pozadí, která ukazuje, co se právě děje, například s modely nebo se soubory, které nešlo zpracovat. Stisknutím části otevřete **Fronta** právě u ní.

Dokud nějaká práce běží, ukazatel práce těsně před **Nástroje** ji shrnuje jedním řádkem, například **Náhledy: 1 200 z 8 400**, a vedle je **Pozastavit**. **Fronta** otevřete stisknutím ukazatele práce nebo klávesami <kbd>Ctrl</kbd>+<kbd>J</kbd>.

## Zavření okna a oznamovací oblast

Zavřením okna aplikace nekončí. Dál běží v oznamovací oblasti u hodin a práce na pozadí pokračuje. Když okno zavřete poprvé, aplikace se zeptá, co chcete: **Nechat běžet** okno schová a **Přesto ukončit** aplikaci tentokrát ukončí. Zaškrtnete-li **Příště se neptat**, vaše odpověď bude platit pokaždé.

![Otázka při prvním zavření okna: nechat aplikaci běžet v oznamovací oblasti, nebo ji ukončit.](../img/cs/tray-question.png)

Klikněte na ikonu aplikace v oznamovací oblasti pravým tlačítkem a otevře se její nabídka:

- **Otevřít smidja explorer** vrátí okno. Totéž udělá kliknutí na ikonu nebo nové spuštění aplikace.
- Pod ním řádek ukazuje, co práce dělá, například **Vše je aktuální**. Pokud některé soubory selhaly, **Zobrazit, co selhalo** otevře u nich **Fronta**.
- **Pozastavit práci na pozadí** práci pozastaví a **Pokračovat v práci na pozadí** ji znovu rozběhne.
- **Ukončit** aplikaci ukončí. Když běží kopírování nebo přesouvání, export, přidávání štítků z exportu nebo zápis souborů metadat, aplikace se nejdřív zeptá a ukáže, jak daleko práce je: **Nechat běžet**, nebo **Ukončit**.

Když na ikonu najedete ukazatelem myši, uvidíte týž stavový řádek. <kbd>Ctrl</kbd>+<kbd>Q</kbd> v okně aplikaci ukončí stejně jako **Ukončit**. Co udělá zavření okna a zda se aplikace spouští s Windows, zvolíte v **Nastavení** › **Okno a oznamovací oblast** volbami **Při zavření okna** a **Spouštět s Windows v oznamovací oblasti**.

## Nápověda a klávesy

**Nápověda** na konci panelu nástrojů nabízí **Uživatelská příručka**, **Klávesové zkratky**, **Co je nového v této verzi** a **O aplikaci a diagnostika**. <kbd>F1</kbd> kdekoli otevře příručku u článku k obrazovce, na které jste. <kbd>?</kbd> ukáže nad obrazovkou, na které jste, všechny klávesové zkratky, na které aplikace reaguje; viz [Klávesové zkratky](keyboard.md).

Když najedete ukazatelem myši na tlačítko, uvidíte, co dělá, a jeho klávesovou zkratku.

```keys
Ctrl T: Nová karta
Ctrl W: Zavřít kartu
Ctrl Tab: Další karta
F1: Článek k obrazovce, na které jste byli
?: Klávesnice
```

## Related

- [Složky, karty a postranní panel](browsing.md)
- [Klávesové zkratky](keyboard.md)
- [Práce na pozadí a fronta](queue.md)
