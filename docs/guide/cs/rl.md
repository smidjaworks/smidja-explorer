---
id: guide.rl
title: Příkazový řádek rl
chapter: Pro pokročilé
lead: Pomocí rl vypíšete, najdete a označíte štítky obrázky ve své knihovně z terminálu nebo ze skriptu. Když se aplikace nespustí, rl umí také vybrat kopii knihovny k obnovení.
version: 0.1.0
minutes: 4
screens: []
translatedFrom: 008ff999eaa18bbf3f50fddc32bc13ccc6464fbf61b874149952161e5d84e7ca
---

# Příkazový řádek rl

Program `rl.exe` leží vedle aplikace. To, co napíšete, předá běžící aplikaci, takže vidí stejnou knihovnu, štítky i hledání jako okno. Pokud aplikace neběží, `rl` ji nejdřív spustí v oznamovací oblasti. Příkazy jsou vaše: přepínače **Asistenti (MCP)** v nastavení se na ně nevztahují, jen na `rl mcp`.

## Přidejte rl do proměnné PATH

Instalátor nabízí jako jednu ze součástí přidat rl, příkazový řádek, do proměnné PATH. Nechte ji zaškrtnutou a každý nový terminál `rl` najde.

Pokud používáte přenosný ZIP, nebo jste tuto součást vynechali, můžete buď psát celou cestu k `rl.exe` ve složce aplikace, nebo tuto složku přidat do proměnné PATH v nastavení proměnných prostředí ve Windows.

1. Otevřete nový terminál, například Windows Terminal nebo PowerShell.
2. Napište `rl help`.

Uvidíte všechny příkazy, každý s jednořádkovým popisem.

## Vypište a najděte soubory

`rl ls` vypíše složku knihovny tak, jak ji ukazuje prohlížení bez filtru: nejdřív podsložky, pak soubory v pořadí složky. Přidejte `-r` a vypíše i obsah podsložek.

`rl find` přijímá hledání ve stejné syntaxi jako vyhledávací pole: slova, `"celou frázi"`, `arm*`, `tag:knight`, `site:`, `batch:`, `kind:` a minus, kterým něco vynecháte. `--folder` omezí hledání na jednu složku.

```
rl ls D:\Refs\Armor -r
rl find tag:knight -tag:sketch
rl find "red cloak" --folder D:\Refs
rl find armor --sort modified
```

První příkaz vypíše všechny soubory ve složce Armor a pod ní. Druhý najde soubory se štítkem knight, ale bez štítku sketch. Třetí hledá frázi v jedné složce a poslední dá naposledy změněné soubory dopředu. Každý řádek výstupu je jedna úplná cesta, takže ji můžete předat jinému programu. `--tags` přidá štítky každého souboru a `--long` jeho velikost a data.

## Přečtěte soubor, štítky a podobné obrázky

```props
rl info <soubor>: Údaje o souboru, štítky, návrhy, popis, paleta, metadata, zdroje a poznámka
rl tags: Všechny štítky s druhem a počtem souborů, které je mají
rl tags knight: Tento štítek a soubory, které ho mají
rl similar <soubor>: 50 souborů, které se mu nejvíc podobají; počet nastaví -n
rl similar <soubor> --by palette: Soubory s nejpodobnějšími barvami
rl status: Složky knihovny a práce na pozadí: co běží, co je pozastaveno a proč
```

`rl similar` podle vzhledu potřebuje obrazový model, stejně jako **Najít podobné** v aplikaci. Kde příkaz bere soubor, můžete zadat i jeho číslo, `ref`, které vypisuje `--json`: `rl info 4211`. Soubor v aktuální složce, jehož název tvoří jen číslice, se zapíše `./42`; dokud takový soubor ve složce je, `rl` samotné `42` odmítne, protože by mohlo znamenat obojí, a číslo pak zadejte z jiné složky.

## Přidejte a odeberte štítky

```props
rl tag add knight <soubor>...: Označí soubory štítkem knight
rl tag rm knight <soubor>...: Odebere štítek ze souborů; samotný štítek zůstane
```

Štítek už musí v knihovně existovat, protože `rl` nikdy nevytváří nové. Když místo souborů napíšete minus, `rl` je načte ze standardního vstupu, jeden na řádek. Tak označíte štítkem všechno, co vrátí `rl find`, najednou:

```
rl find armor --folder D:\Refs\Armor | rl tag add knight -
```

Každý příkaz je v aplikaci jeden krok zpět, jako byste soubory označili tam.

## Čtěte odpověď jako JSON

Všechny příkazy kromě `rl help` přijímají `--json`. Vypíšou pak celou odpověď aplikace v jednom stálém formátu, aby ji skripty mohly číst.

`rl` končí návratovým kódem, který skript může zkontrolovat:

```props
0: Hotovo
1: Selhalo: aplikace není dostupná, nebo selhala
2: Špatné použití: zpráva řekne, co je špatně
3: Asistenti jsou v nastavení vypnutí (jen rl mcp)
4: Soubor, složka nebo štítek, který v knihovně není
5: Zatím nedostupné: chybí obrazový model pro podobné, nebo paleta ještě není načtená
```

## Zapínejte a vypínejte rozšíření

Rozšíření jsou nástroje, které jste přidali v **Nastavení › Rozšíření**. `rl` je vypíše a přepíná stejnými přepínači jako tam:

```props
rl extensions list: Každé rozšíření s ID, jestli je zapnuté, jestli jeho nástroj odpovídá, s verzí, názvem a umístěním
rl extensions off <id>: Vypne toto rozšíření
rl extensions on <id>: Znovu ho zapne
rl extensions off: Vypne najednou všechna rozšíření; rl extensions on je zase zapne
```

Nástroj rozšíření může `rl` použít sám, zatímco aplikace čeká na jeho odpověď. Co přitom změní, se zaznamená jako změna rozšíření, ne vaše, a rozšíření tak nemůže zapnout.

## Obnovte kopii knihovny

Když je knihovna poškozená nebo se nějaká změna nepovedla, vybere `rl restore` jednu z kopií, které z ní aplikace pořídila, a ta se použije při příštím spuštění aplikace. Funguje, i když se aplikace nespustí, protože pak čte datovou složku přímo a aplikaci nikdy nespouští.

1. Napište `rl restore --list`. Vypíše kopie, nejnovější nahoře, u každé kdy vznikla, její druh a velikost.
2. Napište `rl restore` a za něj čas kopie tak, jak ho uvádí seznam, například `rl restore 2026-12-01T03:00:00`.
3. Spusťte aplikaci.

Aplikace kopii použije při spuštění. Pokud si to do té doby rozmyslíte, napište `rl restore --cancel`.

> **Note**
> Před obnovením se současná knihovna zkopíruje, takže obnovení můžete vrátit zpět stejným příkazem.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Hledání podle slov a štítků](search.md)
- [Kopie knihovny](library-copies.md)
