---
id: guide.library-copies
title: Kopie knihovny
chapter: Bezpečí vašich dat
lead: Vaše štítky, odpovědi, kolekce a poznámky jsou uložené v jednom souboru a aplikace ho na pozadí kopíruje. Ke kopii se můžete vrátit při příštím spuštění, a to z aplikace i z příkazového řádku.
version: 0.1.0
minutes: 4
screens: [board 122]
translatedFrom: a1df53a623139306941c3800f8e03edf7bfda8d515c122c32eca67f45759ec58
---

# Kopie knihovny

Vše, co aplikaci řeknete, tedy štítky, odpovědi na návrhy, kolekce a poznámky, je uložené v jednom souboru v datové složce, `library.db`. Aplikace tento soubor podle plánu kopíruje, takže když se něco pokazí, můžete se vrátit. Vaše obrázky v kopiích nejsou; zůstávají, kde jsou.

## Nastavte, jak často se kopie vytvářejí

1. Otevřete **Nastavení** a zvolte **Zálohy a přenos**.
2. V části **Kopie knihovny** zvolte u **Kopírovat knihovnu**, jak často: **Každý den**, **Každý týden**, **Každý měsíc** nebo **Vypnuto**.
3. Nastavte počet **Ponechané kopie**. Když vznikne nová kopie, nejstarší se odstraní.

Kopie se vytvoří, jen když soubor projde rychlou kontrolou, takže poškozená kopie nikdy nevytlačí zdravou. Pokud byl počítač v době kopie vypnutý, aplikace ji dožene pár minut po dalším spuštění. Dokud je práce na pozadí pozastavena, kopie čeká. Před velkou změnou, třeba rozsáhlým importem, stiskněte **Vytvořit kopii hned**.

Bez ohledu na toto nastavení si aplikace ponechává i poslední 3 kopie vytvořené před aktualizací databáze.

## Uchovávejte kopie na jiném disku

Kopie jsou v datové složce vedle knihovny, takže když tento disk selže, přijdete i o ně. Bezpečnější je mít je na jiném disku.

1. U položky **Složka kopií** stiskněte **Zvolit složku…**.
2. Vyberte složku mimo datovou složku a mimo složky knihovny.

Nové kopie se od té chvíle ukládají tam. Už vytvořené zůstanou, kde jsou, a **Obnovit z kopie…** nabízí obojí. Ve složce, kterou jste zvolili, aplikace odstraňuje jen kopie, které sama vytvořila, takže vaše vlastní soubory jsou tam v bezpečí. Odinstalace aplikace nechá složku i kopie v ní na místě.

Pokud disk ve chvíli, kdy je kopie na řadě, není připojený, stránka nastavení to řekne a aplikace kopii vytvoří, jakmile bude disk zpět. Tlačítkem **Nechávat je v datové složce** se vrátíte k původnímu stavu.

Aplikace si složku pamatuje, i když se soubor knihovny ztratí. Když přijdete o celou datovou složku, spusťte aplikaci, zvolte zde znovu stejnou složku a stiskněte **Obnovit z kopie…**.

## Obnovte knihovnu z kopie

1. Stiskněte **Obnovit z kopie…**.
2. Vyberte kopii, ke které se chcete vrátit. U každé uvidíte, kdy vznikla, její druh a velikost.
3. Stiskněte **Restartovat a obnovit**, nebo **Raději obnovit při příštím spuštění**.

![Obnovení knihovny z kopie: kopie od nejnovější a co ve zvolené není.](../img/cs/library-copies.png)

Při příštím spuštění aplikace kopii zkontroluje a pak ji použije místo vaší současné knihovny. Knihovna v původním stavu zůstane vedle ní jako **Knihovna před obnovením**, takže i obnovení lze vrátit stejným způsobem.

> **Caution: co jste udělali potom, v kopii není**
> Štítky, odpovědi, kolekce a poznámky z doby po vzniku kopie v ní nejsou. Soubory přidané od té doby najde další procházení znovu, ale bez jejich štítků.

Dokud obnovení čeká na příští spuštění, sekce vás na to upozorní a nabídne **Restartovat hned** a **Zrušit obnovení**.

## Když kopii nelze použít

Pokud kopie při spuštění neprojde kontrolou, knihovna se nezmění. Úvodní okno nabídne **Otevřít knihovnu v původním stavu** nebo **Vybrat jinou kopii**.

Pokud je poškozený samotný soubor knihovny, úvodní okno řekne **Soubor knihovny je poškozený** a nabídne, jak dál, například **Použít kopii**, **Přidat z exportu** nebo **Založit novou knihovnu**. Nic se neodstraní; poškozený soubor zůstane v datové složce.

## Obnovte knihovnu z příkazového řádku

Když se aplikace vůbec nespustí, můžete kopii pro příští spuštění vybrat pomocí `smidja`. Funguje, i když aplikace neběží.

1. Otevřete příkazový řádek nebo PowerShell.
2. Napište `smidja restore --list` a uvidíte kopie, u každé čas vzniku a druh.
3. Napište `smidja restore` a čas kopie, například `smidja restore 2026-12-03T09:12`.
4. Spusťte aplikaci. Obnovení proběhne při spuštění.

`smidja restore --cancel` čekající obnovení zruší. Když aplikace běží, `smidja restore` předá požadavek jí a aplikace obnovení hned ukáže.

## Related

- [Vrátit zpět a znovu](undo.md)
- [Příkazový řádek smidja](command-line.md)
- [Export a import](export.md)
