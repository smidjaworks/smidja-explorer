---
id: guide.writing-extensions
title: Psaní rozšíření
chapter: Rozšíření
lead: Rozšíření je složka s manifestem a malým webovým serverem v libovolném jazyce. Jak se skládá, co mu aplikace posílá a co smí odpovědět, a jak ho zkontrolovat, než ho přidáte.
version: 0.1.0
minutes: 8
screens: [boards 190, 194, 261]
translatedFrom: cdd88f01e184bfc03c760d31dd7ca4a863b11bd1ca4a1704487ce972395a158d
---

# Psaní rozšíření

Váš nástroj naslouchá v tomto počítači a aplikace ho volá přes HTTP s JSON. Nepotřebujete žádnou sadu nástrojů a nic se do aplikace nepřekládá: každou zprávu popisuje schéma a aplikace podle něj každou ověří. Tento článek je začátek; chyby, opakování, události a limity popisuje [Když vaše rozšíření běží](running-extensions.md). Dvě hotová rozšíření, šablonu a postup vydání najdete v [smidja-explorer-extensions](https://github.com/smidjaworks/smidja-explorer-extensions).

## Jak to funguje

Váš nástroj je samostatný program, který běží vedle aplikace. Aplikace ho spustí, nebo volá ten, který spouštíte sami. Volá vždycky aplikace: ve chvílích, které uvádí váš manifest, pošle požadavek a váš nástroj odpoví.

![Všechno jde přes aplikaci, tam i zpátky. Canvas se k vašemu webovému serveru sám nedostane.](../img/cs/extension-model.png)

Když má váš nástroj co ukázat, jsou dvě cesty:

```props
Bloky: JSON, který říká, co ukázat; vykreslí ho aplikace. Hodí se skoro na všechno.
Canvas: Vaše vlastní stránka v uzavřeném rámu, pro to, co bloky nakreslit neumějí.
```

Canvas nemá přístup k síti, ani k vašemu vlastnímu nástroji. Pošle aplikaci zprávu, ta ji předá jako `canvas.call` a odpověď se vrátí stejnou cestou. Co je potřeba z internetu, stáhne váš nástroj.

Samotný nástroj uzavřený není: může všechno, co kterýkoli program, který spustíte. Oprávnění omezují, co mu aplikace dá a co pro něj udělá.

## Složka

```
extension.json        manifest
locales/en.json       jeho texty v angličtině
locales/cs.json       a v češtině
icon.svg              jeho vlastní ikona, pokud nějakou má
nástroj               program, skript, nebo Dockerfile pro jeho obraz
```

Během psaní složku přidejte na kartě **Rozšíření**, v části **Nainstalovaná**, přes **Přidat** › **Ze složky…**. Aplikace ji nechá, kde je. Když pak změníte jeho program nebo soubory, vypne se jako **Změněno na disku**, dokud ho znovu neprojdete, a **Kontrola** na jeho stránce ho zavolá tak, jako by to udělala aplikace.

## Manifest

`extension.json` říká, kdo rozšíření je, o co žádá a jak se spouští. Manifest kontroly mrtvých odkazů:

```json
{
  "$schema": "https://smidja.app/schema/extensions/explorer-1.json",
  "protocol": [1],
  "app": "explorer",
  "profile": [1],
  "id": "dead-links",
  "version": "0.1.1",
  "name": "%name%",
  "about": "%about%",
  "icon": { "file": "icon.svg", "fallback": "link" },
  "permissions": ["file.facts", "file.sources", "tags.add", "ui.command"],
  "declaresSourceHosts": true,
  "tags": [{ "name": "dead link", "kind": "meta" }],
  "hooks": ["files.command", "action"],
  "commands": [
    { "id": "check-links", "scope": "folder", "label": "%command.check-links%", "max": 100 },
    { "id": "check-links-files", "scope": "files", "label": "%command.check-links%", "max": 100 }
  ],
  "concurrency": 1,
  "checksKey": true,
  "run": { "runtime": "docker", "image": "ghcr.io/smidjaworks/dead-links:0.1.1@sha256:…", "port": 8080, "idleAfterMinutes": 10 }
}
```

```props
id: Malá písmena, číslice a pomlčky. Nikdy se nemění: podle něj aplikace rozšíření pozná.
version: Tři čísla, například 1.2.0. Ve složce to může být libovolný text, v balíčku ne.
name, about: Klíč %key% vyhledaný v locales/<jazyk>.json, nebo {"en": …, "cs": …}.
permissions: O co žádá; vlastník povolí všechno, něco, nebo nic.
hooks: Chvíle, kdy ho aplikace smí volat.
events: Změny, o kterých chce vědět. Každá musí být i v hooks, jinak aplikace manifest odmítne.
commands: Jeho položky v nabídkách: rozsah files nebo folder a max, nejvíc souborů na jedno volání.
tags: Štítky, které smějí jeho odpovědi vytvořit, když je knihovna nemá, i s jejich druhem.
run: Běhové prostředí (exe, node, python, docker nebo command) a vstupní soubor nebo obraz; když nástroj manifest vrací, tuto část vynechá.
```

Obraz Dockeru se uvádí i s otiskem, `…@sha256:…`. Samotný tag aplikace odmítne, protože obraz za ním se může změnit.

## Body volání

Při startu se aplikace zeptá `GET /extension` a čeká, že dostane manifest zpátky, bez `run`. Potom volá `POST /hooks/<hook>` v každé chvíli, kterou rozšíření obsluhuje:

```props
files.command: Vlastník zvolil některý z jeho příkazů, na souborech nebo na složce (po dávkách o velikosti max). Nejvýše 10 minut.
source.find: Aplikace se ptá, odkud obrázek pochází; odpověď jsou tvrzení o příspěvku, webu a autorovi.
file.preview: Aplikace žádá o obrázek souboru, jehož formát nečte. 30 sekund.
view, action: Ukazuje se některý z jeho panelů, nebo se v něm použilo tlačítko, řádek či formulář. Pár sekund.
canvas.call: Jeho vlastní canvas poslal zprávu; odpověď se mu vrátí.
files.added, files.changed, files.moved, files.removed: Soubory se změnily; posílá se po dávkách, až po změně.
tags.changed, vocabulary.changed: Změnily se štítky souboru, nebo vznikl, se přejmenoval, sloučil či odstranil štítek.
```

Každé volání je obálka s klíčem aplikace v hlavičce `X-Smidja-Key`. Nástroj, který spouští aplikace, dostane svůj port a tento klíč jako `SMIDJA_PORT` a `SMIDJA_KEY`. Volání `files.command`:

```json
{
  "protocol": 1,
  "app": { "id": "explorer", "name": "smidja explorer", "version": "0.1.0", "profile": 1 },
  "call": { "id": "6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c11", "hook": "files.command", "attempt": 1, "at": "2026-12-10T14:05:00Z" },
  "language": "cs",
  "data": {
    "command": "check-links-files",
    "scope": "files",
    "files": [
      {
        "ref": 42, "path": "Refs/cats/a.png", "name": "a.png", "folder": "Refs/cats", "kind": "image", "size": 123456,
        "added": "2026-12-01T09:30:00Z", "modified": "2026-11-30T18:05:00Z", "tags": ["cat"]
      }
    ]
  }
}
```

## Odpovědi

Odpověď je `{"protocol": 1, "ok": …}`, nebo `{"protocol": 1, "error": {"code": …, "message": …}}`. Na dlouhé volání lze odpovědět jako `application/x-ndjson`: nejdřív řádky `{"progress": {"done", "total", "text"}}`, které ukazuje fronta, a na posledním řádku odpověď.

```json
{
  "protocol": 1,
  "ok": {
    "tags": { "add": [{ "refs": [42], "names": ["dead link"] }] },
    "toast": { "text": "Zkontrolované odkazy: 1. Nefunkční: 1, obrázky s nimi: 1." }
  }
}
```

```props
toast: Krátká zpráva se jménem rozšíření.
tags: Štítky k přidání a odebrání, podle názvu, na souborech, které volání předalo; jeden krok zpět.
claims: Odkud soubor pochází: příspěvek, web, autor a jak jisté to je.
open: Hledání nebo soubor k otevření.
view: Panel v dialogu, složený z bloků.
```

Vše, co odpověď zapisuje, se nejdřív ověří: štítek, který knihovna nemá, se odmítne, pokud ho manifest neuvádí v `tags`, a soubor, který volání nepředalo, nejde označit.

## Obrázky formátu, který aplikace nečte

Rozšíření umí kreslit soubory formátu, který aplikace nezná. Ty pak mají náhled, zobrazení, štítky i podobné obrázky jako každý jiný obrázek. Manifest jmenuje formáty, bod volání a oprávnění vědět, kde soubor je:

```json
{
  "permissions": ["file.facts", "file.path"],
  "hooks": ["file.preview"],
  "previews": { "version": 1, "formats": [".vox", ".qb"] },
  "concurrency": 2
}
```

Na každý soubor se aplikace zeptá jednou, na pozadí, nejvýš na čtyři najednou. Volání nese soubor s jeho `fullPath` a `maxSide`, nejdelší stranu, jakou obrázek smí mít. Nástroj soubor přečte a odpoví obrázkem PNG nebo JPEG:

```json
{
  "protocol": 1,
  "ok": {
    "picture": { "mime": "image/png", "width": 2048, "height": 2048, "data": "iVBORw0KGgo…" },
    "size": { "width": 4096, "height": 4096 }
  }
}
```

`data` je base64 a `size` je vlastní velikost originálu, pokud nějakou má. Na soubor, ve kterém není co ukázat, nástroj odpoví `{"none": "no-preview"}`, a na soubor, který nedokáže přečíst, `{"none": "unreadable"}`. Obojí je odpověď, ne selhání.

Aplikace si obrázek nechá, takže zůstane, i když rozšíření vypnete. Znovu se zeptá, když se soubor změní, a na všechny soubory, když zvýšíte `previews.version`: udělejte to, když váš nástroj kreslí lépe než dřív. Samotná nová verze rozšíření to nezpůsobí.

Formát, který aplikace čte sama, například `.psd`, rozšíření nedostane, a ani formát videa, dokumentu nebo textu. Formát si nechá první rozšíření, které ho kreslí. Na stránce rozšíření je v části **Soubory, které kreslí** vidět, jak daleko s každým formátem je, a proč některý **Nedostane**.

## Pohledy a bloky

Pohled je seznam bloků: nadpisy, text, údaje, seznam, tabulka, formulář, tlačítka, soubory, štítky, barvy a další. Aplikace každý vykreslí ze svého vlastního designového systému, takže vy říkáte, co ukázat, a aplikace jak. [Každý blok je vykreslený vedle svého JSON](extension-blocks.md) i s ukázkovým rozšířením přehraným krok za krokem.

## Ikona a texty

Ikona je některá z ikon aplikace podle názvu, například `"search"`, nebo vlastní obrázek rozšíření: `{"file": "icon.svg", "fallback": "link"}`, SVG nebo PNG, čtvercový, nejvýše 64 KiB. Ukazuje se jen tam, kde se jmenuje rozšíření jako celek; jeho příkazy si nechávají ikony aplikace.

Každý text manifestu je klíč `%key%` v `locales/en.json` a pro češtinu v `locales/cs.json`. Angličtina je povinná a použije se pro každý klíč, který čeština nemá. Pole `language`, v každé obálce vedle `call`, je `en` nebo `cs`: jazyk, kterým vlastník čte. Pište v něm pohledy, oznámení i chyby.

## Zkontrolujte ho

`smidja extension check` provede kontroly, které aplikace dělá při přidání rozšíření, a to bez aplikace:

```props
smidja extension check <folder>: Manifest podle schématu, jeho texty, jeho soubory, běhové prostředí a programy, které potřebuje
smidja extension check <address>: Zavolá běžící nástroj, jak by to udělala aplikace, jen s vymyšlenými soubory, a ověří každou odpověď
smidja extension check <folder> --address <address>: Obojí a navíc porovná manifest, který nástroj vrací, se souborem
--key <key>: Klíč, který se pošle; výchozí je SMIDJA_KEY
--json: Výsledky jako JSON, pro skript
```

Nic, co kontrola volá, se vaší knihovny nedotkne. Nástroj ze složky sama nespustí: spusťte ho a zadejte jeho adresu.

## Sdílejte ho a aktualizujte

Chcete-li rozšíření dát někomu dalšímu, udělejte ze složky jeden soubor `.smidja-extension`, podepsaný vaším klíčem, pokud nějaký máte:

```props
smidja extension keygen <key file>: Vytvoří váš klíč a vedle něj jeho veřejnou část s příponou .pub; klíč nechávejte mimo složku
smidja extension pack <folder>: Balíček bez podpisu
smidja extension pack <folder> --key <key file>: Podepsaný balíček; --out určí, kam se uloží
```

`pack` odmítne složku, ve které je odkaz na jiný soubor nebo soukromý klíč. `--key` přijme soubor, který vytvořil `keygen`, i ten z vlastního nástroje smidja marketplace. Soubor s klíčem dobře uschovejte: bez něj nevydáte žádnou aktualizaci.

Ostatní najdou rozšíření v části **Objevovat**, když ho uvádí některý zdroj. Zdroj je sada podepsaných souborů na webovém serveru, třeba na GitHub Pages; jedním z nich je [smidja-explorer-extensions](https://github.com/smidjaworks/smidja-explorer-extensions) a postup je v jeho dokumentaci.

Pro aktualizaci zvyšte verzi a balíček vytvořte znovu. ID, vydavatel i klíč zůstávají stejné, jinak se aktualizace odmítne. Co vlastník povolil, zůstane povolené. Přehled mu ukáže, co je nové, a zeptá se na každé nové oprávnění. Když se změnil příkaz, rozšíření zůstane vypnuté, dokud s novým příkazem na jeho stránce nebude souhlasit.

## Related

- [Když vaše rozšíření běží](running-extensions.md)
- [Bloky vedle svého JSON](extension-blocks.md)
- [Přidání rozšíření](extensions.md)
