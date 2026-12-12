---
id: guide.privacy
title: Soukromí
chapter: O aplikaci
lead: Vaše obrázky, štítky a odpovědi zůstávají ve vašem počítači. Tento článek uvádí každou příležitost, kdy aplikace jde na internet, co odesílá a kde si to můžete sami ověřit.
version: 0.1.0
minutes: 3
screens: [board 106]
translatedFrom: 0eb46fba0e80c49361bad586556eda8830887f41cf7f2e9f9239b1c0af168300
---

# Soukromí

Nemáte žádný účet a nikam se nepřihlašujete. Aplikace neodesílá statistiky používání ani hlášení o pádech. Nic o vaší knihovně neopustí tento počítač, dokud to nezapnete, a zapnout můžete jedině asistenty.

## Co zůstává ve vašem počítači

Vše, co v aplikaci máte, je v její datové složce a nikde jinde: náhledy, štítky, popisy, vaše odpovědi, kolekce, poznámky i protokoly. Vaše obrázky zůstávají tam, kde jsou.

Modely, které navrhují štítky, hledají podobné obrázky, rozpoznávají tváře a píšou popisy, běží všechny na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se nikam neposílá k rozpoznání.

## Kdy aplikace používá síť

Aplikace jde na internet jen z důvodů níže a žádný z těchto požadavků nenese vaše soubory, cesty, štítky ani čísla:

```facts
Aktualizace | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud jste to zapnuli. | Zeptá se GitHubu na nejnovější vydání. Když s instalací souhlasíte, stáhne instalační program a jeho podepsané kontrolní součty.
Modely | Když otevřete Modely (nejvýše jednou denně), stisknete Zkontrolovat nové modely nebo stáhnete model po přijetí jeho licence. | Stáhne seznam modelů a pak soubory modelu, který jste zvolili. Verze sestavená bez adresy seznamu se na něj nikdy neptá.
Obrázek z prohlížeče | Když webový prohlížeč přetáhne jen adresu obrázku. | Stáhne ten jeden obrázek z webu, na kterém je, stejně jako by to udělal prohlížeč.
```

Každý je prostý požadavek, bez cookie, bez identifikátoru a bez verze aplikace. Požadavky aktualizací a modelů říkají jen to, že přicházejí od smidja-explorer.

Všechny požadavky uvidíte, když otevřete **Nastavení**, zvolíte **Soukromí** a podíváte se pod **Požadavky na internet**. Uvidíte, kdy který vznikl, na co se ptal, na jakou adresu šel a co se vrátilo.

Většina prohlížečů předá přetažený obrázek sama. Pokud nechcete, aby aplikace obrázek kdy stahovala podle adresy, vypněte na stejném místě **Stáhnout obrázek, který webový prohlížeč přetáhne jen jako adresu**.

## Asistenti

Asistenti jsou jediná cesta, kudy může něco z vaší knihovny opustit váš počítač. Když zapnete **Asistenti (MCP)**, program jako Claude Desktop si může přečíst to, co dovolíte. Dokud je nezapnete, zůstávají vypnutí.

V části **Soukromí** pod **Nikdy neodesílat** můžete uvést složky a štítky, které žádný asistent nikdy neuvidí. Soubory označené jako [NSFW](nsfw.md) a soubory v označených složkách jsou v tomto seznamu od začátku. **Seznam odeslaného** ukazuje, kolik souborů odešlo kterému programu. V panelu informací prohlížeče ukazuje **Odesláno**, co z obrázku bylo odesláno, komu a kdy.

> **Note**
> Co asistent s přečteným udělá, záleží na daném programu a jeho vlastních podmínkách ochrany soukromí.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Aktualizace aplikace](updates.md)
- [Modely a balíček GPU](models.md)
