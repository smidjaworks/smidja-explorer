---
id: guide.privacy
title: Soukromí
chapter: O aplikaci
lead: Vaše obrázky, štítky a odpovědi zůstávají ve vašem počítači. Tento článek uvádí každou příležitost, kdy aplikace jde na internet, co odesílá a kde si to můžete sami ověřit.
version: 0.1.0
minutes: 3
screens: [boards 106, 206]
translatedFrom: 2ede6d633bcaaa95778f53fe7762bfc15d3191c9793dfec177699350fa4d0aaf
---

# Soukromí

Nemáte žádný účet a nikam se nepřihlašujete. Aplikace neodesílá statistiky používání ani hlášení o pádech. Nic o vaší knihovně neopustí tento počítač, pokud nezapnete asistenty nebo nepřidáte rozšíření, které něco odesílá.

## Co zůstává ve vašem počítači

Vše, co v aplikaci máte, je v její datové složce a nikde jinde: náhledy, štítky, popisy, vaše odpovědi, kolekce, poznámky i protokoly. Vaše obrázky zůstávají tam, kde jsou.

Modely, které navrhují štítky, hledají podobné obrázky, rozpoznávají tváře a píšou popisy, běží všechny na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se nikam neposílá k rozpoznání.

## Kdy aplikace používá síť

Aplikace jde na internet jen z důvodů níže a žádný z těchto požadavků nenese vaše soubory, cesty, štítky ani čísla:

```facts
Aktualizace | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud jste to zapnuli. | Zeptá se GitHubu na nejnovější vydání. Když s instalací souhlasíte, stáhne instalační program a jeho podepsané kontrolní součty.
Modely | Když otevřete Modely (nejvýše jednou denně), stisknete Zkontrolovat nové modely nebo stáhnete model po přijetí jeho licence. | Stáhne seznam modelů a pak soubory modelu, který jste zvolili. Verze sestavená bez adresy seznamu se na něj nikdy neptá.
Podpora videa | Když v Nastavení, Náhledy stisknete Stáhnout… nebo Aktualizovat… a potvrdíte to. | Stáhne z GitHubu ffmpeg, program, který čte videa. O vašich videích se nic neposílá.
Obrázek z prohlížeče | Když webový prohlížeč přetáhne jen adresu obrázku. | Stáhne ten jeden obrázek z webu, na kterém je, stejně jako by to udělal prohlížeč.
Rozšíření | Jen když je zapnuté Připojovat se k tržišti: když otevřete Objevovat nebo Aktualizace, kontrolujete nebo instalujete, nebo jednou denně, pokud jste to zapnuli. | Stáhne celý seznam každého zdroje a jeho podpis, vlastní obrázek rozšíření, když se zobrazí, jeho README, když otevřete jeho stránku, a jeho balíček, když ho instalujete. Co máte nainstalované, se neposílá.
Rozšíření v Dockeru | Když se poprvé spustí a po aktualizaci, která přináší nový obraz. | Jeho obraz stáhne Docker, ne aplikace, z registru, který rozšíření uvádí, například ghcr.io. S obrazem jste souhlasili spolu s příkazem.
```

Každý požadavek, který posílá aplikace, je prostý, bez cookie, bez identifikátoru a bez verze aplikace. Požadavky aktualizací a modelů říkají jen to, že přicházejí od smidja-explorer.

Požadavky za posledních 90 dní uvidíte, když otevřete **Nastavení**, zvolíte **Soukromí** a podíváte se pod **Požadavky na internet**. Uvidíte, kdy který vznikl, na co se ptal, na jakou adresu šel a co se vrátilo. Je-li jich víc než 2 000, zůstává jen 2 000 nejnovějších. To, co stahuje sám Docker, tam není.

Většina prohlížečů předá přetažený obrázek sama. Pokud nechcete, aby aplikace obrázek kdy stahovala podle adresy, vypněte na stejném místě **Stáhnout obrázek, který webový prohlížeč přetáhne jen jako adresu**.

## Asistenti a rozšíření

Aplikace sama z vaší knihovny nic neodesílá. Mohou to dělat dvě věci, které přidáte vy: asistent a rozšíření. Když zapnete **Asistenti (MCP)**, program jako Claude Desktop si může přečíst to, co dovolíte. Dokud je nezapnete, zůstávají vypnutí.

V části **Soukromí** pod **Nikdy neodesílat** můžete uvést složky a štítky, které žádný asistent nikdy neuvidí. Soubory označené jako [NSFW](nsfw.md) a soubory v označených složkách jsou v tomto seznamu od začátku. Složka v seznamu zůstane, i když ji v aplikaci přejmenujete nebo přesunete. Pokud ji přejmenujete mimo aplikaci, seznam u ní ukáže **Nenalezena**: přidejte ji znovu pod novým názvem. **Seznam odeslaného** ukazuje, kolik souborů odešlo kterému programu. V panelu informací prohlížeče ukazuje **Odesláno**, co z obrázku bylo odesláno, komu a kdy.

Rozšíření je samostatný program v tomto počítači. Aplikace mu dá jen to, co jste povolili, ale nevidí, co pak samo posílá na internet. Viz [Přidání rozšíření](extensions.md).

> **Note**
> Co asistent s přečteným udělá, záleží na daném programu a jeho vlastních podmínkách ochrany soukromí.

## Related

- [Přístup asistenta ke knihovně](assistants.md)
- [Aktualizace aplikace](updates.md)
- [Modely a balíček GPU](models.md)
