---
id: guide.updates
title: Aktualizace aplikace
chapter: O aplikaci
lead: Aplikace hledá novější verzi, když o to požádáte, nebo jednou denně, pokud chcete, a nainstaluje ji, až když dvakrát souhlasíte. Vaše knihovna zůstane, jak je.
version: 0.1.0
minutes: 3
screens: [board 120]
translatedFrom: 33a936b4d291dfe98f61b027f2135f77c3eef6cd4e9e268766733a7e51073e5f
---

# Aktualizace aplikace

Nové verze aplikace vycházejí na GitHubu. Aplikace se GitHubu ptá jen na vydání této aplikace a nic o vaší knihovně se neodesílá. Každou kontrolu najdete v **Nastavení**, v části **Soukromí**, pod **Požadavky na internet**.

## Zkontrolujte aktualizace

1. Otevřete **Nastavení** a zvolte **Aktualizace**.
2. Stiskněte **Zkontrolovat aktualizace**.

Řádek vedle čísla verze řekne, co aplikace našla, například **K dispozici je verze 0.2.0.**, nebo že už máte nejnovější verzi.

Chcete-li, aby aplikace hledala sama, nastavte **Hledat aktualizace** na **Jednou denně**. Výchozí je **Když požádám**. Když se objeví novější verze, oznámí vám to stavový řádek dole; stisknutím si novou verzi zobrazíte.

## Přečtěte si, co je nového

Okno nové verze ukazuje její číslo, kdy vyšla a jak velké je stahování, a pod tím **Co je nového** s poznámkami samotného vydání.

Teď se vám to nehodí? Stiskněte **Později** a stavový řádek ji bude dál nabízet. **Přeskočit tuto verzi** přestane tuto verzi nabízet, novější se ale nabídne zase. **Otevřít stránku vydání** otevře vydání na GitHubu ve vašem prohlížeči.

Po aktualizaci aplikace oznámí **Aktualizováno na verzi 0.2.0**. Stisknutím **Co je nového** v tomto oznámení si přečtete poznámky dané verze.

## Nainstalujte ji

1. Stiskněte **Nainstalovat**. Aplikace na pozadí stáhne instalační program a zkontroluje ho podle podepsaného seznamu vydání.
2. Až bude připravený, zeptá se vás druhé okno znovu. Stiskněte **Restartovat a nainstalovat**.

Aplikace se zavře, nainstaluje novou verzi a znovu se spustí, což trvá asi minutu. Pokud nová verze musí převést knihovnu na novou podobu, nejdřív uloží její kopii. Práce na pozadí po restartu znovu naběhne.

Pokud teď nechcete přestat pracovat, stiskněte **Teď ne**, nebo **Nainstalovat při ukončení aplikace** a aktualizace se nainstaluje, až aplikaci příště ukončíte. Dokud běží export, import, kopírování nebo přesun, zápis souborů metadat nebo kopie knihovny, **Restartovat a nainstalovat** počká, až skončí.

> **Note**
> Pokud aplikaci spouštíte z přenosného ZIPu, neinstaluje se. Okno místo toho nabídne **Otevřít stránku vydání**, kde najdete nový ZIP, a složku nahradíte sami.

## Když se aktualizace nepovede

Když se aktualizace nepodaří, nic neztratíte. Zůstane stará verze a vaše knihovna je přesně taková, jaká byla.

- Pokud se stahování zastavilo nebo neprošlo kontrolou, stiskněte v části **Aktualizace** **Zkusit znovu** nebo **Pokračovat**. Stažený soubor, který neprošel kontrolou, se nikdy nenainstaluje.
- Pokud instalační program nedoběhl, aplikace se spustí jako dřív a řekne proč, třeba že jeho soubory držel jiný program. Později stiskněte **Nainstalovat** znovu.
- Pokud nebyl GitHub dostupný, zkontrolujte připojení nebo to zkuste později.

Co bylo spuštěno, zaznamenává protokol v datové složce.

## Related

- [Instalace aplikace](installing.md)
- [Kopie knihovny](library-copies.md)
- [Co je nového](whats-new.md)
