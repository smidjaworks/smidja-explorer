---
title: Soukromí
lead: Vaše obrázky, štítky a odpovědi z kontroly zůstávají na vašem počítači. Tady je seznam všech situací, kdy aplikace jde na internet, a co přitom posílá.
---

## Co zůstává na vašem počítači

Všechno, co v aplikaci máte, je v její datové složce: náhledy, štítky, popisy, odpovědi z kontroly, kolekce a protokoly. Obrázky zůstávají ve vašich vlastních složkách. Žádný účet nepotřebujete a nikam se nepřihlašujete.

Modely, které navrhují štítky, hledají podobné obrázky, rozpoznávají tváře a píší popisy, běží na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se nikam neposílá k rozpoznání.

## Kdy aplikace jde na internet

Důvodů je jen šest. Žádný z nich neposílá vaše soubory, názvy složek, štítky ani počty a žádný nenese cookie ani identifikátor.

```facts
Kontrola aktualizací | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud jste to zapnuli. | Zeptá se GitHubu na nejnovější vydání. Požadavek říká jen to, že přichází od smidja-explorer, nic dalšího, ani verzi aplikace.
Instalace aktualizace | Jen když stisknete Nainstalovat a souhlasíte s ní. | Stáhne z GitHubu instalační program a jeho podepsané kontrolní součty.
Modely | Když otevřete Modely (nejvýše jednou denně), stisknete Zkontrolovat nové modely nebo stáhnete model po přečtení jeho licence. | Stáhne seznam modelů a pak soubory modelu, který jste vybrali, z Hugging Face, od NVIDIA, z NuGetu společnosti Microsoft nebo z GitHubu.
Podpora videa | Když v Nastavení, Náhledy stisknete Stáhnout… nebo Aktualizovat… a potvrdíte to. | Stáhne z GitHubu ffmpeg, program, který čte videa. O vašich videích se nic neposílá.
Obrázek přetažený z prohlížeče | Když prohlížeč předá jen adresu obrázku. Většina prohlížečů předá rovnou obrázek a pak se nic nestahuje. | Stáhne ten jeden obrázek z webu, na kterém je, bez cookies. Vypnout to můžete v Nastavení › Soukromí.
Hledání rozšíření | Jen když zapnete Připojovat se k tržišti: když otevřete Objevovat nebo Aktualizace, kontrolujete nebo instalujete, nebo jednou denně, pokud jste to zapnuli. | Stáhne celý seznam rozšíření každého zdroje a jeho podpis, vlastní obrázek rozšíření, když se zobrazí, jeho README, když otevřete jeho stránku, a jeho balíček, když ho instalujete. Co máte nainstalované, neříká.
```

Aplikace nesleduje, jak ji používáte, a neposílá hlášení o pádech. Každý požadavek najdete v Nastavení › Soukromí, pod Požadavky na internet: kdy proběhl, kam šel a co se vrátilo.

## Asistenti

Když zapnete asistenty (MCP), může se program jako Claude Desktop ptát aplikace na vaši knihovnu přes místní spojení. Vidí jen to, co povolíte v nastavení, nikdy složky a štítky, které jste z odesílání vyloučili, a každé volání se zapisuje do protokolu, který si můžete přečíst.

> **Note**
> Co asistent s těmi informacemi udělá, záleží na tom programu a jeho pravidlech ochrany soukromí.

## Rozšíření

Rozšíření, které přidáte, je samostatný program ve vašem počítači. Pokud běží v Dockeru, stáhne Docker jeho obraz z registru, který rozšíření uvádí, a to při prvním spuštění a po aktualizaci, která přináší nový obraz. Toto stahování není v seznamu požadavků aplikace. Aplikace rozšíření dá jen to, co povolíte, a zapíše, co mu dala. Nevidí, co rozšíření pak posílá na internet, proto přidávejte jen ta, kterým důvěřujete.

## Tento web

Tento web nenastavuje cookies, nepočítá návštěvníky a nic nenačítá z jiných webů. Běží na GitHub Pages a stažení jde z GitHubu, takže na obojí platí podmínky GitHubu.
