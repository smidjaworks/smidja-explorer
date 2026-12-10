---
id: guide.extension-blocks
title: Bloky vedle svého JSON
chapter: Rozšíření
lead: Každý panel, který rozšíření ukazuje, je seznam bloků, které aplikace vykresluje ze svých vlastních komponent. Tady je každý blok vykreslený vedle JSON, který ho tvoří, a ukázkové rozšíření přehrané volání po volání.
version: 0.1.0
minutes: 8
screens: [boards 196, 197, 198, 199]
translatedFrom: 9b58a920c5befbb2c23d8b1e16e22587df11ddf7d003a91d763abe3af9cf8e52
---

# Bloky vedle svého JSON

Rozšíření aplikaci nikdy neposílá HTML. Odpovídá pohledem, seznamem bloků, a aplikace každý blok vykreslí stejnými komponentami jako zbytek aplikace, ve světlém nebo tmavém motivu. Nástroj říká, co ukázat; aplikace jak.

## Jak se pohled vykresluje

Pohled má ID, název a své bloky:

```json
{
  "id": "dead-links",
  "title": "Nefunkční odkazy: 1",
  "blocks": [
    { "type": "list", "id": "found", "items": [{ "id": "42", "title": "a.png", "detail": "pinterest.com · Nenalezeno (404)" }] },
    { "type": "actions", "items": [{ "id": "tag", "label": "Označit štítkem „mrtvý odkaz“", "variant": "primary" }] }
  ]
}
```

Aplikace pohled ověří, než ho vykreslí. Co kontrolou neprojde, vynechá a uvede v záznamu rozšíření, a typ bloku, který nezná, vykreslí jako upozornění **Toto rozšíření potřebuje novější smidja explorer.**, takže novější nástroj nikdy nerozbije starší aplikaci. Blok s `id` jde nahradit samostatně, záplatou, a zbytek si nechá, co vlastník napsal.

> **Note**
> Panely na této stránce kreslí malá kopie vykreslovače aplikace ze stejného JSON. Příklady jsou v angličtině. Tato verze aplikace zatím nevykresluje `image`, `chart` a `canvas`.

## Všechny bloky

Bloků je dvacet jedna v sedmi skupinách: text, údaje a stavy, věci knihovny, seznamy, vstupy, seskupení a obrázky. Každý je jedna komponenta designového systému. Mačkejte tlačítka a štítky a uvidíte, co by aplikace poslala.

```extension-blocks
```

## Akce a odpovědi

Když se použije tlačítko, řádek seznamu, štítek, formulář nebo aktivní oblast obrázku, aplikace zavolá `action` s ID pohledu, ID akce, hodnotami a soubory panelu. Odpověď řekne, co se stane dál:

```props
view: Nahradí pohled panelu.
patch: Nahradí bloky podle jejich id; zbytek si nechá své hodnoty.
close: Zavře dialog.
toast: Krátká zpráva se jménem rozšíření.
tags: Přidá a odebere štítky jako jeden krok zpět; potřebuje tags.add nebo tags.remove.
claims: Uloží, odkud soubor pochází; potřebuje sources.claim.
open: Otevře soubor v prohlížeči, nebo hledání.
run: Spustí bod volání na souborech panelu a pak panel ukáže znovu.
```

`view`, `patch` a `close` se navzájem vylučují. Chyby polí se vracejí podle názvu pole a formulář zůstane, jak byl.

## Panel přehraný krok za krokem

Vyhledání zdroje je ukázkové rozšíření specifikace: příkaz, část prohlížeče a vlastní komponenta. Vyhledá obrázek a nabídne shody, každou s **Use this source** a **Compare**. Níže je jeho panel vykreslený z odpovědí, které dává jeho nástroj. Mačkejte jeho tlačítka: pod ním uvidíte požadavek, který aplikace posílá, i odpověď.

```extension-playback
```

## Related

- [Psaní rozšíření](writing-extensions.md)
- [Nápady na rozšíření](extension-ideas.md)
