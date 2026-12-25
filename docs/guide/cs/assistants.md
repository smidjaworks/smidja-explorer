---
id: guide.assistants
title: Přístup asistenta ke knihovně
chapter: Pro pokročilé
lead: Asistent, například Claude Desktop nebo Claude Code, může prohledávat vaši knihovnu, číst její štítky a popisy a označovat soubory štítky, nakolik mu to dovolíte. Nikdy soubor nepřesune, nepřejmenuje, nesmaže ani nezmění.
version: 0.1.0
minutes: 4
screens: [boards 105, 106]
translatedFrom: 09a8f3804512fc22e627e2bc518fb6728b4d299924d24aca56b0fb35ce1465fe
---

# Přístup asistenta ke knihovně

Asistent je program, se kterým mluvíte, například Claude. Když ho připojíte k aplikaci, můžete ho požádat, ať „najde reference brnění s červeným pláštěm“, nebo ať označí štítkem obrázky, na které ukážete. S aplikací komunikuje spojením uvnitř vašeho počítače, přes `smidja mcp`. Asistenti jsou vypnutí, dokud je nezapnete, a co který smí, určujete vy.

## Zapněte asistenty

1. Otevřete **Nastavení** a zvolte **Asistenti (MCP)**.
2. V části **Přístup** zvolte **Jen čtení** nebo **Čtení a štítky**.

```props
Vypnuto: Žádný program se nemůže připojit. Toto je výchozí volba.
Jen čtení: Hledat a číst štítky souborů, návrhy, popisy, palety, metadata a zdroje. Hledat podobné obrázky, zobrazovat náhledy, číst vaše kolekce a vidět, na čem aplikace pracuje.
Čtení a štítky: Vše výše a navíc přidávat a odebírat štítky, přijímat nebo odmítat návrhy, požádat o popis dřív a vkládat soubory do vašich kolekcí. Každou změnu štítků a kolekcí lze vrátit zpět.
```

Vedle volby **Přístup** aplikace ukazuje **Připojeno** i s názvem programu, nebo **Nepřipojeno**. Pokud se nějaký program pokusil připojit, když byli asistenti vypnutí, poznámka řekne který a kdy a nabídne tlačítko **Zapnout jen čtení**.

## Připojte Claude Desktop nebo Claude Code

V části **Připojit program** najdete řádky, které stačí přidat, už vyplněné pro váš počítač.

1. Stiskněte **Kopírovat** u **Claude Desktop: claude_desktop_config.json**, nebo u **Claude Code**.
2. Zkopírovaný text přidejte do nastavení daného programu, jak popisuje jeho nápověda.
3. Program restartujte.

Pokud aplikace neběží, program ji spustí v oznamovací oblasti. Pro jakýkoli jiný program uvádí **Jiné programy**, který program spustit, `smidja.exe`, a jeho argument, `mcp`.

## Zvolte jednotlivé nástroje

Rozbalte **Nástroje**: uvidíte vše, oč může asistent požádat, rozdělené na **Čtení** a **Štítky**, každé se zaškrtávacím políčkem. Když zaškrtnutí zrušíte, nástroj se odmítne, ať je přístup jakýkoli. Při přístupu **Jen čtení** jsou nástroje pro štítky zašedlé. Připojený program vidí jen nástroje, které povolíte, a když je změníte, dozví se to.

Některé věci se nenabízejí nikdy, ať nastavíte cokoli: přesouvání, kopírování, přejmenování nebo mazání souborů, zápis do jakéhokoli souboru a změny nastavení, modelů nebo stahování.

## Skryjte před asistenty složky a štítky

Do některých obrázků nikomu nic není. V **Nastavení**, v části **Soukromí**, pod **Nikdy neodesílat**:

1. Stiskněte **Přidat složku** a vyberte složku, nebo napište štítek do pole **Přidat štítek, který se nikdy neodešle**.
2. Podívejte se na počet pod nimi: tolik souborů se teď nikdy neodešle.

Pro asistenta soubory v těchto složkách nebo s těmito štítky neexistují. Nikdy se nevypíšou, nezapočítají, nenajdou ani nepopíšou a samotné štítky se nikdy nejmenují. Nové pravidlo platí od příštího volání. Když štítek ze seznamu sloučíte do jiného, přidá se do seznamu i štítek, který zůstane, a po vrácení sloučení v něm zůstane. Totéž platí pro jiný název takového štítku, ze kterého uděláte samostatný štítek. [NSFW](nsfw.md) je v seznamu od začátku, pro označené soubory i pro soubory v označených složkách.

Kromě toho asistent vidí jen soubory ve složkách knihovny. Dostane náhledy nejvýše 512 pixelů, nikdy samotný soubor, a cesty začínající u složky knihovny, nikdy jednotku.

> **Caution: co bylo odesláno, už odešlo**
> Co si asistent jednou přečetl, je v rukou daného programu a řídí se jeho vlastními podmínkami ochrany soukromí. Pravidlo přidané později nevezme zpět, co už bylo odesláno.

## Podívejte se, co bylo odesláno

Přehled vedou tři místa:

- **Poslední volání** na konci části **Asistenti (MCP)** vypisuje nejnovější volání: program, nástroj, počet souborů a výsledek, například **Odmítnuto: jen čtení**. **Zobrazit v Průzkumníkovi** otevře protokol všech volání, `logs\mcp.jsonl` v datové složce.
- **Odesláno** v panelu informací prohlížeče ukazuje, co bylo o obrázku odesláno, kterému programu a kdy.
- **Seznam odeslaného** v části **Soukromí** ukazuje, kolik souborů za posledních 90 dní odešlo kterému programu.

## Related

- [Soukromí](privacy.md)
- [Příkazový řádek smidja](command-line.md)
- [Vrátit zpět a znovu](undo.md)
