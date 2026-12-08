---
id: guide.window
title: Orientace v aplikaci
chapter: Začínáme
lead: Části okna, od řady karet nahoře po stavový řádek dole, kde najdete každý nástroj a každou klávesu, a aplikace v oznamovací oblasti, když je okno zavřené.
version: 0.1.0
minutes: 4
screens: [boards 1, 33, 110, 138, 180]
translatedFrom: 6d6b2efaa542f842ed7fd28db2f7de030bbe377192be4d627252ba0563003c45
---

# Orientace v aplikaci

Okno má čtyři části: řadu karet nahoře, panel nástrojů, postranní panel vlevo a stavový řádek dole. Zbytek vyplňuje procházená složka nebo nástroj, se kterým pracujete.

![Okno s otevřenou složkou Armor: nahoře řada karet, pod ní panel nástrojů, vlevo postranní panel a dole stavový řádek.](../img/cs/window.png)

## Karty a panel nástrojů

Horní řada okna nese karty. Začíná znakem aplikace; když nad něj podržíte ukazatel myši, uvidíte název aplikace. Každá karta obsahuje složku, nebo nástroj, například **Kontrola** nebo **Nastavení**. Tlačítko za poslední kartou otevře **Nová karta**; totéž udělá <kbd>Ctrl</kbd>+<kbd>T</kbd>. <kbd>Ctrl</kbd>+<kbd>W</kbd> zavře kartu, na které jste. Další možnosti, například **Připnout kartu**, najdete po kliknutí pravým tlačítkem na kartu. Když je otevřeno mnoho karet, zúží se a pak se dají posouvat.

Tažením za prázdnou část řady za kartami okno přesunete a dvojitým kliknutím na ni okno maximalizujete nebo mu vrátíte původní velikost. Na pravém konci řady jsou tlačítka **Minimalizovat**, **Maximalizovat** a **Zavřít**; v maximalizovaném okně se z tlačítka **Maximalizovat** stane **Obnovit**. Když nad ním podržíte ukazatel myši, můžete okno umístit do jednoho z rozložení, která Windows nabízí.

Před nimi je **Nástroje**, které otevře každý nástroj podle názvu, i s jeho klávesou: **Kontrola**, **Správce štítků**, **Duplikáty**, **Fronta**, **Protokol souborů**, **Nastavení** a další. Je to cesta ke každému nástroji, ať postranní panel ukazuje cokoli.

Pod kartami je panel nástrojů, který pracuje s otevřenou složkou:

- **Zpět**, **Vpřed** a **O složku výš**, pak cesta ke složce. Kliknutím na cestu můžete napsat jinou.
- Pole hledání, **Hledat v názvech, štítcích a textu**, na jeho konci **Tato složka** nebo **S podsložkami** a hledání podle obrázku, barvy a velikosti.
- **Řadit podle**, **Filtr**, **Zobrazení**, **Možnosti zobrazení** a **Dlaždice**: jak se soubory zobrazují. **Další akce** nabízí **Nová složka** a **Importovat složku…**.
- Na konci **Nastavení**.

## Oddíly postranního panelu

Postranní panel ukazuje, kam se můžete přesunout. Jeho oddíly, které si můžete seřadit po svém:

- **Připnuté**: složky a soubory, které jste připnuli.
- **Kolekce** a **Uložená zobrazení**: obrázky, které jste shromáždili, a hledání, která jste uložili.
- **K roztřídění**: co čeká na vaši odpověď, například navržené štítky nebo duplikáty. U každého řádku je počet.
- **Na obrázcích**: lidé nalezení podle obličeje.
- **Složky knihovny**: vaše knihovna, a **Tento počítač**, všechny jednotky.
- **Štítky v tomto zobrazení**, **Médium**, **Weby** a **Dávky**: štítky a zdroje souborů, které vidíte. Stisknutím jednoho ukážete jen tyto soubory.

Stisknutím nadpisu oddíl sbalíte. Po kliknutí pravým tlačítkem na nadpis se otevře jeho nabídka: **Posunout nahoru** a **Posunout dolů** oddíl přesunou a **Zobrazit skrytý oddíl** vrátí oddíl, který jste skryli. **Nastavení postranního panelu…** otevře nastavení postranního panelu, kde určíte i pořadí jeho řádků.

## Stavový řádek a fronta

Stavový řádek pod každou kartou říká, kolik souborů má otevřená složka a kolik je jich vybráno. Vpravo má část pro každý druh práce na pozadí a ta říká, co se právě děje, například s modely nebo se soubory, které nešlo zpracovat. Stisknutím části otevřete **Fronta** právě u ní.

Ukazatel práce před **Nástroje** říká totéž jedním řádkem, dokud nějaká práce běží, například **Náhledy: 1 200 z 8 400**, a vedle je **Pozastavit**. Stisknutím ukazatele práce otevřete **Fronta**, stejně jako klávesou <kbd>Ctrl</kbd>+<kbd>J</kbd>.

## Zavření okna a oznamovací oblast

Zavřením okna aplikace nekončí: dál běží v oznamovací oblasti u hodin a práce na pozadí pokračuje. Když okno zavřete poprvé, aplikace se zeptá: **Nechat běžet** okno schová, **Přesto ukončit** aplikaci tentokrát ukončí. Zaškrtnete-li **Příště se neptat**, odpověď platí pro každé zavření.

![Otázka při prvním zavření okna: nechat aplikaci běžet v oznamovací oblasti, nebo ji ukončit.](../img/cs/tray-question.png)

Klikněte na ikonu aplikace v oznamovací oblasti pravým tlačítkem a otevře se její nabídka:

- **Otevřít smidja explorer** vrátí okno; totéž udělá kliknutí na ikonu nebo nové spuštění aplikace.
- Pod ním řádek říká, co práce dělá, například **Vše je aktuální**, a když soubory selhaly, **Zobrazit, co selhalo** otevře u nich **Fronta**.
- **Pozastavit práci na pozadí** práci pozastaví a **Pokračovat v práci na pozadí** ji znovu rozběhne.
- **Ukončit** aplikaci ukončí. Když běží kopírování nebo přesouvání, export nebo přidávání z exportu, aplikace se nejdřív zeptá a řekne, jak daleko práce je: **Nechat běžet**, nebo **Ukončit**.

Když nad ikonu najedete ukazatelem myši, uvidíte týž řádek. <kbd>Ctrl</kbd>+<kbd>Q</kbd> v okně ukončí aplikaci jako **Ukončit**. Co zavření okna udělá a zda se aplikace spouští s Windows, nastavíte v **Nastavení** › **Okno a oznamovací oblast**: **Při zavření okna** a **Spouštět s Windows v oznamovací oblasti**.

## Nápověda a klávesy

Stiskněte kdekoli <kbd>?</kbd> nebo <kbd>F1</kbd> a uvidíte všechny klávesy, na které aplikace reaguje, nad obrazovkou, na které jste. Do pole **Najít klávesovou zkratku** napište, co chcete udělat, nebo klávesu. <kbd>Esc</kbd> nápovědu zavře. Totéž otevře **Klávesové zkratky** na konci nabídky **Nástroje**.

Když podržíte ukazatel myši nad tlačítkem, uvidíte, co dělá, a jeho klávesu.

```keys
Ctrl T: Nová karta
Ctrl W: Zavřít kartu
Ctrl Tab: Další karta
F1: Klávesnice
```

## Related

- [Složky, karty a postranní panel](browsing.md)
- [Klávesové zkratky](keyboard.md)
- [Práce na pozadí a fronta](queue.md)
