---
id: guide.assistants
title: Přístup asistenta ke knihovně
chapter: Pro pokročilé
lead: Asistent, například Claude Desktop nebo Claude Code, může prohledávat vaši knihovnu, číst její štítky a popisy a označovat soubory štítky, nakolik mu to dovolíte. Nikdy soubor nepřesune, nepřejmenuje, nesmaže ani nezmění.
version: 0.1.0
minutes: 4
screens: [boards 105, 106]
translatedFrom: e22e3c0f38866e96006cce78c130dbc075328b20aace3ba4baea526cd8644072
---

# Přístup asistenta ke knihovně

Asistent je program, například Claude, se kterým mluvíte. Když je připojený k aplikaci, zvládne třeba „najdi mi reference brnění s červeným pláštěm“ nebo označit štítkem obrázky, na které ukážete. S aplikací komunikuje spojením uvnitř vašeho počítače, přes `rl mcp`. Dokud asistenty nezapnete, jsou vypnutí, a co který smí, určujete vy.

## Zapněte asistenty

1. Otevřete **Nastavení** a zvolte **Asistenti (MCP)**.
2. V části **Přístup** zvolte **Jen čtení** nebo **Čtení a štítky**.

```props
Vypnuto: Žádný program se nemůže připojit. Výchozí.
Jen čtení: Hledat a číst štítky souborů, návrhy, popisy, palety, metadata a zdroje; najít podobné; zobrazit náhledy.
Čtení a štítky: Navíc přidávat a odebírat štítky, přijímat nebo odmítat návrhy a urychlit popis. Každá změna je jeden krok příkazu Vrátit zpět.
```

Vedle volby **Přístup** aplikace ukazuje **Připojeno** a který program, nebo **Nepřipojeno**. Pokud se nějaký program pokusil připojit, když byli asistenti vypnutí, oznámí to i s časem a nabídne **Zapnout jen čtení**.

## Připojte Claude Desktop nebo Claude Code

V části **Připojit program** jsou řádky, které stačí přidat, už připravené pro váš počítač.

1. Stiskněte **Kopírovat** u **Claude Desktop: claude_desktop_config.json**, nebo u **Claude Code**.
2. Zkopírovaný text přidejte do nastavení daného programu, jak popisuje jeho nápověda.
3. Program spusťte znovu.

Pokud aplikace neběží, program ji spustí v oznamovací oblasti. Pro jakýkoli jiný program uvádí **Jiné programy**, který program spustit, `rl.exe`, a jeho argument, `mcp`.

## Zvolte jednotlivé nástroje

Rozbalte **Nástroje**: uvidíte vše, oč může asistent požádat, rozdělené na **Čtení** a **Štítky**, každý nástroj se zaškrtávacím políčkem. Zrušením zaškrtnutí nástroj odmítnete, ať je přístup jakýkoli. Při přístupu **Jen čtení** jsou nástroje pro štítky zašedlé.

Něco se nenabízí nikdy, ať je nastaveno cokoli: přesouvání, kopírování, přejmenování nebo mazání souborů, zápis do jakéhokoli souboru, změna nastavení, modelů nebo stahování.

## Skryjte před asistenty složky a štítky

Do některých obrázků nikomu nic není. V **Nastavení**, v části **Soukromí**, pod **Nikdy neodesílat**:

1. Stiskněte **Přidat složku** a vyberte složku, nebo napište štítek do pole **Přidat štítek, který se nikdy neodešle**.
2. Podívejte se na počet pod nimi: tolik souborů se teď nikdy neodešle.

Soubory v těchto složkách nebo s těmito štítky asistent vůbec nevidí: nikdy se nevypíšou, nezapočítají, nenajdou ani nepopíšou a samotné štítky nejsou nikdy uvedeny. Pravidlo platí od příštího volání.

Kromě toho asistent vidí jen soubory ve složkách knihovny, náhledy nejvýše 512 pixelů, nikdy samotný soubor, a cesty od složky knihovny dolů, nikdy jednotku.

> **Caution: co bylo odesláno, už odešlo**
> Co si asistent přečetl, je v rukou daného programu a řídí se jeho vlastními podmínkami ochrany soukromí. Pravidlo, které přidáte později, nevezme zpět, co bylo odesláno dřív.

## Podívejte se, co bylo odesláno

Přehled vedou tři místa:

- **Poslední volání** na konci části **Asistenti (MCP)**: poslední volání s programem, nástrojem, počtem souborů a výsledkem, například **Odmítnuto: jen čtení**. **Zobrazit v Průzkumníkovi** otevře protokol všech volání, `logs\mcp.jsonl` v datové složce.
- **Odesláno asistentům** v panelu informací prohlížeče: co z obrázku bylo odesláno, kterému programu a kdy.
- **Seznam odeslaného** v části **Soukromí**: kolik souborů v posledních dnech odešlo kterému programu.

## Related

- [Soukromí](privacy.md)
- [Příkazový řádek rl](rl.md)
- [Vrátit zpět a znovu](undo.md)
