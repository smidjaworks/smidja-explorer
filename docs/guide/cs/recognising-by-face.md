---
id: guide.recognising-by-face
title: Rozpoznání osoby podle obličeje
chapter: Štítky a kontrola
lead: Pro osobu, kterou jste označili štítkem, umí aplikace navrhnout vaše další fotografie s ní podle obličeje. Zapnete to u štítků, které si vyberete, potvrdíte, co je správně, a v prohlížeči řeknete, čí obličej to je.
version: 0.1.0
minutes: 4
screens: [boards 146, 147, 151, 156, 159]
translatedFrom: 43c77aa369b163f30881e2ae68e3751413555236d6adfb961cd1c8349a7562da
---

# Rozpoznání osoby podle obličeje

Řekněme, že máte deset fotografií cosplayerky nebo modelky označených jejím jménem a stovky dalších bez štítku. Aplikace se podívá na obličeje na označených fotografiích a navrhne stejný štítek tam, kde uvidí podobný obličej. Dělá to jen u štítků osob, u kterých to zapnete, a jen na fotografiích. Nikdy nepojmenovává lidi, které jste neoznačili: jejich obličeje se ukážou ve skupinách v části **Obličeje**, abyste je pojmenovali, pokud budete chtít. Nic neopouští váš počítač.

## Stáhněte si modely obličejů

Práci dělají dva modely: jeden na fotografii hledá obličeje, druhý porovnává obličej s vašimi příklady. Oba běží na vaší grafické kartě.

1. Otevřete **Nastavení** a potom **Modely**.
2. Přejděte k poslední části, **Obličeje**.
3. Pod každým z jejích dvou nadpisů stáhněte jeden model.

Dokud se nepoužívají oba, nic se neporovnává.

## Zapněte to u osoby

1. Otevřete **Štítky** a vyberte štítek osoby.
2. V jeho panelu zapněte **Rozpoznávat podle obličeje**.

Osoba zařazená jako postava nebo obecný štítek přepínač nemá: její panel řekne, že je jen pro osobu, s tlačítkem **Změnit na osobu**. To změní druh štítku jedním krokem, který vrátí <kbd>Ctrl</kbd>+<kbd>Z</kbd>, a přepínač se ukáže, vypnutý.

Řádky pod přepínačem říkají, jak na tom štítek je: kolik vašich obrázků má obličej, který se počítá, kolik fotografií ještě chybí, nebo kolik obličejů se používá. Než aplikace něco navrhne, potřebuje pět zřetelných obličejů osoby. Když o to požádá, potvrďte několik dalších fotografií s ní.

Pod řádky ukazuje část **Použité obličeje** obličeje, podle kterých se štítek rozpoznává. Pokud některý patří někomu jinému, stiskněte jej a zvolte řádek, který říká, že to tato osoba není.

> **Note**
> První štítek, který zapnete, spustí modely obličejů na všech vašich fotografiích, což ve velké knihovně chvíli trvá. Fronta to ukazuje jako **Hledání obličejů** a **Čtení obličejů**. Na kresby se aplikace nikdy nedívá.

## Odpovězte na návrhy

Fotografie nalezené podle obličeje přicházejí do části **Kontrola** jako každý jiný návrh. Chcete-li vidět jen je, nastavte **Nalezeno v** na model obličejů. U každého obrázku ukazuje část **Proč** obličej, který se shodoval, vyříznutý z obrázku.

Štítek osoby rozpoznávaný podle obličeje má vedle svého jména v postranním panelu a v části **Štítky** jeden ze svých obličejů. Malé číslo za ním říká, kolik obrázků čeká na vaši odpověď; stisknutím otevřete osobu v části **Obličeje**, kde odpovíte na její navržené obličeje.

## Hledejte osobu

Napište do pole hledání `person:` a jméno, nebo osobu vyberte ze seznamu pod ním. Hledání najde obrázky se štítkem i ty, na kterých se obličej osoby rozpoznal, pokud se modely obličejů používají a štítek má zapnuté **Rozpoznávat podle obličeje**; jinak najde jen štítek a pruh řekne proč, s tlačítkem **Otevřít štítek** nebo **Otevřít Modely**.

Pod každým obrázkem řádek říká, jak se našel: **Se štítkem**, podle obličeje s tím, jak jistá shoda je, nebo **Se štítkem i podle obličeje**. Obrázek nalezený podle obličeje ukazuje obličej, který se shodoval. Řádek nad výsledky spočítá obojí a za ním jsou dvě tlačítka: jedno ukáže jen obrázky nalezené podle obličeje, které ještě nemají štítek, abyste je označili najednou; druhé otevře ty nejisté v části **Kontrola**.

`tag:` se jménem dál najde jen obrázky, které jste označili, a `-person:` vynechá obojí. Asistenti a `rl` najdou jen štítek.

## Řekněte, čí obličej to je

Otevřete fotografii v prohlížeči. Panel má část **Obličeje** s řádkem pro každý nalezený obličej.

1. Zapněte **Zobrazit na obrázku**, aby se kolem každého obličeje nakreslil rámeček, nebo ukažte na řádek.
2. Stiskněte řádek obličeje nebo jeho rámeček.
3. Zvolte **To je…** a vyberte osobu, nebo napište nové jméno.

U navrženého obličeje řekne **Potvrdit** na jeho řádku ano hned. Když řeknete, čí obličej to je, štítek se přidá k obrázku a obličej se stane příkladem, tím nejlepším, jaký štítek může dostat. Tak také odpovíte u obrázku, na kterém je několik lidí.

Na obrázku, který už štítek osoby má, aplikace pojmenuje obličej, který štítek používá jako příklad: řádek ukáže jméno s poznámkou **Podle štítku obrázku**. Není to vaše odpověď a nic se neukládá, ale obličej už tou osobou je, takže není co potvrzovat: **Změnit** určí někoho jiného a v nabídce obličeje je řádek, kterým řeknete, že to ta osoba není.

```keys
P: Obličeje na obrázku zapnout, vypnout
Shift P: Nakreslit obličej
```

Když <kbd>P</kbd> obličeje zapne a žádné nelze nakreslit, oznámení řekne proč: žádný štítek osoby nemá zapnuté **Rozpoznávat podle obličeje**, s tlačítkem **Otevřít osoby ve Štítcích**, nebo obrázek není fotografie. Nastavení se změní i tak, takže se rámečky ukážou, jakmile se obličeje začnou hledat.

> **Tip**
> **Najít obrázky s tímto obličejem** v nabídce obličeje vypíše fotografie s podobným obličejem, nejpodobnější jako první. Nepotřebuje žádný štítek a nic neukládá.

Každý nalezený obličej, podle osob i ve skupinách, je na kartě **Obličeje**: **Ukázat všechny obličeje** pod **Použité obličeje** ji otevře u osoby a **Všechny obličeje** v nabídce obličeje tam, kde ten obličej je.

## Opravte, co se našlo

Modely někdy najdou obličej tam, kde žádný není, třeba potisk na tričku, a jindy obličej, který tam je, přehlédnou.

- **Není obličej**: stiskněte řádek obličeje nebo jeho rámeček a zvolte **Není obličej**, poslední řádek jeho nabídky. Rámeček i řádek hned zmizí a obličej se už nikdy neporovnává ani nepoužije jako příklad. Část pak řekne, kolik jich je označeno; **Zobrazit** je vypíše a **Je to obličej** odpověď vezme zpět.
- **Nakreslit obličej**: stiskněte **Nakreslit obličej** na konci části nebo <kbd>Shift</kbd>+<kbd>P</kbd> a táhněte rámeček kolem obličeje na obrázku. Když pustíte, otevře se nabídka obličeje: zvolte **To je…** a řekněte, kdo to je, nebo stiskněte <kbd>Esc</kbd> a rámeček odeberte. Rámeček musí mít aspoň 40 pixelů fotografie na stranu. Aplikace v rámečku hledá oči, nos a ústa; když je nenajde, řádek řekne, že shoda může být slabší.

Obojí je jeden krok zpět. Obličeje se kreslí jen na fotografie.

## Related

- [Odpovědi na navržené štítky v Kontrole](review.md)
- [Pojmenování lidí na vašich fotografiích](faces-view.md)
- [Vrátit zpět a znovu](undo.md)
