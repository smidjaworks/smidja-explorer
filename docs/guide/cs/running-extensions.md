---
id: guide.running-extensions
title: Když vaše rozšíření běží
chapter: Rozšíření
lead: Co aplikace udělá s chybou, kdy zavolá znovu, jak se váš nástroj dozví o změnách, kolik se vejde do jednoho volání a kam se podívat, když se něco pokazí.
version: 0.1.0
minutes: 7
screens: [boards 191, 194]
translatedFrom: 596f464d646a98b99056772e466d932d5f000dfc41ca9182d0880717f9b26d89
---

# Když vaše rozšíření běží

[Psaní rozšíření](writing-extensions.md) ukazuje jedno volání a odpověď na něj. Tento článek je o těch ostatních: která selžou, přijdou dvakrát, jsou moc velká, nebo přijdou proto, že se něco změnilo.

## Chyby a opakování

Když váš nástroj nemůže odpovědět, řekne proč kódem a zprávou o nejvýše 500 znacích, kterou si může přečíst vlastník:

```json
{ "protocol": 1, "error": { "code": "rate_limited", "message": "Služba dnes víc nedovolí.", "retryAfter": 3600 } }
```

```props
invalid: Požadavku nerozumíte. Počítá se jako selhání.
not_found: Nic k tomu nemáte. Je to odpověď, ne selhání.
unavailable: Zrovna nemůžete pracovat, třeba bez připojení. Není to selhání.
rate_limited: Příliš mnoho volání. Není to selhání.
unsupported: Tento bod volání neobsluhujete. Ukáže se a zapíše do záznamu, nic víc: aplikace ho bude volat dál.
internal: Něco se pokazilo ve vašem nástroji. Počítá se jako selhání.
```

`retryAfter` je v sekundách, nejvýš 3 600: jak dlouho aplikace počká, než to na pozadí zkusí znovu.

Co spustí vlastník, se samo znovu neposílá. Práce na pozadí, například události a náhledy, se zkusí znovu po 2, 10 a 60 sekundách a pak se vzdá. Stane se to, když nástroj neodpoví, přeruší spojení nebo mu to trvá moc dlouho, při stavu HTTP 500 a vyšším a při `unavailable`, `rate_limited` a `internal`.

Opakované volání má stejné `call.id` a `attempt` roste od 1 do 4.

> **Tip**
> Každé volání udělejte tak, aby se dalo bezpečně opakovat. Pamatujte si ID dokončených volání a místo druhého provedení vraťte stejnou odpověď.

## Dozvídejte se o změnách

Váš nástroj může dostávat zprávy o změnách souborů a štítků. Každou událost uveďte v `hooks` i v `events` a požádejte o oprávnění `events.files` nebo `events.tags`. Takhle vypadají `data` takového volání:

```json
{
  "event": "tags.changed",
  "seq": 118,
  "changes": [{ "ref": 42, "added": ["sleeping"], "removed": [] }],
  "reset": false,
  "by": "owner"
}
```

Do 10 sekund odpovězte stavem 204 a ničím dalším. Změny chodí po dávkách, nejvýš jedna za 2 sekundy a vždy po pořádku.

```props
seq: S každou dávkou roste o jedna a po spuštění aplikace začíná zase od 1. Mezera znamená, že vám něco uniklo.
by: Kdo změnu udělal: owner, cli, mcp, scan, job nebo extension.
reset: Když je true, dávka nemá žádné změny: přečtěte si znovu, co potřebujete, protože něco bylo vynecháno.
```

`reset` přijde, když se najednou změnilo příliš mnoho, když se některá dávka vzdala, nebo když do knihovny přibyla či z ní odešla složka. Dokud je aplikace zavřená nebo rozšíření vypnuté, nic se neschovává, takže si potřebné přečtěte i při startu nástroje.

Vaše vlastní zápisy se k vám jako události nevracejí, ať o ně požádala odpověď, nebo je během volání udělal příkaz `smidja`.

## Co se vejde do volání

```props
Požadavek: 16 MiB.
Odpověď: 256 KiB u source.find a událostí; 8 MiB u ostatních.
Pohled: 256 KiB JSON a 200 bloků. Obrázky se do toho nepočítají; každý smí mít 4 MiB.
Čas na view: 5 sekund.
Čas na události: 10 sekund.
Čas na action: 15 sekund.
Čas na file.preview: 30 sekund.
Čas na source.find a canvas.call: 60 sekund.
Čas na files.command: 10 minut.
```

Po spuštění má váš nástroj 15 sekund na to, aby byl připravený.

Příkaz na složce přichází po dávkách, každá má nejvýš `max` souborů. Když soubory nesou hodně údajů, může být dávka menší a `batch.count` může cestou růst: poslední dávka je ta, jejíž `index` se rovná `count`. Příkaz na vybraných souborech je vždy jedno volání. Pokud se nevejde, nic se nepošle a vlastník se dozví, že má zkusit méně souborů.

## Co dostanete a co smíte zapsat

Soubor, který zadrží vlastníkova pravidla soukromí, má jen `ref`, `kind` a `"held": true`. Vynechejte ho: odpověď do něj nemůže zapisovat, stejně jako do souboru, který volání nepředalo.

Dlouhé texty se zkrátí a zakončí „…“: poznámka, popis nebo prompt na 20 000 znaků, štítek na 200. `location` dostanete, jen když má soubor polohu; samotné názvy míst se nepředávají.

Z toho, o co odpověď žádá, aplikace zapíše jen to, co něco mění, a vlastník vidí, kolik souborů se opravdu změnilo. Dozví se i o zápisech, které byly odmítnuty nebo selhaly. Odpověď, která nic nemění, neudělá žádný krok zpět.

Když váš nástroj potřebuje víc, než volání předalo, může spustit i `smidja`. Nastavte mu `SMIDJA_CALL` na `call.id`: jeho změny se pak počítají jako změny vašeho rozšíření. Funguje to jen do chvíle, než na volání odpovíte.

## Kde váš nástroj běží

Aplikace váš nástroj spustí ve složce rozšíření, až je poprvé potřeba, a zastaví ho po `idleAfterMinutes` minutách bez volání, po 10, když je neuvedete.

```props
SMIDJA_PORT: Port, na kterém má nástroj naslouchat, na adrese 127.0.0.1. Aplikace ho dosadí i za {port} v argumentech.
SMIDJA_KEY: Klíč, který nese každé volání. Volání bez něj odmítněte a řekněte to v manifestu pomocí checksKey.
PYTHONDONTWRITEBYTECODE: Nastaví se pro Python, aby ve složce nevznikala __pycache__.
```

Nástroj, který spouštíte sami a přidáte podle adresy, klíč nedostane, takže ho nemůže ověřit: ať naslouchá jen na 127.0.0.1.

Nikdy nezapisujte do složky samotného rozšíření. U Node a Pythonu se počítá každý soubor v ní a změna rozšíření vypne jako **Změněno na disku**. Nastavení a mezipaměť mějte ve vlastní složce jinde.

Vlastník souhlasí s celým příkazem: s cestou k programu i s každým argumentem. U běhového prostředí `command` se počítají i soubory ve složce, které jmenují vaše argumenty, ale ne to, co si ty soubory načtou. Obraz Dockeru stáhne před prvním spuštěním Docker a kontejner nevidí žádnou z vlastníkových složek.

## Zjistěte, co se pokazilo

- Co váš nástroj vypíše, je v `logs\extensions\<id>.log` v datové složce.
- Každé volání je řádek v `logs\extensions.jsonl` a posledních 20 je na stránce rozšíření v části **Činnost**.
- **Kontrola** na jeho stránce nebo `smidja extension check` zavolá nástroj s vymyšlenými soubory a řekne, co nesedí.

Tři selhání během minuty rozšíření vypnou. Selhání je volání, kterému došel čas nebo se přerušilo, odpověď, která je moc velká nebo neodpovídá schématu, chyby `invalid` a `internal` a pád nástroje. Na chybu ve formuláři proto odpovídejte pomocí `errors`, ne `invalid`, a při nedostupné službě vraťte `unavailable`.

## Related

- [Psaní rozšíření](writing-extensions.md)
- [Bloky vedle svého JSON](extension-blocks.md)
- [Používání rozšíření](extensions-in-use.md)
