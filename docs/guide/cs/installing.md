---
id: guide.installing
title: Instalace aplikace
chapter: Začínáme
lead: Stáhněte instalátor nebo přenosný zip, ověřte, že jde o soubor, který byl zveřejněn, a nainstalujte aplikaci jen pro sebe, bez oprávnění správce.
version: 0.1.0
minutes: 4
screens: [board 121, board 145]
translatedFrom: 012aa83bcd43c8c9a0849ce84aa99bfc381c542559a6a5c40de5d0aa4b531b30
---

# Instalace aplikace

Aplikace běží v 64bitových Windows 11. Dostanete ji ve dvou podobách: jako instalátor, který ji přidá do nabídky Start a později ji umí aktualizovat, nebo jako přenosný zip, který spustíte z libovolné složky. Obě obsahují stejný program. Ani jedna nemění vaše obrázky a ani jedna nepotřebuje správce.

## Zjistěte, co na vašem počítači poběží

Nejste si jistí, jestli vaše grafická karta stačí? Malý skript to ověří ještě před instalací. Vypíše funkce aplikace v tabulce: co na vašem počítači funguje, co ne a proč. Jen čte: nic nemění, nic neodesílá a nepotřebuje správce.

1. Otevřete na GitHubu [check-system.ps1](https://github.com/smidjaworks/smidja-explorer/blob/main/scripts/check-system.ps1) a stiskněte „Download raw file“.
2. Otevřete PowerShell ve složce Stažené soubory.
3. Napište `powershell -ExecutionPolicy Bypass -File .\check-system.ps1` a stiskněte <kbd>Enter</kbd>.

Skript je jen v angličtině. Kolik paměti karty model potřebuje, je odhad, a tak u malé karty píše „May not fit“ (nemusí se vejít), a ne rovnou ne.

## Stáhněte a ověřte soubor

1. Otevřete na webu stránku Stáhnout.
2. Zvolte „Stáhnout instalátor“, nebo „Přenosný zip“, pokud chcete zip.
3. U každého souboru je jeho kontrolní součet SHA-256. Svou kopii ověříte tak, že otevřete PowerShell ve složce Stažené soubory a napíšete `Get-FileHash` a za ním název souboru.
4. Porovnejte dlouhý kód, který vypíše, s kódem na stránce. Musí se shodovat přesně, znak po znaku.

Pokud se neshodují, soubor se cestou poškodil nebo změnil. Smažte ho a stáhněte znovu.

> **Note**
> K instalaci aplikace ani k procházení obrázků grafickou kartu nepotřebujete. Karta NVIDIA je potřeba jen pro modely: navržené štítky, hledání podobných podle obsahu, skupiny podobných obrázků, obličeje, hledání podle významu a popisy. Víc najdete v článku [Modely a balíček GPU](models.md).

## Projděte přes SmartScreen

Instalátor zatím není podepsaný, a tak Windows při prvním spuštění ukáže „Systém Windows ochránil váš počítač“.

1. Stiskněte „Další informace“.
2. Zkontrolujte, že vydavatel je uveden jako neznámý a že název souboru je ten, který jste stáhli.
3. Stiskněte „Přesto spustit“.

Windows se takto ptají jen u souborů, které nepoznají. Že jde o zveřejněný soubor, vám řekne kontrolní součet, který jste porovnali předtím.

## Zvolte složku a součásti

Instalátor nainstaluje aplikaci jen pro váš uživatelský účet a zeptá se na tři věci.

1. Složka programu. Výchozí je `Programs\smidja explorer` ve vaší vlastní složce AppData. Knihovna se tu neukládá; má vlastní datovou složku. Modely, které později stáhnete, se uloží do složky `models` zde, pokud v aplikaci nezvolíte jinou.
2. Součásti. „Zástupce v nabídce Start“ se přidá vždy, protože přes něj najdete i odinstalaci. „Zástupce na ploše“ a „Spouštět s Windows, v oznamovací oblasti“ jsou vypnuté, dokud je nezaškrtnete. „smidja, příkazový řádek, v proměnné PATH pro vás“ je zaškrtnuté; slouží pro `smidja` a pro asistenty.
3. Poslední stránka. „Spustit smidja explorer hned“ aplikaci rovnou otevře.

Zda se aplikace spouští s Windows, změníte později v **Nastavení** › **Okno a oznamovací oblast**.

## Nainstalujte přes starší verzi

Spusťte nový instalátor stejně jako poprvé. Najde nainstalovanou verzi, nahradí ji ve stejné složce a vaše volby ponechá. Pokud aplikace běží, i kdyby jen v oznamovací oblasti, instalátor ji požádá o zavření; aplikace dokončí, co právě zapisuje, a pak se ukončí. Knihovna se zazálohuje dřív, než ji nová verze aktualizuje, a to při příštím spuštění aplikace.

Verze z doby, kdy se aplikace ještě nejmenovala smidja explorer, ale Reference library, se aktualizuje stejně. Zůstane ve své složce i s vašimi modely a její zástupci i položka spouštění s Windows dostanou nový název.

Pokud spustíte instalátor starší než verze, kterou už máte, skončí a nic nezmění.

## Spusťte místo toho přenosný zip

1. Rozbalte zip do libovolné složky, do které můžete zapisovat, třeba na USB disku.
2. Otevřete v ní `smidja-explorer.exe`.

Přenosná kopie funguje stejně jako nainstalovaná, se dvěma rozdíly. Nemá zástupce v nabídce Start ani odinstalaci, takže ji odeberete prostě smazáním její složky; knihovna zůstane ve své datové složce. A nikdy nemění vlastní soubory: když vyjde nová verze, otevře stránku vydání, abyste si ji stáhli sami.

## Related

- [První spuštění](first-start.md)
- [Aktualizace aplikace](updates.md)
- [Odinstalace](uninstalling.md)
