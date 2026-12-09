---
title: Soukromí
lead: Aplikace je postavená tak, aby vaše obrázky, štítky a odpovědi z kontroly zůstaly na vašem počítači. Tady najdete každou situaci, kdy jde na internet, a co přitom odesílá.
---

## Co zůstává na vašem počítači

Všechno, co v aplikaci máte, zůstává v její datové složce: obrázky, jejich náhledy, štítky, popisy, odpovědi z kontroly, kolekce a protokoly. Žádný účet není a není se kam přihlašovat.

Modely, které navrhují štítky, hledají podobné obrázky a píší popisy, běží na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se nikam neposílá k rozpoznání.

## Kdy aplikace používá síť

```facts
Kontrola aktualizací | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud u Hledat aktualizace zvolíte Jednou denně | GitHub Releases, na nejnovější vydání této aplikace. Požadavek říká jen to, že přichází od smidja-explorer: ne verzi aplikace, nic o vašem počítači ani knihovně.
Instalace aktualizace | Jen když stisknete Stáhnout a souhlasíte s ní | Z GitHubu: instalační program a jeho podepsaný seznam kontrolních součtů; každý požadavek říká jen to, že přichází od smidja-explorer.
Seznam modelů | Když otevřete Modely, nejvýše jednou denně, nebo stisknete Zkontrolovat nové modely | Prostý požadavek na seznam modelů, které aplikace umí stáhnout, který říká jen to, že přichází od smidja-explorer. Verze sestavená bez adresy seznamu se na něj nikdy neptá.
Stažení modelu nebo balíčku GPU | Jen když stisknete Stáhnout, po jeho licenci | Z Hugging Face, od NVIDIA, z NuGetu společnosti Microsoft nebo z GitHubu. Požadavek na soubor, který říká jen to, že přichází od smidja-explorer; nic o vaší knihovně.
Obrázek z webového prohlížeče | Když prohlížeč přetáhne obrázek jen jako adresu a je zapnuté Stáhnout obrázek, který webový prohlížeč přetáhne jen jako adresu | Web, na kterém obrázek je, s žádostí o ten jeden obrázek, bez cookies a bez čehokoli o vás či vaší knihovně. Většina prohlížečů předá obrázek sama; pak se nic nestahuje.
```

Žádný z těchto požadavků neobsahuje vaše soubory, cesty, štítky ani počty a žádný nenese cookie ani identifikátor. Aplikace nesleduje, jak ji používáte, a neposílá hlášení o pádech. Každý požadavek najdete v Nastavení › Soukromí, pod Požadavky na internet: kdy proběhl, na co se ptal, kam šel a co se vrátilo.

## Asistenti

Když zapnete asistenty (MCP), může se program jako Claude Desktop ptát aplikace na vaši knihovnu přes místní spojení. Vidí jen to, co povolíte v nastavení, nikdy soubory, které jste označili, že se nemají odesílat, a každé volání se zapisuje do protokolu, který si můžete přečíst.

> **Note**
> Co asistent s těmi informacemi udělá, záleží na tom programu a jeho pravidlech ochrany soukromí.

## Tento web

Tento web nenastavuje cookies, nepočítá návštěvníky a nic nenačítá z jiných webů. Běží na GitHub Pages a stažení jde z GitHubu, takže na obojí platí podmínky GitHubu.
