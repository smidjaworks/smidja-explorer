---
id: guide.command-line
title: Příkazový řádek smidja
chapter: Pro pokročilé
lead: Pomocí smidja vypíšete, najdete a označíte štítky obrázky ve své knihovně z terminálu nebo ze skriptu. Když se aplikace nespustí, smidja umí také vybrat kopii knihovny k obnovení.
version: 0.1.0
minutes: 4
screens: []
translatedFrom: 2265cab10b50108dd8208697d0a98e089a0bbf1de74d3a51d97932bf4d705a09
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

`smidja find` přijímá hledání ve stejné syntaxi jako vyhledávací pole: slova, `"celou frázi"`, `arm*`, `tag:knight`, `site:`, `batch:` a `kind:`. Minusem vynecháte slovo, frázi nebo štítek; `site:`, `batch:` a `kind:` minus nepřijímají. `--folder` omezí hledání na jednu složku a `--collection` na jednu kolekci. `-n` nastaví, kolik souborů vypíše, a `--offset`, kolik jich nejdřív přeskočí, takže je můžete procházet po stránkách.

```
smidja ls D:\Refs\Armor -r
smidja find tag:knight -tag:sketch
smidja find "red cloak" --folder D:\Refs
smidja find armor --sort modified
```

První příkaz vypíše všechny soubory ve složce Armor a pod ní. Druhý najde soubory se štítkem knight, ale bez štítku sketch. Když hledání nic nenajde kvůli něčemu, co knihovna nemá, třeba štítku, webu nebo sekvenci, nebo kvůli výrazu, který nepřečte, třeba `kind:picture` nebo `-site:pixiv`, `smidja` to napíše do chybového výstupu. Třetí hledá frázi v jedné složce a poslední dá naposledy změněné soubory dopředu. Frázi dejte do uvozovek, stejně jako název s mezerou, například `tag:"rim light"`. Každý řádek výstupu je jedna úplná cesta, takže ji můžete předat jinému programu. `--tags` přidá štítky každého souboru a `--long` jeho druh, velikost a čas poslední změny.

## Přečtěte soubor, štítky a podobné obrázky

```props
smidja info <soubor>: Údaje o souboru, štítky, návrhy, popis, paleta, metadata, zdroje, poznámka a sekvence
smidja tags: Všechny štítky s druhem a počtem souborů, které je mají
smidja tags knight: Tento štítek a soubory, které ho mají
smidja tags --kind artist: Jen štítky jednoho druhu
smidja similar <soubor>: 50 souborů, které se mu nejvíc podobají; počet nastaví -n
smidja similar <soubor> --by palette: Soubory s nejpodobnějšími barvami
smidja similar <soubor> --by layout: Soubory, jejichž linie a hrany leží na stejných místech, takže skica najde hotový obrázek
smidja status: Složky knihovny a práce na pozadí: co běží, co je pozastaveno a proč
```

`smidja similar` podle vzhledu potřebuje obrazový model, stejně jako **Najít podobné** v aplikaci. Kde příkaz bere soubor, můžete zadat i jeho číslo, `ref`, které vypisuje `--json`: `smidja info 4211`. Soubor v aktuální složce, jehož název tvoří jen číslice, se zapíše `./42`; dokud takový soubor ve složce je, `smidja` samotné `42` odmítne, protože by mohlo znamenat obojí, a číslo pak zadejte z jiné složky.

## Přidejte a odeberte štítky

```props
smidja tag add knight <soubor>...: Označí soubory štítkem knight
smidja tag add knight,sketch <soubor>...: Přidá oba štítky; oddělte je čárkou
smidja tag rm knight <soubor>...: Odebere štítek ze souborů; samotný štítek zůstane
```

Štítek už musí v knihovně existovat, protože `smidja` nikdy nevytváří nové. Když místo souborů napíšete minus, `smidja` je načte ze standardního vstupu, jeden na řádek, a složky, které vypisuje `smidja ls`, přeskočí. Tak označíte štítkem všechno, co vrátí `smidja find`, najednou:

```
smidja find armor --folder D:\Refs\Armor | smidja tag add knight -
```

Každý příkaz je v aplikaci jeden krok zpět, jako byste soubory označili tam.

## Návrhy, popisy a kolekce

```props
smidja answer knight <soubor>...: Přijme navržený štítek knight u souborů
smidja answer knight <soubor>... --reject: Odmítne ho
smidja describe <soubor>...: Dá soubory dopředu ve frontě modelu pro popisy
smidja collections: Vaše kolekce, nejdřív Oblíbené, s počtem souborů v každé
smidja collections Coats: Soubory kolekce Coats
smidja collection add Coats <soubor>...: Vloží soubory do kolekce Coats
```

Stejně jako `tag add` berou místo souborů minus a načtou je ze standardního vstupu a každá odpověď i každé přidání do kolekce je jeden krok zpět. `smidja` kolekce nikdy nevytváří; nejdřív ji vytvořte v aplikaci. `smidja describe` potřebuje model pro popisy, který se právě používá.

## Čtěte odpověď jako JSON

`--json` přijímá každý příkaz, který se na něco ptá aplikace. Vypíše pak celou odpověď aplikace v jednom stálém formátu, aby ji skripty mohly číst.

`smidja` končí návratovým kódem, který skript může zkontrolovat, stejným s `--json` i bez něj:

```props
0: Hotovo
1: Selhalo: aplikace není dostupná, nebo selhala
2: Špatné použití: zpráva řekne, co je špatně
3: Asistenti jsou v nastavení vypnutí (jen smidja mcp)
4: Soubor, složka nebo štítek, který v knihovně není
5: Zatím nedostupné: chybí obrazový model pro podobné, nebo paleta ještě není načtená
```

## Zapínejte a vypínejte rozšíření

Rozšíření jsou nástroje, které jste přidali na kartě **Rozšíření**. `smidja` je vypíše a přepíná stejnými přepínači jako tam, i když je okno zavřené:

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
