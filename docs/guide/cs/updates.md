---
id: guide.updates
title: Aktualizace aplikace
chapter: O aplikaci
lead: Aplikace hledá novější verzi, když o to požádáte, nebo jednou denně, pokud to zvolíte, a nainstaluje ji, až když dvakrát souhlasíte. Knihovna zůstane, jak je.
version: 0.1.0
minutes: 3
screens: [board 120]
translatedFrom: 3c3238ae454425a051a900afc969971d91e0a04d52295e734e2fdd861745bcb1
---

# Aktualizace aplikace

Nové verze aplikace vycházejí na GitHubu. Aplikace se GitHubu ptá jen na vydání této aplikace; nic o vaší knihovně se neodesílá. Každou kontrolu najdete v **Nastavení**, v části **Soukromí**, pod **Požadavky na internet**.

## Zkontrolujte aktualizace

1. Otevřete **Nastavení** a zvolte **O aplikaci a diagnostika**.
2. V části **Aktualizace** stiskněte **Zkontrolovat aktualizace**.

Řádek vedle verze řekne, co aplikace našla, například **K dispozici je verze 0.2.0.**, nebo že máte nejnovější verzi.

Chcete-li, aby aplikace hledala sama, nastavte **Hledat aktualizace** na **Jednou denně**. Výchozí je **Když požádám**. Když se najde novější verze, oznámí to stavový řádek dole; stisknutím si ji zobrazíte.

## Přečtěte si, co je nového

Okno nové verze ukazuje její číslo, kdy vyšla a velikost stahování, pod tím **Co je nového**: poznámky samotného vydání.

Teď se vám nehodí? Stiskněte **Později** a stavový řádek ji bude dál nabízet. **Přeskočit tuto verzi** přestane tuto verzi nabízet; novější se nabídne zase. **Otevřít stránku vydání** ukáže vydání na GitHubu ve vašem prohlížeči.

Po aktualizaci aplikace oznámí **Aktualizováno na verzi 0.2.0**; stisknutím **Co je nového** v tomto oznámení si přečtete poznámky dané verze.

## Nainstalujte ji

1. Stiskněte **Nainstalovat**. Aplikace na pozadí stáhne instalační program a zkontroluje ho podle podepsaného seznamu vydání.
2. Až bude připravený, zeptá se druhé okno znovu. Stiskněte **Restartovat a nainstalovat**.

Aplikace se zavře, nainstaluje novou verzi a znovu se spustí, asi za minutu. Než nová verze poprvé otevře knihovnu, zkopíruje ji. Práce na pozadí po restartu pokračuje.

Pokud teď nechcete přestat pracovat, stiskněte **Teď ne**, nebo **Nainstalovat při ukončení aplikace**, a aktualizace se nainstaluje, až aplikaci příště ukončíte. Dokud probíhá export, import, kopírování nebo přesun nebo kopie knihovny, **Restartovat a nainstalovat** čeká, až skončí.

> **Note**
> Kopie spuštěná z přenosného ZIPu se neinstaluje: okno nabídne **Otevřít stránku vydání**, kde je nový ZIP, a složku nahradíte ručně.

## Když se aktualizace nepovede

Když se aktualizace nenainstaluje, nic vašeho se neztratí: zůstane stará verze a knihovna je taková, jaká byla.

- Stahování se zastavilo nebo neprošlo kontrolou: v části **Aktualizace** stiskněte **Zkusit znovu** nebo **Pokračovat**. Stažený soubor, který neprošel kontrolou, se nikdy nenainstaluje.
- Instalační program nedoběhl: aplikace se spustí jako dřív a řekne proč, třeba když jeho soubory držel jiný program. Později stiskněte **Nainstalovat** znovu.
- GitHub nebyl dostupný: zkontrolujte připojení, nebo to zkuste později.

Co bylo spuštěno, uvádí protokol v datové složce.

## Related

- [Instalace aplikace](installing.md)
- [Kopie knihovny](library-copies.md)
- [Co je nového](whats-new.md)
