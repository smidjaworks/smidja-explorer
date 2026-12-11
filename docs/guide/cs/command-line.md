---
id: guide.command-line
title: Příkazový řádek smidja
chapter: Pro pokročilé
lead: Pomocí smidja vypíšete, najdete a označíte štítky obrázky ve své knihovně z terminálu nebo ze skriptu. Když se aplikace nespustí, smidja umí také vybrat kopii knihovny k obnovení.
version: 0.1.0
minutes: 4
screens: []
translatedFrom: 0e81790c422f5d0d0ea2c402b9a7f91b1ca0c41cc1b492a127a555d1562a09e7
---

# Příkazový řádek smidja

Program `smidja.exe` leží vedle aplikace. To, co napíšete, předá běžící aplikaci, takže vidí stejnou knihovnu, štítky i hledání jako okno. Pokud aplikace neběží, `smidja` ji nejdřív spustí v oznamovací oblasti. Příkazy jsou vaše: přepínače **Asistenti (MCP)** v nastavení se na ně nevztahují, jen na `smidja mcp`.

## Přidejte smidja do proměnné PATH

Instalátor nabízí jako jednu ze součástí přidat smidja, příkazový řádek, do proměnné PATH. Nechte ji zaškrtnutou a každý nový terminál `smidja` najde.

Pokud používáte přenosný ZIP, nebo jste tuto součást vynechali, můžete buď psát celou cestu k `smidja.exe` ve složce aplikace, nebo tuto složku přidat do proměnné PATH v nastavení proměnných prostředí ve Windows.

1. Otevřete nový terminál, například Windows Terminal nebo PowerShell.
2. Napište `smidja help`.

Uvidíte všechny příkazy, každý s jednořádkovým popisem.

## Vypište a najděte soubory

`smidja ls` vypíše složku knihovny tak, jak ji ukazuje prohlížení bez filtru: nejdřív podsložky, pak soubory v pořadí složky. Přidejte `-r` a vypíše i obsah podsložek.

`smidja find` přijímá hledání ve stejné syntaxi jako vyhledávací pole: slova, `"celou frázi"`, `arm*`, `tag:knight`, `site:`, `batch:`, `kind:` a minus, kterým něco vynecháte. `--folder` omezí hledání na jednu složku.

```
smidja ls D:\Refs\Armor -r
smidja find tag:knight -tag:sketch
smidja find "red cloak" --folder D:\Refs
smidja find armor --sort modified
```

První příkaz vypíše všechny soubory ve složce Armor a pod ní. Druhý najde soubory se štítkem knight, ale bez štítku sketch. Třetí hledá frázi v jedné složce a poslední dá naposledy změněné soubory dopředu. Každý řádek výstupu je jedna úplná cesta, takže ji můžete předat jinému programu. `--tags` přidá štítky každého souboru a `--long` jeho velikost a data.

## Přečtěte soubor, štítky a podobné obrázky

```props
smidja info <soubor>: Údaje o souboru, štítky, návrhy, popis, paleta, metadata, zdroje a poznámka
smidja tags: Všechny štítky s druhem a počtem souborů, které je mají
smidja tags knight: Tento štítek a soubory, které ho mají
smidja similar <soubor>: 50 souborů, které se mu nejvíc podobají; počet nastaví -n
smidja similar <soubor> --by palette: Soubory s nejpodobnějšími barvami
smidja status: Složky knihovny a práce na pozadí: co běží, co je pozastaveno a proč
```

`smidja similar` podle vzhledu potřebuje obrazový model, stejně jako **Najít podobné** v aplikaci. Kde příkaz bere soubor, můžete zadat i jeho číslo, `ref`, které vypisuje `--json`: `smidja info 4211`. Soubor v aktuální složce, jehož název tvoří jen číslice, se zapíše `./42`; dokud takový soubor ve složce je, `smidja` samotné `42` odmítne, protože by mohlo znamenat obojí, a číslo pak zadejte z jiné složky.

## Přidejte a odeberte štítky

```props
smidja tag add knight <soubor>...: Označí soubory štítkem knight
smidja tag rm knight <soubor>...: Odebere štítek ze souborů; samotný štítek zůstane
```

Štítek už musí v knihovně existovat, protože `smidja` nikdy nevytváří nové. Když místo souborů napíšete minus, `smidja` je načte ze standardního vstupu, jeden na řádek. Tak označíte štítkem všechno, co vrátí `smidja find`, najednou:

```
smidja find armor --folder D:\Refs\Armor | smidja tag add knight -
```

Každý příkaz je v aplikaci jeden krok zpět, jako byste soubory označili tam.

## Čtěte odpověď jako JSON

Všechny příkazy kromě `smidja help` přijímají `--json`. Vypíšou pak celou odpověď aplikace v jednom stálém formátu, aby ji skripty mohly číst.

`smidja` končí návratovým kódem, který skript může zkontrolovat:

```props
0: Hotovo
1: Selhalo: aplikace není dostupná, nebo selhala
2: Špatné použití: zpráva řekne, co je špatně
3: Asistenti jsou v nastavení vypnutí (jen smidja mcp)
4: Soubor, složka nebo štítek, který v knihovně není
5: Zatím nedostupné: chybí obrazový model pro podobné, nebo paleta ještě není načtená
```

## Zapínejte a vypínejte rozšíření

Rozšíření jsou nástroje, které jste přidali v **Nastavení › Rozšíření**. `smidja` je vypíše a přepíná stejnými přepínači jako tam:

```props
smidja extensions list: Každé rozšíření s ID, jestli je zapnuté, jestli jeho nástroj odpovídá, s verzí, názvem a umístěním
smidja extensions off <id>: Vypne toto rozšíření
smidja extensions on <id>: Znovu ho zapne
smidja extensions off: Vypne najednou všechna rozšíření; smidja extensions on je zase zapne
```

Nástroj rozšíření může `smidja` použít sám, zatímco aplikace čeká na jeho odpověď. Co přitom změní, se zaznamená jako změna rozšíření, ne vaše, a rozšíření tak nemůže zapnout.

## Obnovte kopii knihovny

Když je knihovna poškozená nebo se nějaká změna nepovedla, vybere `smidja restore` jednu z kopií, které z ní aplikace pořídila, a ta se použije při příštím spuštění aplikace. Funguje, i když se aplikace nespustí, protože pak čte datovou složku přímo a aplikaci nikdy nespouští.

1. Napište `smidja restore --list`. Vypíše kopie, nejnovější nahoře, u každé kdy vznikla, její druh a velikost.
2. Napište `smidja restore` a za něj čas kopie tak, jak ho uvádí seznam, například `smidja restore 2026-12-01T03:00:00`.
3. Spusťte aplikaci.

Aplikace kopii použije při spuštění. Pokud si to do té doby rozmyslíte, napište `smidja restore --cancel`.

> **Note**
> Před obnovením se současná knihovna zkopíruje, takže obnovení můžete vrátit zpět stejným příkazem.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Hledání podle slov a štítků](search.md)
- [Kopie knihovny](library-copies.md)
