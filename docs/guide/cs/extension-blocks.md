---
id: guide.extension-blocks
title: Bloky vedle svého JSON
chapter: Rozšíření
lead: Každý panel, který rozšíření ukazuje, je seznam bloků, které aplikace vykresluje ze svých vlastních komponent. Tady je každý blok vykreslený vedle JSON, který ho tvoří, a ukázkové rozšíření přehrané volání po volání.
version: 0.1.0
minutes: 9
screens: [boards 196, 197, 198, 199]
translatedFrom: 042f5e484be6dcab82839c9fba7cc5288918cb8a3dec04786a217fdf46836bfa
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

Aplikace pohled ověří, než ho vykreslí. Co kontrolou neprojde, vynechá a uvede v záznamu rozšíření, a typ bloku, který nezná, vykreslí jako upozornění **Toto rozšíření potřebuje novější smidja explorer.**, takže novější nástroj nikdy nerozbije starší aplikaci. Příliš dlouhý text zkrátí a zakončí „…“. Blok s `id` jde nahradit samostatně, záplatou, a zbytek si nechá, co vlastník napsal.

> **Note**
> Panely na této stránce kreslí malá kopie vykreslovače aplikace ze stejného JSON. Příklady jsou v angličtině.

## Všechny bloky

Bloků je dvacet jedna v sedmi skupinách: text, údaje a stavy, věci knihovny, seznamy, vstupy, seskupení a obrázky. Každý je jedna komponenta designového systému. Mačkejte tlačítka a štítky a uvidíte, co by aplikace poslala.

```extension-blocks
```

## Akce a odpovědi

Když se použije tlačítko, řádek seznamu, štítek, formulář nebo aktivní oblast obrázku, aplikace zavolá `action` s ID pohledu, ID akce, hodnotami a soubory panelu. Co je v hodnotách, záleží na tom, co se použilo:

```props
Vlastní tlačítko formuláře (submit): Jeho pole podle názvu, například service.
Hlavní tlačítko bloku actions (primary): Pole všech formulářů bez submit jako <form>.<field>, například lookup.service.
Každé jiné tlačítko: Žádné pole formuláře.
Řádek seznamu, štítek, barva, aktivní oblast: Své item, tag, colour nebo spot.
Kterékoli z nich: Také zaškrtnuté soubory a řádky jako files a items.
```

Pohled má jedno hlavní tlačítko; druhé se vykreslí jako vedlejší. Povinná pole, čísla a délky ověřuje aplikace sama, a dokud nejsou v pořádku, nic neodešle. Pole pro soubor, které je prázdné nebo bylo vymazáno, v hodnotách chybí.

Odpověď řekne, co se stane dál:

```props
view: Nahradí pohled panelu.
patch: Nahradí bloky podle jejich id; zbytek si nechá své hodnoty.
close: Zavře dialog.
toast: Krátká zpráva se jménem rozšíření.
tags: Přidá a odebere štítky jako jeden krok zpět; potřebuje tags.add nebo tags.remove.
claims: Uloží, odkud soubor pochází; potřebuje sources.claim.
open: Otevře soubor v prohlížeči, nebo hledání.
run: Jen source.find a jen z části prohlížeče: zeptá se, odkud zobrazený soubor pochází, a pak panel ukáže znovu.
errors: Ukáže text pod polem a nechá, co bylo napsané.
data: Libovolný JSON, předaný canvasu panelu.
```

`view`, `patch` a `close` se navzájem vylučují. `run` potřebuje `source.find` mezi vašimi body volání a oprávnění `sources.claim`; jinde neudělá nic. `errors` uvádí každé pole i s jeho formulářem:

```json
{ "protocol": 1, "ok": { "errors": { "lookup.service": "Tato služba potřebuje klíč." } } }
```

O pohled s `refresh` si aplikace řekne znovu po tolika sekundách, nejméně po 5, dokud je vidět. Stisk tlačítka má přednost: obnovení, které je na cestě, se zahodí, a dokud se na stisk čeká, žádné nezačne. Co si má nástroj mezi voláními pamatovat, může být ve `state` pohledu, nejvýš 8 KiB; vrátí se s příštím voláním.

## Vlastní stránka v canvasu

Canvas je vaše vlastní stránka pro to, co bloky nakreslit neumějí. Manifest ji uvádí v `components` a ukáže ji blok `canvas`:

```json
{ "type": "canvas", "component": "compare", "height": 480, "data": { "left": 42, "right": 57 } }
```

Napište ji jako jeden soubor HTML se skriptem, styly i obrázky uvnitř. Soubory vedle něj se v této verzi nenačtou.

`height` je od 40 do 2 000 pixelů, a když ji nic neuvádí, 320. O jinou si stránka může říct zprávou `resize`. Na kartě dostane nejvýš 2 000 pixelů, na každém jiném místě 720; co se nevejde, posouvá se uvnitř.

S aplikací mluví přes `parent.postMessage`: `tool` zavolá váš nástroj, `call` požádá aplikaci o náhled nebo hledání, `action` spustí některou z akcí panelu. Najednou běží nejvýš osm volání; na další přijde chyba `limit`.

## Panel přehraný krok za krokem

Vyhledání zdroje je ukázkové rozšíření specifikace: příkaz, část prohlížeče a vlastní komponenta. Vyhledá obrázek a nabídne shody, každou s „Use this source“ a „Compare“. Níže je jeho panel vykreslený z odpovědí, které dává jeho nástroj. Mačkejte jeho tlačítka: pod ním uvidíte požadavek, který aplikace posílá, i odpověď.

```extension-playback
```

## Related

- [Psaní rozšíření](writing-extensions.md)
- [Když vaše rozšíření běží](running-extensions.md)
- [Nápady na rozšíření](extension-ideas.md)
