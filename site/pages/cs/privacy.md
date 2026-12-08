---
title: Soukromí
lead: Aplikace je udělaná tak, aby vaše obrázky, štítky a odpovědi zůstaly na vašem počítači. Tato stránka říká, kdy vůbec používá síť a co se odesílá.
---

## Co zůstává na vašem počítači

Vše, co v aplikaci máte: vaše obrázky, jejich náhledy, štítky, popisy, odpovědi, kolekce a protokoly. Jsou v datové složce aplikace a nikde jinde. Není žádný účet a není se kam přihlašovat.

Modely, které navrhují štítky, hledají podobné obrázky a píší popisy, běží na vaší vlastní grafické kartě. Žádný obrázek ani jeho část se neodesílá žádné službě k rozpoznání.

## Kdy aplikace používá síť

```facts
Kontrola aktualizací | Když stisknete Zkontrolovat aktualizace, nebo jednou denně, pokud u Hledat aktualizace zvolíte Jednou denně | GitHub Releases, na nejnovější vydání této aplikace. Požadavek říká jen to, že přichází od smidja-explorer: ne verzi aplikace, nic o vašem počítači ani knihovně.
Instalace aktualizace | Jen když stisknete Stáhnout a souhlasíte s ní | Z GitHubu: instalační program a jeho podepsaný seznam kontrolních součtů; každý požadavek říká jen to, že přichází od smidja-explorer.
Seznam modelů | Když otevřete Modely, nejvýše jednou denně, nebo stisknete Zkontrolovat nové modely | Prostý požadavek na seznam modelů, které aplikace umí stáhnout, který říká jen to, že přichází od smidja-explorer. Verze sestavená bez adresy seznamu se na něj nikdy neptá.
Stažení modelu nebo balíčku GPU | Jen když stisknete Stáhnout, po jeho licenci | Z Hugging Face, od NVIDIA, z NuGetu společnosti Microsoft nebo z GitHubu. Požadavek na soubor, který říká jen to, že přichází od smidja-explorer; nic o vaší knihovně.
Obrázek z webového prohlížeče | Když prohlížeč přetáhne obrázek jen jako adresu a je zapnuté Stáhnout obrázek, který webový prohlížeč přetáhne jen jako adresu | Web, na kterém obrázek je, s žádostí o ten jeden obrázek, bez cookies a bez čehokoli o vás či vaší knihovně. Většina prohlížečů předá obrázek sama; pak se nic nestahuje.
```

Žádný z těchto požadavků nenese váš soubor, cestu, štítek ani číslo, cookie ani identifikátor. Nejsou žádné statistiky používání ani hlášení o pádech. Každý požadavek je uvedený v Nastavení › Soukromí, pod Požadavky na internet: kdy, co, na jakou adresu a co se vrátilo.

## Asistenti

Když zapnete asistenty (MCP), může se program jako Claude Desktop ptát aplikace na vaši knihovnu přes spojení na vašem počítači. Vidí jen to, co povolíte v nastavení, nikdy soubory, které označíte, že se nemají odesílat, a každé volání se zapíše do protokolu, který si můžete přečíst.

> **Note**
> Co asistent s přečteným udělá dál, záleží na tom programu a jeho vlastních pravidlech ochrany soukromí.

## Tento web

Tento web nenastavuje žádné cookies, nepočítá návštěvníky a nic nenačítá z jiných webů. Hostuje ho GitHub Pages a stažení je z GitHubu; na obojí se vztahují podmínky GitHubu.
