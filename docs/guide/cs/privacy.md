---
id: guide.privacy
title: Soukromí
chapter: O aplikaci
lead: Vaše obrázky, štítky a odpovědi zůstávají ve vašem počítači. Tento článek uvádí každou příležitost, kdy aplikace použije síť, co odesílá a kde to můžete ověřit.
version: 0.1.0
minutes: 3
screens: [board 106]
translatedFrom: 251cfbd64a1fa54799d4d3dd2e69a7803ce8aa94bf32be7411168e771038ff9d
---

# Soukromí

Nemáte žádný účet a nikam se nepřihlašujete. Aplikace neodesílá statistiky používání ani hlášení o pádech. Nic o vaší knihovně neopustí tento počítač, dokud to nezapnete, a zapnout lze jedině asistenty.

## Co zůstává ve vašem počítači

Vše, co v aplikaci máte, je v její datové složce a nikde jinde: náhledy, štítky, popisy, vaše odpovědi, kolekce, poznámky i protokoly. Vaše obrázky zůstávají tam, kde jsou.

Modely, které navrhují štítky, hledají podobné obrázky, rozpoznávají tváře a píšou popisy, běží na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se nikam neposílá k rozpoznání.

## Kdy aplikace používá síť

Aplikace posílá požadavek na internet jen v těchto případech a žádný z nich nenese váš soubor, cestu, štítek ani číslo:

```facts
Aktualizace | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud jste to zvolili | GitHub, na nejnovější vydání této aplikace; pak instalační program a jeho podepsaný seznam, když s instalací souhlasíte.
Modely | Když otevřete Modely, nejvýše jednou denně, nebo stisknete Zkontrolovat nové modely; a když po přijetí licence stáhnete model | Seznam modelů a soubory zvoleného modelu. Verze, jejíž seznam nemá adresu, se na něj nikdy neptá.
Obrázek z prohlížeče | Když webový prohlížeč přetáhne obrázek jen jako adresu | Web, na kterém obrázek je, stejně jako se ho ptal prohlížeč.
```

Každý je prostý požadavek: bez cookie, bez identifikátoru a bez verze aplikace. Požadavky aktualizací a modelů říkají jen to, že přicházejí od smidja-explorer.

Každý požadavek uvidíte v **Nastavení**, v části **Soukromí**, pod **Požadavky na internet**: kdy, co, na jakou adresu a co se vrátilo.

Většina prohlížečů předá přetažený obrázek sama. Pokud nechcete, aby aplikace obrázek podle adresy kdy stahovala, vypněte na stejném místě **Stáhnout obrázek, který webový prohlížeč přetáhne jen jako adresu**.

## Asistenti

Asistenti jsou jediná cesta, kudy může něco z vaší knihovny odejít: když zapnete **Asistenti (MCP)**, program jako Claude Desktop si může přečíst to, co dovolíte. Dokud je nezapnete, jsou vypnutí.

V části **Soukromí** pod **Nikdy neodesílat** uvedete složky a štítky, které žádný asistent nikdy neuvidí. **Seznam odeslaného** říká, kolik souborů odešlo kterému programu, a panel informací prohlížeče ukazuje pod **Odesláno asistentům**, co z obrázku bylo odesláno, komu a kdy.

> **Note**
> Co asistent s přečteným udělá, záleží na daném programu a jeho vlastních podmínkách ochrany soukromí.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Aktualizace aplikace](updates.md)
- [Modely a balíček GPU](models.md)
