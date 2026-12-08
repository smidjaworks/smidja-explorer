---
id: guide.installing
title: Instalace aplikace
chapter: Začínáme
lead: Stáhněte instalátor nebo přenosný zip, ověřte, že jde o zveřejněný soubor, a nainstalujte aplikaci jen pro sebe, bez oprávnění správce.
version: 0.1.0
minutes: 4
screens: [board 121, board 145]
translatedFrom: 0639ec76e854aa936f077a3eaa8c8ac05132b9485eb15760ee938673e19bb1e8
---

# Instalace aplikace

Aplikace běží ve Windows 11, 64bitových. Dostanete ji dvojím způsobem: jako instalátor, který ji přidá do nabídky Start a později ji umí aktualizovat, nebo jako přenosný zip, který spustíte z libovolné složky. Obojí obsahuje stejný program. Ani jedno nemění vaše obrázky a ani jedno nepotřebuje správce.

## Stáhněte a ověřte soubor

1. Otevřete na webu stránku Stáhnout.
2. Zvolte „Stáhnout instalátor“, nebo „Přenosný zip“.
3. U každého souboru je jeho kontrolní součet SHA-256. Soubor ověříte tak, že otevřete PowerShell ve složce Stažené soubory a napíšete `Get-FileHash` a název souboru.
4. Porovnejte dlouhý kód, který vypíše, s kódem na stránce. Musí se shodovat písmeno po písmenu.

Pokud se liší, soubor se cestou poškodil nebo změnil. Smažte ho a stáhněte znovu.

> **Note**
> K instalaci ani procházení grafickou kartu nepotřebujete. Karta NVIDIA je potřeba jen pro modely: navržené štítky, hledání podobných, skupiny podobných obrázků, hledání podle významu a popisy. Víc v článku [Modely a balíček GPU](models.md).

## Projděte přes SmartScreen

Instalátor zatím není podepsaný, a tak Windows při prvním spuštění ukáže „Systém Windows ochránil váš počítač“.

1. Stiskněte „Další informace“.
2. Zkontrolujte, že vydavatel je uveden jako neznámý a že název souboru je ten, který jste stáhli.
3. Stiskněte „Přesto spustit“.

Windows se takto ptá jen u souboru, který nezná. Že jde o zveřejněný soubor, vám řekne právě kontrolní součet ověřený předem.

## Zvolte složku a součásti

Instalátor nainstaluje aplikaci jen pro vás. Zeptá se na tři věci.

1. Složka programu. Výchozí je `Programs\smidja explorer` ve vaší vlastní složce AppData. Knihovna tu není: má vlastní datovou složku. Modely, které později stáhnete, se uloží do složky `models` zde, pokud v aplikaci nezvolíte jinou.
2. Součásti. „Zástupce v nabídce Start“ se přidá vždy: přes něj se najde i odinstalace. „Zástupce na ploše“ a „Spouštět s Windows, v oznamovací oblasti“ jsou vypnuté, dokud je nezaškrtnete. „rl, příkazový řádek, v proměnné PATH pro vás“ je zaškrtnuté; slouží pro `rl` a asistenty.
3. Poslední stránka. „Spustit smidja explorer hned“ aplikaci rovnou otevře.

Spouštění s Windows změníte později v **Nastavení** › **Okno a oznamovací oblast**.

## Nainstalujte přes starší verzi

Spusťte nový instalátor stejně jako poprvé. Najde nainstalovanou verzi, nahradí ji ve stejné složce a vaše volby ponechá. Pokud aplikace běží, třeba jen v oznamovací oblasti, instalátor ji požádá o zavření: aplikace dokončí, co právě zapisuje, a ukončí se. Knihovna se zkopíruje dřív, než ji nová verze při příštím spuštění aktualizuje.

Verze z doby, než se aplikace jmenovala smidja explorer, s názvem Reference library, se aktualizuje stejně. Zůstane ve své složce i s vašimi modely a její zástupci a spouštění s Windows dostanou nový název.

Instalátor starší než nainstalovaná verze skončí a nic nezmění.

## Spusťte místo toho přenosný zip

1. Rozbalte zip do libovolné složky, do které můžete zapisovat, třeba na USB disku.
2. Otevřete v ní `smidja-explorer.exe`.

Přenosná kopie funguje stejně jako nainstalovaná, se dvěma rozdíly. Nemá zástupce v nabídce Start ani odinstalaci: odeberete ji smazáním její složky. A nikdy nemění vlastní soubory: když vyjde nová verze, otevře stránku vydání, odkud ji stáhnete.

## Related

- [První spuštění](first-start.md)
- [Aktualizace aplikace](updates.md)
- [Odinstalace](uninstalling.md)
