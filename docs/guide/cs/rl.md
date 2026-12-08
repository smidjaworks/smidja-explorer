---
id: guide.rl
title: Příkazový řádek rl
chapter: Pro pokročilé
lead: Pomocí rl vypíšete, najdete a označíte štítky obrázky ve své knihovně z terminálu nebo ze skriptu. Když se aplikace nespustí, vyberete s ním kopii knihovny k obnovení.
version: 0.1.0
minutes: 4
screens: []
translatedFrom: b094865f593524a23ee0c713651c5154e9ebafe37c9766c00a2285cc0c24efba
---

# Příkazový řádek rl

Program `rl.exe` leží vedle aplikace. Na to, co napíšete, se ptá běžící aplikace, takže vidí stejnou knihovnu, štítky i hledání jako okno. Pokud aplikace neběží, `rl` ji nejdřív spustí v oznamovací oblasti. Příkazy patří vám: přepínače v části **Asistenti (MCP)** v nastavení se na ně nevztahují, jen na `rl mcp`.

## Přidejte rl do proměnné PATH

Instalátor nabízí jako jednu ze součástí rl, příkazový řádek, v proměnné PATH pro vás. Nechte ji zaškrtnutou a každý nový terminál `rl` najde.

Pokud používáte přenosný ZIP, nebo jste tuto součást vynechali, zadávejte celou cestu k `rl.exe` ve složce aplikace, nebo tuto složku přidejte do proměnné PATH v nastavení proměnných prostředí ve Windows.

1. Otevřete nový terminál, například Windows Terminal nebo PowerShell.
2. Napište `rl help`.

Vypíše všechny příkazy, u každého s jedním řádkem popisu.

## Vypište a najděte soubory

`rl ls` vypíše složku knihovny tak, jak ji ukazuje prohlížení bez filtru: nejdřív podsložky, pak soubory v pořadí složky. S `-r` projde i podsložky.

`rl find` přijímá hledaný výraz ve stejné syntaxi jako vyhledávací pole: slova, `"celou frázi"`, `arm*`, `tag:knight`, `site:`, `batch:`, `kind:` a minus pro vynechání. `--folder` omezí hledání na jednu složku.

```
rl ls D:\Refs\Armor -r
rl find tag:knight -tag:sketch
rl find "red cloak" --folder D:\Refs
rl find armor --sort modified
```

První příkaz vypíše všechny soubory ve složce Armor a pod ní; druhý najde soubory se štítkem knight a bez štítku sketch; třetí frázi v jedné složce; poslední seřadí nejnovější změny dopředu. Každý řádek odpovědi je jedna úplná cesta, takže ji můžete předat jinému programu. `--tags` přidá štítky každého souboru, `--long` jeho velikost a data.

## Přečtěte soubor, štítky a podobné obrázky

```props
rl info <soubor>: Údaje o souboru, štítky, návrhy, popis, paleta, metadata, zdroje a poznámka
rl tags: Všechny štítky s druhem a počtem souborů, které je nesou
rl tags knight: Tento štítek a soubory, které ho nesou
rl similar <soubor>: 50 souborů, které se mu nejvíc podobají; počet nastaví -n
rl similar <soubor> --by palette: Soubory s nejpodobnějšími barvami
rl status: Složky knihovny a práce na pozadí: co běží, co je pozastaveno a proč
```

`rl similar` podle vzhledu potřebuje obrazový model, stejně jako **Najít podobné** v aplikaci.

## Přidejte a odeberte štítky

```props
rl tag add knight <soubor>...: Označí soubory štítkem knight
rl tag rm knight <soubor>...: Štítek ze souborů odebere; samotný štítek zůstane
```

Štítek už musí v knihovně být: `rl` nikdy nevytvoří nový. Minus místo souborů je načte ze standardního vstupu, jeden na řádek, takže odpověď `rl find` označíte štítkem najednou:

```
rl find armor --folder D:\Refs\Armor | rl tag add knight -
```

Každý příkaz je v aplikaci jeden krok příkazu Vrátit zpět, jako byste soubory označili tam.

## Čtěte odpověď jako JSON

Všechny příkazy kromě `rl help` přijímají `--json`. Vypíšou pak celou odpověď aplikace v jednom stálém tvaru, pro skripty, které ji čtou.

`rl` končí návratovým kódem, který skript může otestovat:

```props
0: Hotovo
1: Selhalo: aplikace není dostupná, nebo selhala
2: Špatné použití: zpráva říká, v čem
3: Asistenti jsou v nastavení vypnutí (jen rl mcp)
4: Soubor, složka nebo štítek, který v knihovně není
5: Zatím nedostupné: chybí obrazový model pro podobné, paleta není načtená
```

## Obnovte kopii knihovny

Když je knihovna poškozená nebo se nějaká změna nepovedla, vybere `rl restore` jednu z kopií, které z ní aplikace pořídila, a ta se použije při příštím spuštění. Funguje, i když se aplikace nespustí: pak čte datovou složku sám a aplikaci nikdy nespouští.

1. Napište `rl restore --list`. Vypíše kopie, nejnovější nahoře, u každé kdy vznikla, její druh a velikost.
2. Napište `rl restore` a čas kopie tak, jak ho uvádí seznam, například `rl restore 2026-12-01T03:00:00`.
3. Spusťte aplikaci.

Kopie se použije při tomto spuštění. Pokud si to do té doby rozmyslíte, napište `rl restore --cancel`.

> **Note**
> Před obnovením se současná knihovna zkopíruje, takže obnovení vrátíte zpět stejným příkazem.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Hledání podle slov a štítků](search.md)
- [Kopie knihovny](library-copies.md)
