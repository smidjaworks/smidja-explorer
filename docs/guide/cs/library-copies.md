---
id: guide.library-copies
title: Kopie knihovny
chapter: Bezpečí vašich dat
lead: Vaše štítky, odpovědi, kolekce a poznámky jsou v jednom souboru a aplikace ho na pozadí kopíruje. Ke kopii se můžete vrátit při příštím spuštění, z aplikace i z příkazového řádku.
version: 0.1.0
minutes: 4
screens: [board 122]
translatedFrom: 80acd4cc5fb0f4f92eea831382f526127141b1a9d10182d9862cf59a6655211b
---

# Kopie knihovny

Vše, co aplikaci řeknete, tedy štítky, odpovědi na návrhy, kolekce a poznámky, je v jednom souboru v datové složce, `library.db`. Aplikace ho podle plánu kopíruje, takže špatný den se dá vzít zpět. Vaše obrázky v kopiích nejsou; zůstávají, kde jsou.

## Nastavte, jak často se kopie vytvářejí

1. Otevřete **Nastavení** a zvolte **Data a náhledy**.
2. V části **Kopie knihovny** zvolte u **Kopírovat knihovnu**, jak často: **Každý den**, **Každý týden**, **Každý měsíc** nebo **Vypnuto**.
3. Nastavte počet **Ponechané kopie**. Při vytvoření nové se nejstarší odstraní.

Kopie se vytvoří, jen když soubor projde rychlou kontrolou, takže poškozená kopie nikdy nevytlačí zdravou. Počítač, který byl vypnutý, kopii dožene pár minut po dalším spuštění, a dokud je práce na pozadí pozastavena, kopie čeká. Před velkou změnou, třeba rozsáhlým importem, stiskněte **Vytvořit kopii hned**.

Bez ohledu na toto nastavení si aplikace ponechává i poslední 3 kopie vytvořené před aktualizací databáze.

## Obnovte knihovnu z kopie

1. Stiskněte **Obnovit z kopie…**.
2. Vyberte kopii, ke které se chcete vrátit. U každé je, kdy vznikla, její druh a velikost.
3. Stiskněte **Restartovat a obnovit**, nebo **Raději obnovit při příštím spuštění**.

![Obnovení knihovny z kopie: kopie od nejnovější a co ve zvolené není.](../img/cs/library-copies.png)

Při příštím spuštění se kopie zkontroluje a pak se použije místo knihovny v současném stavu. Knihovna v původním stavu zůstane vedle ní jako **Knihovna před obnovením**, takže i obnovení lze vrátit stejným způsobem.

> **Caution: co jste udělali potom, v kopii není**
> Štítky, odpovědi, kolekce a poznámky z doby po vzniku kopie v ní nejsou. Soubory přidané od té doby najde další procházení znovu, ale bez štítků.

Dokud obnovení čeká na příští spuštění, sekce to říká a nabízí **Restartovat hned** a **Zrušit obnovení**.

## Když kopii nelze použít

Pokud kopie při spuštění neprojde kontrolou, knihovna se nezmění. Úvodní okno nabídne **Otevřít knihovnu v původním stavu** nebo **Vybrat jinou kopii**.

Pokud je poškozený samotný soubor knihovny, úvodní okno řekne **Soubor knihovny je poškozený** a nabídne, jak dál, například **Použít kopii**, **Přidat z exportu** nebo **Založit novou knihovnu**. Nic se neodstraní: poškozený soubor zůstane v datové složce.

## Obnovte knihovnu z příkazového řádku

Když se aplikace vůbec nespustí, `rl` umí i tak vybrat kopii pro příští spuštění. Funguje i bez aplikace.

1. Otevřete příkazový řádek nebo PowerShell.
2. Napište `rl restore --list`; uvidíte kopie, u každé, kdy vznikla, a její druh.
3. Napište `rl restore` a čas kopie, například `rl restore 2026-12-03T09:12`.
4. Spusťte aplikaci. Obnovení proběhne při spuštění.

`rl restore --cancel` čekající obnovení zruší. Když aplikace běží, `rl restore` se zeptá jí a aplikace obnovení ukáže hned.

## Related

- [Vrátit zpět a znovu](undo.md)
- [Příkazový řádek rl](rl.md)
- [Export a import](export.md)
